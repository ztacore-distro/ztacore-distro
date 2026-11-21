package main

import (
	"fmt"
	"os"
)

var (
	version   = "0.1.0-dev"
	commit    = "unknown"
	date      = "unknown"
	builtBy   = "ztacore-distro"
)

func main() {
	if err := Execute(version, commit, date, builtBy); err != nil {
		fmt.Fprintf(os.Stderr, "ztactl: %v\n", err)
		os.Exit(1)
	}
}
