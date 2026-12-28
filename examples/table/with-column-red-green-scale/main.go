package main

import (
	"os"

	"github.com/nfx/go-tui"
)

type Service struct {
	Name   string
	Uptime float64
}

func main() {
	services := []Service{
		{"api", 0.9912},
		{"web", 0.9999},
		{"auth", 0.9978},
		{"jobs", 0.9934},
		{"cache", 0.9956},
	}

	err := tui.TableAuto(os.Stdout, services,
		tui.WithColumnRedGreenScale("Uptime"),
	)
	if err != nil {
		panic(err)
	}
}
