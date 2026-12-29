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
	sp := group.MustAddBackground(tui.WithPrefixf("backup"))
	sp.Update("Copying files")
	time.Sleep(2 * time.Second)
}
