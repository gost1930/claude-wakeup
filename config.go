package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const logTail = 5

type config struct {
	Hour      int  `json:"hour"`
	Minute    int  `json:"minute"`
	Scheduled bool `json:"scheduled"`
	Granted   bool `json:"granted"`
}

func appDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "claude-wakeup")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return base
	}
	return dir
}

func loadConfig() config {
	c := config{Hour: 8}
	data, err := os.ReadFile(filepath.Join(appDir(), "config.json"))
	if err == nil && json.Unmarshal(data, &c) != nil {
		return config{Hour: 8}
	}
	return c
}

func saveConfig(c config) error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(appDir(), "config.json"), data, 0o644)
}

func logPath() string { return filepath.Join(appDir(), "claude-wakeup.log") }

func logf(format string, args ...any) {
	line := time.Now().Format("2006-01-02 15:04:05") + " " + fmt.Sprintf(format, args...) + "\n"
	f, err := os.OpenFile(logPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	if _, err := f.WriteString(line); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func lastLogLines() []string {
	data, err := os.ReadFile(logPath())
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) > logTail {
		lines = lines[len(lines)-logTail:]
	}
	return lines
}
