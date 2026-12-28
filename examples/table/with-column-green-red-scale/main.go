package main

import (
	"os"

	"github.com/nfx/go-tui"
)

type Service struct {
	Name    string
	Latency int
}

func main() {
	services := []Service{
		{"auth", 35},
		{"jobs", 450},
		{"web", 140},
		{"api", 245},
		{"cache", 350},
	}

	err := tui.TableAuto(os.Stdout, services,
		tui.WithColumnGreenRedScale("Latency"),
	)
	if err != nil {
		panic(err)
	}
}
