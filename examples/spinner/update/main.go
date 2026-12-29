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
	sp, err := group.Add(ctx)
	if err != nil {
		panic(err)
	}
	sp.Update("Connecting")
	time.Sleep(time.Second)
	sp.Update("Downloading")
	time.Sleep(time.Second)
	sp.Update("Processing")
	time.Sleep(time.Second)
}
