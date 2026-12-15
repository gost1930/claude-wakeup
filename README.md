# claude-wakeup

Sends "hi" to Claude Code every day at a time you choose, so your 5-hour usage window starts early.

Small desktop app for Windows, macOS and Linux. No setup beyond download and open.

## Install

1. Download your file from the [latest release](../../releases/latest).
2. Unpack it and open the app.
3. Pick a time, press **Save / Update**, and approve the one admin prompt.

Claude Code must be installed and signed in.

| OS | File | First launch |
|----|------|--------------|
| Windows | `claude-wakeup-windows.zip` | Double-click. If SmartScreen warns: More info, then Run anyway. |
| macOS | `claude-wakeup-macos.tar.gz` | Run `xattr -d com.apple.quarantine claude-wakeup` once in Terminal, then open it. |
| Linux | `claude-wakeup-linux.tar.gz` | Run `./claude-wakeup`. |

## How it works

The computer wakes 2 minutes before your time, then "hi" is sent at your time (`claude -p hi --model haiku`). If it fails, it retries 3 times, 60 seconds apart. Results go to `claude-wakeup.log` in your user config folder.

Keep the computer **plugged in and online**.

| OS | Scheduler | Wake from sleep |
|----|-----------|-----------------|
| Windows | Task Scheduler | Wake timers via `powercfg` |
| macOS | LaunchAgent | `pmset repeat wakeorpoweron` |
| Linux | systemd timer | `WakeSystem=true` |

Save asks for admin rights once. **Remove** undoes everything the app created, except that on Windows the "Allow wake timers" setting stays on.

## Limits

- **Full shutdown:** software cannot start a computer that is fully off. Enable "RTC Alarm" or "Power On by RTC" in your BIOS/UEFI and set it to the wake time. On Apple Silicon Macs, wake from sleep only.
- **Windows:** you must stay signed in (locked is fine). Laptops with Modern Standby may ignore wake timers.
- **macOS:** Remove cancels all repeating `pmset` schedules, including ones you set yourself.
- **All:** keep the app at a fixed path. If you move it, press Save again.

## Command line

```
claude-wakeup              open the app
claude-wakeup run [HH:MM]  send "hi" now, or wait until HH:MM first (used by the scheduler)
```

## Build from source

Needs Go and cgo. On Linux: `sudo apt install gcc libgl1-mesa-dev xorg-dev`.

```
go build -o claude-wakeup .
```

On Windows add `-ldflags "-H windowsgui"` to hide the console. Pushing a tag like `v1.0.0` makes GitHub Actions build all three apps and publish a release.
