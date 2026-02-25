package main

import (
	"context"
	"os"

	"image-converter/internal/cli"
)

func main() {
	os.Exit(cli.Run(context.Background()))
}
