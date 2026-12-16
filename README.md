# claude-wakeup

[![build](https://github.com/gost1930/claude-wakeup/actions/workflows/build.yml/badge.svg)](https://github.com/gost1930/claude-wakeup/actions/workflows/build.yml)
[![release](https://img.shields.io/github/v/release/gost1930/claude-wakeup)](https://github.com/gost1930/claude-wakeup/releases/latest)

**Start your Claude Code 5-hour usage window before you sit down to work.**

claude-wakeup wakes your computer every day at a time you choose and sends one tiny message ("hi") to Claude Code. You get a desktop app for point-and-click setup, and a terminal-only version for servers, SSH and people who prefer the command line. Windows, macOS and Linux.

<p align="center"><img src="docs/app-v2.svg" alt="The claude-wakeup window: time picker, status and wake permission" width="480"></p>

## Why use it

Claude Code limits your usage in **5-hour windows**. A window starts with your first message and ends 5 hours later, when your usage resets.

If your first message is at 09:00, your window runs 09:00 to 14:00. If you hit the limit at noon, you wait until 14:00.

If claude-wakeup sends "hi" at 06:00 while you are still asleep, your window runs 06:00 to 11:00. The next reset arrives in the middle of your morning, when you are working, instead of the middle of your afternoon.

<p align="center"><img src="docs/timeline-v2.svg" alt="Timeline: with claude-wakeup the second usage window starts at 11:00 instead of 14:00" width="100%"></p>

It does not add usage. It only moves when your windows start and reset, so they fit your day. The message uses the small `haiku` model, so the cost is negligible.

## How it works

<p align="center"><img src="docs/how-it-works-v2.svg" alt="Scheduler wakes the computer, claude-wakeup sends hi, the 5-hour window starts" width="100%"></p>

1. The operating system scheduler (Task Scheduler, launchd or systemd) wakes the computer **2 minutes before** your time. The extra minutes give the network time to come back.
2. `claude-wakeup run` waits until your exact time.
3. It runs `claude -p hi --model haiku` from your home folder. If that fails, it retries 3 times, 60 seconds apart.
4. The result is added to `claude-wakeup.log` in your user config folder.

## Install

Pick one version. Both do the same thing.

### Desktop app

1. Download the file for your system.
2. Unpack it and open the app.
3. Pick a time, press **Save / Update**, and approve the one admin prompt.

| System | Download | First launch |
|--------|----------|--------------|
| Windows | [claude-wakeup-windows.zip](https://github.com/gost1930/claude-wakeup/releases/latest/download/claude-wakeup-windows.zip) | Double-click. If SmartScreen warns: More info, then Run anyway. |
| macOS (Apple Silicon) | [claude-wakeup-macos.tar.gz](https://github.com/gost1930/claude-wakeup/releases/latest/download/claude-wakeup-macos.tar.gz) | Run `xattr -d com.apple.quarantine claude-wakeup` once, then open it. |
| Linux (glibc 2.39+, for example Ubuntu 24.04) | [claude-wakeup-linux.tar.gz](https://github.com/gost1930/claude-wakeup/releases/latest/download/claude-wakeup-linux.tar.gz) | Run `./claude-wakeup`. |

### Terminal only

A small static program with no graphics libraries. It runs on any Linux (also arm64), on Intel and Apple Silicon Macs, and on Windows.

| System | Download |
|--------|----------|
| Linux | [amd64](https://github.com/gost1930/claude-wakeup/releases/latest/download/claude-wakeup-cli-linux-amd64.tar.gz), [arm64](https://github.com/gost1930/claude-wakeup/releases/latest/download/claude-wakeup-cli-linux-arm64.tar.gz) |
| macOS | [Apple Silicon](https://github.com/gost1930/claude-wakeup/releases/latest/download/claude-wakeup-cli-darwin-arm64.tar.gz), [Intel](https://github.com/gost1930/claude-wakeup/releases/latest/download/claude-wakeup-cli-darwin-amd64.tar.gz) |
| Windows | [amd64](https://github.com/gost1930/claude-wakeup/releases/latest/download/claude-wakeup-cli-windows-amd64.zip) |

```
tar xzf claude-wakeup-cli-linux-amd64.tar.gz
./claude-wakeup set 07:30      # schedule daily at 07:30, asks for admin once
./claude-wakeup status         # schedule, next run, recent log lines
./claude-wakeup test           # send "hi" right now
./claude-wakeup remove         # undo everything
```

You need [Claude Code](https://claude.com/claude-code) installed and signed in. Run `claude` once in a terminal to log in.

## Commands

The desktop app accepts the same commands when started from a terminal.

| Command | What it does |
|---------|--------------|
| `claude-wakeup` | Opens the app (the terminal build prints this help) |
| `claude-wakeup set HH:MM` | Schedule daily at HH:MM (24 hour clock) |
| `claude-wakeup remove` | Remove the schedule and everything it created |
| `claude-wakeup status` | Show Claude Code path, schedule, next run and last log lines |
| `claude-wakeup test` | Send "hi" now |
| `claude-wakeup run [HH:MM]` | Used by the scheduler: wait until HH:MM, then send |

## What it sets up

| System | Scheduler | Wake from sleep | Admin step |
|--------|-----------|-----------------|------------|
| Windows | Task Scheduler task (WakeToRun, StartWhenAvailable) | Wake timers via `powercfg` | UAC prompt |
| macOS | LaunchAgent | `pmset repeat wakeorpoweron` | Password prompt |
| Linux | systemd service and timer (`WakeSystem=true`) | Same timer | `pkexec` prompt |

Saving asks for admin rights once. **Remove** undoes everything the app created, except that on Windows the "Allow wake timers" setting stays on.

## Requirements and limits

- The computer must stay **plugged in and connected to the internet**.
- **Full shutdown:** software cannot start a computer that is completely off. Enable "RTC Alarm" or "Power On by RTC" in your BIOS/UEFI and set it to the wake time. On Apple Silicon Macs, wake works from sleep only.
- **Windows:** stay signed in (locked is fine). Laptops with Modern Standby may ignore wake timers.
- **macOS:** Remove cancels all repeating `pmset` schedules, including ones you set yourself.
- Keep the program at a fixed path. If you move it, schedule again.

## Build from source

Terminal version (no cgo, works for every target):

```
go build -tags nogui -o claude-wakeup .
```

Desktop version (needs cgo; on Linux install `gcc libgl1-mesa-dev xorg-dev`):

```
go build -o claude-wakeup .
```

On Windows add `-ldflags "-H windowsgui"` to hide the console. Pushing a tag such as `v1.2.0` makes GitHub Actions build every version and publish a release.
