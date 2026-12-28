package main

import (
	"os"

	"github.com/nfx/go-tui"
)

type Task struct {
	Name     string
	Steps    string
	Attempts int
}

func main() {
	tasks := []Task{
		{"build", "fetch deps\ncompile\nlink", 1},
		{"test", "unit\nintegration", 3},
		{"deploy", "upload", 2},
		{"文档", "生成\n発行\n\U0001F680 publish", 1},
		{"cafe\u0301", "\x1b[31mred\nstill red\x1b[0m", 4},
	}

	// WithMultilineCells renders each line of a cell on its own physical row,
	// aligned with the column, while colors stay with their cells.
	err := tui.TableAuto(os.Stdout, tasks,
		tui.WithMultilineCells())
	if err != nil {
		panic(err)
	}
}
