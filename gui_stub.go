//go:build nogui

package main

import "fmt"

// runGUI is the terminal-only build: with no arguments it shows the help text.
func runGUI() { fmt.Print(usage) }
