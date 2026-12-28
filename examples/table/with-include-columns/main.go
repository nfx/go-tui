package main

import (
	"os"

	"github.com/nfx/go-tui"
)

type Service struct {
	Name    string
	Region  string
	Latency int
}

func main() {
	services := []Service{
		{"auth", "eu-west", 35},
		{"api", "us-east", 120},
	}

	err := tui.TableAuto(os.Stdout, services,
		tui.WithIncludeColumns("Name", "Latency"),
	)
	if err != nil {
		panic(err)
	}
}
