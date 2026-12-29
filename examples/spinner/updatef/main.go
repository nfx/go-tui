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
	for i := 1; i <= 4; i++ {
		sp.Updatef("Processed %d/4 files", i)
		time.Sleep(600 * time.Millisecond)
	}
}
