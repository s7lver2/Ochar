package main

import (
	"os"

	"ochar/src"
)

func main() {
	rootCmd := root.NewRootCommand()

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}