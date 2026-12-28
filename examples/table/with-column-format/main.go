package main

import (
	"fmt"
	"os"

	"github.com/nfx/go-tui"
)

type Service struct {
	Name    string
	Latency int
}

func main() {
	services := []Service{{"auth", 35}, {"api", 120}, {"web", 80}}

	err := tui.TableAuto(os.Stdout, services,
		tui.WithColumnFormat("Latency", func(ms int) string {
			return fmt.Sprintf("%d ms", ms)
		}),
	)
	if err != nil {
		panic(err)
	}
}
