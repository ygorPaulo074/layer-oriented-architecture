// Command arch-lod is the reference CLI of Layer Oriented Development.
package main

import (
	"os"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
