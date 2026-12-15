package main

import "os"

func main() {
	extendPath()
	if len(os.Args) > 1 {
		os.Exit(runCLI(os.Args[1:]))
	}
	runGUI()
}
