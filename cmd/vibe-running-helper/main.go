package main

import (
	"os"

	"vibe-running-helper/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
