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
	sp, err := group.Add(ctx, tui.WithPrefixf("worker"))
	if err != nil {
		panic(err)
	}
	sp.Update("Processing a job")
	time.Sleep(2 * time.Second)
}
