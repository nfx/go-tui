package main

import (
	"context"
	"time"

	"github.com/nfx/go-tui"
)

func main() {
	th := tui.DefaultTheme()
	// Each weather symbol occupies one terminal column.
	th.Symbols.Spinner = []string{"☀", "☁", "☂", "☃"}
	// Customize the branches and rows of nested spinners.
	th.Symbols.Branch = "╠"
	th.Symbols.End = "╚"
	th.Symbols.Guide = "║"
	th.Spinner.Running = `{{ accent .Frame }} {{ .Prefix }}{{ if gt .Depth 0 }} → {{ else }}: {{ end }}{{ .Message }}`
	err := tui.SetDefaultTheme(th)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	group, err := tui.NewSpinners(ctx)
	if err != nil {
		panic(err)
	}
	defer group.Close()

	forecast, err := group.Add(ctx, tui.WithPrefixf("forecast"))
	if err != nil {
		panic(err)
	}
	forecast.Update("Fetching weather")
	for _, region := range []string{"north", "south"} {
		child, err := forecast.Add(ctx, tui.WithPrefixf("%s", region))
		if err != nil {
			panic(err)
		}
		child.Update("Reading sensors")
		time.Sleep(400 * time.Millisecond)
	}
	time.Sleep(2 * time.Second)
}
