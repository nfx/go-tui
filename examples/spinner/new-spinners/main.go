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
	first, err := group.Add(ctx)
	if err != nil {
		panic(err)
	}
	second, err := group.Add(ctx)
	if err != nil {
		panic(err)
	}
	first.Update("Downloading index")
	second.Update("Connecting to server")
	time.Sleep(2 * time.Second)
}
