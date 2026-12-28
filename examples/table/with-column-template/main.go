package main

import (
	"os"
	"time"

	"github.com/nfx/go-tui"
)

type Service struct {
	Name    string
	Updated time.Time
}

func main() {
	services := []Service{
		{"auth", time.Now().Add(-72 * time.Hour)},
		{"api", time.Now().Add(-2 * time.Hour)},
	}

	err := tui.TableAuto(os.Stdout, services,
		tui.WithColumnTemplate("Updated", `{{ .Updated | ago }}`),
	)
	if err != nil {
		panic(err)
	}
}
