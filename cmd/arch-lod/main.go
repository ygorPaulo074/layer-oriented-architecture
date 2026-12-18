// Command arch-lod é a CLI de referência do Layer Oriented Development.
package main

import (
	"os"

	"arch-lod/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
