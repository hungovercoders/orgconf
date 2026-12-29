// Command orgconf validates and releases versioned organisation config.
package main

import (
	"os"

	"github.com/hungovercoders/orgconf/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
