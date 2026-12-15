//go:build windows

package main

import (
	"fmt"
	"os"
	"os/user"
	"strings"
)

const osName = "Windows"

const taskName = "claude-wakeup"

const grantScript = `$ErrorActionPreference = 'Stop'
try {
  powercfg /SETACVALUEINDEX SCHEME_CURRENT SUB_SLEEP RTCWAKE 1
  if ($LASTEXITCODE -ne 0) { exit 1 }
  powercfg /SETDCVALUEINDEX SCHEME_CURRENT SUB_SLEEP RTCWAKE 1
  if ($LASTEXITCODE -ne 0) { exit 1 }
  powercfg /SETACTIVE SCHEME_CURRENT
  if ($LASTEXITCODE -ne 0) { exit 1 }
} catch { exit 1 }
`

const taskScript = `$ErrorActionPreference = 'Stop'
try {
  $a = New-ScheduledTaskAction -Execute %s -Argument %s
  $t = New-ScheduledTaskTrigger -Daily -At %s
  $s = New-ScheduledTaskSettingsSet -WakeToRun -StartWhenAvailable -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
  $p = New-ScheduledTaskPrincipal -UserId %s -LogonType Interactive
  Register-ScheduledTask -TaskName '` + taskName + `' -Action $a -Trigger $t -Settings $s -Principal $p -Force | Out-Null
} catch { exit 1 }
`

const removeScript = `Unregister-ScheduledTask -TaskName '` + taskName + `' -Confirm:$false -ErrorAction SilentlyContinue
exit 0
`

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// runElevated runs a PowerShell script in an elevated process (UAC prompt).
func runElevated(script string) error {
	f, err := os.CreateTemp("", "claude-wakeup-*.ps1")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	// A UTF-8 BOM makes Windows PowerShell read non-ASCII paths correctly.
	_, werr := f.WriteString("\xEF\xBB\xBF" + script)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return werr
	}
	file := "'\"" + strings.ReplaceAll(f.Name(), "'", "''") + "\"'"
	launcher := "$p = Start-Process powershell -Verb RunAs -Wait -PassThru -ArgumentList " +
		"'-NoProfile','-ExecutionPolicy','Bypass','-File'," + file + "; exit $p.ExitCode"
	if err := runCmd("powershell", "-NoProfile", "-Command", launcher); err != nil {
		return fmt.Errorf("admin action failed or was cancelled: %w", err)
	}
	return nil
}

func install(c *config, h, m int) error {
	exe, err := exePath()
	if err != nil {
		return err
	}
	u, err := user.Current()
	if err != nil {
		return err
	}
	wh, wm := wakeTime(h, m)
	script := fmt.Sprintf(taskScript, psQuote(exe), psQuote("run "+hhmm(h, m)), psQuote(hhmm(wh, wm)), psQuote(u.Username))
	return runElevated(script)
}

func uninstall(c *config) error { return runElevated(removeScript) }

func grant(c *config, h, m int) error { return runElevated(grantScript) }

func manualSteps() []string {
	return []string{
		"Click Grant permission: Windows asks for admin approval and turns on Allow wake timers (powercfg) for the active power plan.",
		"Stay signed in (locking the screen is fine). The task runs only while you are signed in.",
		"Full shutdown: open BIOS/UEFI, find RTC Alarm or Power On by RTC, and set it to the wake time.",
		"Laptops: keep plugged in. Modern Standby (S0) laptops may ignore wake timers.",
	}
}
