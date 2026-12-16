package main

import (
	"os"

	"asmvm/src/interpretercli"
)

func main() {
	os.Exit(interpretercli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
