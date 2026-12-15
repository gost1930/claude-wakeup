# claude-wakeup

Sends "hi" to Claude Code every day at a time you choose, so the 5-hour usage window starts early. One small binary (Go + giu) for Windows, macOS and Linux.

## Usage

- `claude-wakeup` opens the GUI: pick the time, press **Save / Update**.
- `claude-wakeup run [HH:MM]` is headless (used by the scheduler). It runs `claude -p hi --model haiku` from your home folder, retries 3 times with a 60 s gap, and appends the result to `claude-wakeup.log` in your user config dir (`claude-wakeup/`). With `HH:MM` it waits until that time first.

The computer wakes 2 minutes before the chosen time and "hi" is sent at the chosen time.

## Wake permission

Waking from sleep needs admin rights. Press **Grant permission** in the GUI and approve the OS prompt. The computer must stay plugged in and online. Waking from full shutdown needs manual BIOS/UEFI setup (RTC alarm); the GUI lists the steps for your OS.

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

On Windows add `-ldflags "-H windowsgui"` to hide the console. GitHub Actions (`.github/workflows/build.yml`) builds all three on native runners and uploads the binaries as artifacts.
