package main

import (
	"os"

	"github.com/nfx/go-tui"
)

type Service struct {
	Name   string
	Change float64
}

func main() {
	services := []Service{{"auth", 0.012}, {"api", -0.003}, {"web", 0.0}}

	err := tui.TableAuto(os.Stdout, services,
		tui.WithFloat64AsPercentPositiveColored(),
	)
	if err != nil {
		panic(err)
	}
}
