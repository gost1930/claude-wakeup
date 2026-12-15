//go:build darwin

package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
)

const osName = "macOS"

const label = "com.claude-wakeup"

const plist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>ProgramArguments</key><array><string>%s</string><string>run</string><string>%s</string></array>
<key>StartCalendarInterval</key><dict><key>Hour</key><integer>%d</integer><key>Minute</key><integer>%d</integer></dict>
</dict></plist>
`

func plistPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist"), nil
}

func launchTarget() string { return fmt.Sprintf("gui/%d", os.Getuid()) }

func pmsetWake(h, m int) error {
	wh, wm := wakeTime(h, m)
	return pmsetRepeat(fmt.Sprintf("repeat wakeorpoweron MTWRFSU %s:00", hhmm(wh, wm)))
}

func install(c *config, h, m int) error {
	exe, err := exePath()
	if err != nil {
		return err
	}
	path, err := plistPath()
	if err != nil {
		return err
	}
	wh, wm := wakeTime(h, m)
	body := fmt.Sprintf(plist, label, html.EscapeString(exe), hhmm(h, m), wh, wm)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return err
	}
	// Not loaded yet is fine: the bootout error is expected on a first install.
	_ = runCmd("launchctl", "bootout", launchTarget()+"/"+label)
	if err := runCmd("launchctl", "bootstrap", launchTarget(), path); err != nil {
		return err
	}
	if c.Granted {
		return pmsetWake(h, m)
	}
	return nil
}

func uninstall(c *config) error {
	// Not loaded is fine: only the file removal below must succeed.
	_ = runCmd("launchctl", "bootout", launchTarget()+"/"+label)
	path, err := plistPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	if c.Granted {
		return pmsetRepeat("repeat cancel")
	}
	return nil
}

func grant(c *config, h, m int) error { return pmsetWake(h, m) }

func pmsetRepeat(args string) error {
	script := fmt.Sprintf(`do shell script "pmset %s" with administrator privileges`, args)
	return runCmd("osascript", "-e", script)
}

func manualSteps() []string {
	return []string{
		"Click Grant permission: macOS asks for your password and runs pmset repeat wakeorpoweron at the wake time.",
		"Wake from sleep works on Intel and Apple Silicon. Power on from full shutdown is reliable on Intel only.",
		"Apple Silicon: sleep only, a shut down Mac will not start by itself.",
		"MacBooks: keep the lid open or use a power adapter, and keep it plugged in.",
		"Remove cancels all repeating pmset schedules, including others you set.",
	}
}
