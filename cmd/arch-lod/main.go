// Command arch-lod is the reference CLI of Layer Oriented Development.
package main

import (
	"os"

	"arch-lod/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
