package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

const usage = `claude-wakeup: send "hi" to Claude Code daily so your 5-hour window starts early.

Usage:
  claude-wakeup set HH:MM    schedule daily at HH:MM (24h), asks for admin once
  claude-wakeup remove       remove the schedule and everything it created
  claude-wakeup status       show schedule, next run and recent log lines
  claude-wakeup test         send "hi" now
  claude-wakeup run [HH:MM]  used by the scheduler
  claude-wakeup help         show this text
`

func runCLI(args []string) int {
	switch args[0] {
	case "run":
		return runHeadless(args[1:])
	case "set":
		return cliSet(args[1:])
	case "remove":
		return cliRemove()
	case "status":
		return cliStatus()
	case "test":
		return cliTest()
	case "help", "-h", "--help":
		fmt.Print(usage)
		return 0
	}
	fmt.Fprint(os.Stderr, usage)
	return 2
}

func cliSet(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: claude-wakeup set HH:MM")
		return 2
	}
	t, err := time.Parse("15:04", args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid time, use HH:MM in 24h format, for example 07:30")
		return 2
	}
	cfg := loadConfig()
	if err := scheduleAt(&cfg, t.Hour(), t.Minute()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	fmt.Printf("Scheduled daily at %s. Keep the computer plugged in and online.\n", hhmm(t.Hour(), t.Minute()))
	return 0
}

func cliRemove() int {
	cfg := loadConfig()
	if err := unschedule(&cfg); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	fmt.Println("Removed.")
	return 0
}

func cliStatus() int {
	if p, err := exec.LookPath("claude"); err == nil {
		fmt.Println("Claude Code:", p)
	} else {
		fmt.Println("Claude Code: NOT FOUND in PATH")
	}
	cfg := loadConfig()
	if cfg.Scheduled {
		fmt.Printf("Scheduled:   daily at %s (wakes %d min earlier)\n", hhmm(cfg.Hour, cfg.Minute), wakeLead)
		fmt.Println("Next run:   ", nextRun(cfg.Hour, cfg.Minute).Format("Mon 2006-01-02 15:04"))
	} else {
		fmt.Println("Scheduled:   no")
	}
	fmt.Println("Last log lines:")
	for _, l := range lastLogLines() {
		fmt.Println("  " + l)
	}
	return 0
}

func cliTest() int {
	if sendWithRetry() {
		fmt.Println("OK")
		return 0
	}
	fmt.Fprintln(os.Stderr, "failed, see the log:", logPath())
	return 1
}
