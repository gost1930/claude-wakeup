package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	attempts = 3
	retryGap = 60 * time.Second
	maxWait  = 10 * time.Minute
)

// runHeadless wakes Claude. An optional HH:MM arg delays the send until that time.
func runHeadless(args []string) int {
	if len(args) > 0 {
		waitUntil(args[0])
	}
	if sendWithRetry() {
		return 0
	}
	return 1
}

func waitUntil(hhmm string) {
	t, err := time.ParseInLocation("15:04", hhmm, time.Local)
	if err != nil {
		return
	}
	now := time.Now()
	target := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, time.Local)
	if d := time.Until(target); d > 0 && d <= maxWait {
		time.Sleep(d)
	}
}

func sendWithRetry() bool {
	for i := 1; i <= attempts; i++ {
		out, err := sendHi()
		if err == nil {
			logf("OK (attempt %d): %s", i, out)
			return true
		}
		logf("FAILED (attempt %d/%d): %v", i, attempts, err)
		if i < attempts {
			time.Sleep(retryGap)
		}
	}
	return false
}

func sendHi() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", "-p", "hi", "--model", "haiku")
	cmd.Dir = home
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	text := oneLine(string(out))
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, text)
	}
	return text, nil
}

func oneLine(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > 100 {
		r = r[:100]
	}
	return string(r)
}

// extendPath appends common install dirs, so claude is found even from a launcher with a minimal PATH.
func extendPath() {
	dirs := []string{"/usr/local/bin", "/opt/homebrew/bin"}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs,
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, ".claude", "local"),
			filepath.Join(home, ".npm-global", "bin"),
			filepath.Join(home, ".bun", "bin"))
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		dirs = append(dirs, filepath.Join(appData, "npm"))
	}
	sep := string(os.PathListSeparator)
	path := os.Getenv("PATH") + sep + strings.Join(dirs, sep)
	if p, err := exec.LookPath("claude"); err == nil {
		path = filepath.Dir(p) + sep + path
	}
	if err := os.Setenv("PATH", path); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
