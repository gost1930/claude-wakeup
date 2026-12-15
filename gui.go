package main

import (
	"fmt"
	"image/color"
	"os/exec"
	"sync"
	"time"

	g "github.com/AllenDang/giu"
)

var (
	colorOK   = color.RGBA{R: 0x4c, G: 0xc2, B: 0x6a, A: 0xff}
	colorBad  = color.RGBA{R: 0xf0, G: 0x62, B: 0x62, A: 0xff}
	colorMute = color.RGBA{R: 0xa0, G: 0xa6, B: 0xb0, A: 0xff}
)

type app struct {
	mu     sync.Mutex
	cfg    config
	hour   int32
	minute int32
	busy   bool
	msg    string
	msgBad bool
}

func runGUI() {
	a := &app{cfg: loadConfig()}
	a.hour, a.minute = int32(a.cfg.Hour), int32(a.cfg.Minute)
	w := g.NewMasterWindow("Claude Wakeup", 560, 720, 0)
	w.Run(a.loop)
}

func clamp(v *int32, max int32) {
	if *v < 0 {
		*v = 0
	}
	if *v > max {
		*v = max
	}
}

func (a *app) loop() {
	clamp(&a.hour, 23)
	clamp(&a.minute, 59)
	a.mu.Lock()
	defer a.mu.Unlock()
	g.SingleWindow().Layout(
		g.Label("Claude Wakeup").Wrapped(true),
		g.Label("Sends \"hi\" to Claude Code daily so your 5-hour usage window starts early.").Wrapped(true),
		g.Separator(),
		a.claudeStatus(),
		g.Separator(),
		a.schedulePanel(),
		g.Separator(),
		a.statusPanel(),
		g.Separator(),
		a.permissionPanel(),
	)
}

func (a *app) claudeStatus() g.Widget {
	if _, err := exec.LookPath("claude"); err != nil {
		return g.Column(
			coloredLabel(colorBad, "Claude Code: NOT FOUND in PATH"),
			g.Label("Fix: install Claude Code, then run `claude` once in a terminal to sign in. Restart this app after.").Wrapped(true),
		)
	}
	return coloredLabel(colorOK, "Claude Code: found in PATH")
}

func (a *app) schedulePanel() g.Widget {
	return g.Column(
		g.Label("Time to send (24h, HH:MM)"),
		g.Row(
			g.InputInt(&a.hour).Label("h").Size(110).StepSize(1),
			g.InputInt(&a.minute).Label("m").Size(110).StepSize(1),
		),
		g.Row(
			a.button("Save / Update", a.save),
			a.button("Remove", a.remove),
			a.button("Test now", a.test),
		),
		a.message(),
	)
}

func (a *app) statusPanel() g.Widget {
	rows := []g.Widget{g.Label("Status")}
	if a.cfg.Scheduled {
		next := nextRun(a.cfg.Hour, a.cfg.Minute)
		rows = append(rows,
			g.Labelf("Scheduled time: %s (computer wakes %d min earlier)", hhmm(a.cfg.Hour, a.cfg.Minute), wakeLead),
			g.Labelf("Next run: %s", next.Format("Mon 2006-01-02 15:04")),
		)
	} else {
		rows = append(rows, coloredLabel(colorMute, "Not scheduled"))
	}
	rows = append(rows, g.Label("Last log lines:"))
	lines := lastLogLines()
	if len(lines) == 0 {
		rows = append(rows, coloredLabel(colorMute, "No runs yet"))
	}
	for _, l := range lines {
		rows = append(rows, g.Label(l).Wrapped(true))
	}
	return g.Column(rows...)
}

func (a *app) permissionPanel() g.Widget {
	rows := []g.Widget{
		g.Label("Wake permission"),
		g.Label("To wake the computer from sleep, this app needs admin permission. Waking from a full shutdown cannot be done by software and needs manual BIOS setup (see below).").Wrapped(true),
		g.Label("The computer must stay plugged in and connected to the internet.").Wrapped(true),
	}
	if a.cfg.Granted {
		rows = append(rows, coloredLabel(colorOK, "Permission granted"))
	}
	rows = append(rows, a.button("Grant permission", a.grant), g.Labelf("Steps for %s:", osName))
	for i, s := range manualSteps() {
		rows = append(rows, g.Labelf("%d. %s", i+1, s).Wrapped(true))
	}
	return g.Column(rows...)
}

func (a *app) button(label string, fn func()) g.Widget {
	return g.Style().SetDisabled(a.busy).To(g.Button(label).Size(150, 32).OnClick(func() {
		if !a.busy {
			a.start(fn)
		}
	}))
}

func (a *app) message() g.Widget {
	switch {
	case a.busy:
		return coloredLabel(colorMute, "Working...")
	case a.msg == "":
		return g.Dummy(0, 0)
	case a.msgBad:
		return coloredLabel(colorBad, a.msg)
	}
	return coloredLabel(colorOK, a.msg)
}

func coloredLabel(c color.Color, text string) g.Widget {
	return g.Style().SetColor(g.StyleColorText, c).To(g.Label(text).Wrapped(true))
}

// start runs fn off the UI thread so admin prompts do not freeze the window.
func (a *app) start(fn func()) {
	a.busy = true
	a.msg = ""
	go func() {
		fn()
		a.mu.Lock()
		a.busy = false
		a.mu.Unlock()
		g.Update()
	}()
}

func (a *app) finish(ok string, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		a.msg, a.msgBad = err.Error(), true
		return
	}
	a.msg, a.msgBad = ok, false
}

func (a *app) picked() (int, int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return int(a.hour), int(a.minute)
}

func (a *app) persist(update func(c *config)) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	update(&a.cfg)
	return saveConfig(a.cfg)
}

func (a *app) save() {
	h, m := a.picked()
	cur := a.snapshot()
	if err := install(&cur, h, m); err != nil {
		a.finish("", err)
		return
	}
	err := a.persist(func(c *config) { c.Hour, c.Minute, c.Scheduled = h, m, true })
	a.finish(fmt.Sprintf("Saved. Sends at %s daily.", hhmm(h, m)), err)
}

func (a *app) remove() {
	cur := a.snapshot()
	if err := uninstall(&cur); err != nil {
		a.finish("", err)
		return
	}
	err := a.persist(func(c *config) { c.Scheduled, c.Granted = false, false })
	a.finish("Removed everything this app scheduled.", err)
}

func (a *app) grant() {
	h, m := a.picked()
	cur := a.snapshot()
	if err := grant(&cur, h, m); err != nil {
		a.finish("", err)
		return
	}
	err := a.persist(func(c *config) {
		c.Granted = true
		if osName == "Linux" {
			c.Hour, c.Minute, c.Scheduled = h, m, true
		}
	})
	a.finish("Permission granted.", err)
}

func (a *app) test() {
	if sendWithRetry() {
		a.finish("Test OK. See the log below.", nil)
		return
	}
	a.finish("", fmt.Errorf("test failed after %d attempts at %s, see log", attempts, time.Now().Format("15:04")))
}

func (a *app) snapshot() config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}
