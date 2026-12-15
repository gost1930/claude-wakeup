package main

// scheduleAt installs the schedule and remembers it. cfg changes only if install succeeds.
func scheduleAt(c *config, h, m int) error {
	if err := install(c, h, m); err != nil {
		return err
	}
	c.Hour, c.Minute, c.Scheduled, c.Granted = h, m, true, true
	return saveConfig(*c)
}

// unschedule removes everything scheduleAt created.
func unschedule(c *config) error {
	if err := uninstall(c); err != nil {
		return err
	}
	c.Scheduled, c.Granted = false, false
	return saveConfig(*c)
}
