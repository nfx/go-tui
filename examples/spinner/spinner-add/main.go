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

	parent, err := group.Add(ctx, tui.WithPrefixf("deploy"))
	if err != nil {
		panic(err)
	}
	parent.Update("Publishing release")

	for i := 1; i <= 3; i++ {
		time.Sleep(400 * time.Millisecond)
		child, err := parent.Add(ctx, tui.WithPrefixf("upload %d", i))
		if err != nil {
			panic(err)
		}
		child.Update("Sending artifact")
	}
	time.Sleep(2 * time.Second)
}
