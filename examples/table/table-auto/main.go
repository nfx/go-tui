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
		{"api", "eu-west", 120},
		{"web", "us-east", 80},
	}

	err := tui.TableAuto(os.Stdout, services)
	if err != nil {
		panic(err)
	}
}
