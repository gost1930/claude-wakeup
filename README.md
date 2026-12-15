# claude-wakeup

Sends "hi" to Claude Code every day at a time you choose, so the 5-hour usage window starts early. One small binary (Go + giu) for Windows, macOS and Linux.

## Install

Download your file from the [latest release](../../releases/latest), unpack it, and open the app. Nothing else to install.

| OS | File | First launch |
|----|------|--------------|
| Windows | `claude-wakeup-windows.zip` | Unzip, double-click. If SmartScreen warns: More info, then Run anyway. |
| macOS | `claude-wakeup-macos.tar.gz` | Unpack, then run once in Terminal: `xattr -d com.apple.quarantine claude-wakeup`, then open it. |
| Linux | `claude-wakeup-linux.tar.gz` | Unpack and run `./claude-wakeup`. |

Pick a time, press **Save / Update**, approve the single admin prompt. Done. Claude Code must be installed and signed in.

## Usage

- `claude-wakeup` opens the GUI.
- `claude-wakeup run [HH:MM]` is headless (used by the scheduler). It runs `claude -p hi --model haiku` from your home folder, retries 3 times with a 60 s gap, and appends the result to `claude-wakeup.log` in your user config dir (`claude-wakeup/`). With `HH:MM` it waits until that time first.

The computer wakes 2 minutes before the chosen time and "hi" is sent at the chosen time.

## Wake permission

Waking from sleep needs admin rights. **Save / Update** asks for them once through the normal OS prompt. The computer must stay plugged in and online. Waking from full shutdown needs manual BIOS/UEFI setup (RTC alarm); the GUI lists the steps for your OS.

| OS | Scheduler | Admin part |
|----|-----------|------------|
| Windows | Task Scheduler task (WakeToRun, StartWhenAvailable) | UAC for the task and `powercfg` wake timers |
| macOS | LaunchAgent | `pmset repeat wakeorpoweron` via admin prompt |
| Linux | systemd service + timer (`WakeSystem=true`) | `pkexec` |

**Remove** deletes the task, LaunchAgent, or systemd units, and cancels the pmset schedule on macOS. On Windows the "Allow wake timers" power setting stays on.

Keep the binary at a fixed path; Save again if you move it.

## Build

Needs cgo. On Linux: `sudo apt install gcc libgl1-mesa-dev xorg-dev`.

```
go build -o claude-wakeup .
```

On Windows add `-ldflags "-H windowsgui"` to hide the console. GitHub Actions (`.github/workflows/build.yml`) builds all three on native runners. Pushing a tag like `v1.0.0` publishes them as a release.
