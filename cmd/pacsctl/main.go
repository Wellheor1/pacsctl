package main

import (
	"os"
	"pacsctl/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
