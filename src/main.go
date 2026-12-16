package main

import (
	"os"

	"asmvm/src/cli"
)

// запускает программу и возвращает код завершения
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
