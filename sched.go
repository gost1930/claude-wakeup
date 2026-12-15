package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const wakeLead = 2 // minutes: the computer wakes this long before the send time

// wakeTime returns the wake moment (send time minus wakeLead), wrapping past midnight.
func wakeTime(h, m int) (int, int) {
	t := (h*60 + m - wakeLead + 24*60) % (24 * 60)
	return t / 60, t % 60
}

func hhmm(h, m int) string { return fmt.Sprintf("%02d:%02d", h, m) }

func nextRun(h, m int) time.Time {
	now := time.Now()
	t := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, time.Local)
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

func exePath() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
}

func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, oneLine(string(out)))
	}
	return nil
}

// safeValue rejects characters that could break out of generated unit or script files.
func safeValue(s string) error {
	if strings.ContainsAny(s, "\"'\n\r\\$`") {
		return fmt.Errorf("unsupported character in %q", s)
	}
	return nil
}
