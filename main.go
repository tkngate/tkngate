package main

import (
	_ "embed"

	"tkngate/cmd"
)

// The settings file written on first start, so the program works on its own.
//
//go:embed tkngate.example.yaml
var starterConfig []byte

func main() {
	cmd.StarterConfig = starterConfig
	cmd.Execute()
}
