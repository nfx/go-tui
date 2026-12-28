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
		{"auth", time.Now().Add(-2 * time.Hour)},
		{"api", time.Now().Add(-5 * time.Minute)},
	}

	err := tui.TableAuto(os.Stdout, services,
		tui.WithColumnTypeFormat(func(t time.Time) string {
			return t.Format(time.Kitchen)
		}),
	)
	if err != nil {
		panic(err)
	}
}
