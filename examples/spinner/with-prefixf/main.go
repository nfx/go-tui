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

	messages := []string{"Fetching jobs", "Processing jobs", "Saving results"}
	for i, message := range messages {
		sp, err := group.Add(ctx, tui.WithPrefixf("worker %d", i+1))
		if err != nil {
			panic(err)
		}
		sp.Update(message)
	}
	time.Sleep(3 * time.Second)
}
