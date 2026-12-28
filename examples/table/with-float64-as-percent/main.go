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
	services := []Service{{"auth", 0.9998}, {"api", 0.9912}, {"web", 0.975}}

	err := tui.TableAuto(os.Stdout, services,
		tui.WithFloat64AsPercent(),
	)
	if err != nil {
		panic(err)
	}
}
