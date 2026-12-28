package main

import (
	"os"

	"github.com/nfx/go-tui"
)

type Task struct {
	Name        string
	Description string
}

func main() {
	tasks := []Task{
		{"build", "Compile all packages and link the application"},
		{"test", "Run the integration test suite"},
	}

	err := tui.TableAuto(os.Stdout, tasks,
		tui.WithMaxWidth(35),
	)
	if err != nil {
		panic(err)
	}
}
