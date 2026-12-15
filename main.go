package main

import "os"

func main() {
	extendPath()
	if len(os.Args) > 1 && os.Args[1] == "run" {
		os.Exit(runHeadless(os.Args[2:]))
	}
	runGUI()
}
