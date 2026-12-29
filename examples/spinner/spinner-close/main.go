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

	first, err := group.Add(ctx, tui.WithPrefixf("first"))
	if err != nil {
		panic(err)
	}
	second, err := group.Add(ctx, tui.WithPrefixf("second"))
	if err != nil {
		panic(err)
	}
	third, err := group.Add(ctx, tui.WithPrefixf("third"))
	if err != nil {
		panic(err)
	}
	first.Update("Checking")
	second.Update("Checking")
	third.Update("Checking")
	time.Sleep(time.Second)

	// Only the second spinner disappears.
	err = second.Close()
	if err != nil {
		panic(err)
	}
	first.Update("Still checking")
	third.Update("Still checking")
	time.Sleep(2 * time.Second)
}
