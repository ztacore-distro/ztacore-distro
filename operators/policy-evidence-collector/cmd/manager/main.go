package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("ZTA Core Distro - Policy Evidence Collector Operator")
	fmt.Println("Version: ", Version())
	fmt.Println("Commit: ", Commit())
	fmt.Println("Date: ", Date())
	os.Exit(0)
}

func Version() string {
	return "0.1.0-dev"
}

func Commit() string {
	return "unknown"
}

func Date() string {
	return "unknown"
}