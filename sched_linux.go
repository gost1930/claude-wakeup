//go:build linux

package main

import (
	"fmt"
	"os/user"
	"strings"
)

const osName = "Linux"

const linuxInstall = `set -e
cat > /etc/systemd/system/claude-wakeup.service <<'EOF'
[Unit]
Description=Send hi to Claude Code
Wants=network-online.target
After=network-online.target

[Service]
Type=oneshot
User=%s
ExecStart="%s" run %s
TimeoutStartSec=15min
EOF
cat > /etc/systemd/system/claude-wakeup.timer <<'EOF'
[Unit]
Description=Wake the computer and send hi to Claude Code

[Timer]
OnCalendar=*-*-* %s:00
WakeSystem=true
Persistent=true

[Install]
WantedBy=timers.target
EOF
systemctl daemon-reload
systemctl enable --now claude-wakeup.timer
`

const linuxRemove = `systemctl disable --now claude-wakeup.timer || true
rm -f /etc/systemd/system/claude-wakeup.service /etc/systemd/system/claude-wakeup.timer
systemctl daemon-reload
`

func install(c *config, h, m int) error {
	exe, err := exePath()
	if err != nil {
		return err
	}
	u, err := user.Current()
	if err != nil {
		return err
	}
	if err := safeValue(exe); err != nil {
		return err
	}
	if err := safeValue(u.Username); err != nil {
		return err
	}
	wh, wm := wakeTime(h, m)
	script := fmt.Sprintf(linuxInstall, u.Username, strings.ReplaceAll(exe, "%", "%%"), hhmm(h, m), hhmm(wh, wm))
	return runCmd("pkexec", "/bin/sh", "-c", script)
}

func uninstall(c *config) error {
	return runCmd("pkexec", "/bin/sh", "-c", linuxRemove)
}

// grant on Linux installs the system-level timer, which is the privileged part.
func grant(c *config, h, m int) error { return install(c, h, m) }

func manualSteps() []string {
	return []string{
		"Click Grant permission: a system prompt asks for your password and installs a systemd timer with WakeSystem=true.",
		"This wakes the computer from suspend (sleep). Check it with: systemctl list-timers claude-wakeup",
		"Waking from full shutdown needs BIOS/UEFI support: enable the RTC alarm (Resume by RTC / Power On by RTC) and set it to the wake time.",
		"Keep the app binary at the same path, or Save again after moving it.",
	}
}
