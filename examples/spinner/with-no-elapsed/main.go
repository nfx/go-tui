package main

import (
	"context"
	"time"

	"github.com/nfx/go-tui"
)

func main() {
	ctx := context.Background()
	group, err := tui.NewSpinners(ctx)
	if err != nil {
		panic(err)
	}
	defer group.Close()
	sp, err := group.Add(ctx, tui.WithPrefixf("cache"), tui.WithNoElapsed())
	if err != nil {
		panic(err)
	}
	timed, err := group.Add(ctx, tui.WithPrefixf("default"))
	if err != nil {
		panic(err)
	}
	sp.Update("Warming cache")
	timed.Update("Warming cache")
	time.Sleep(2 * time.Second)
}
