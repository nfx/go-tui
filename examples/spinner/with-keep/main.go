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

	var spinners []*tui.Spinner
	for _, task := range []string{"compile", "link", "package"} {
		// Apply WithKeep to every spinner in the group.
		sp, err := group.Add(ctx, tui.WithPrefixf("%s", task), tui.WithKeep())
		if err != nil {
			panic(err)
		}
		sp.Update("Running")
		spinners = append(spinners, sp)
	}
	time.Sleep(2 * time.Second)

	for _, sp := range spinners {
		sp.Update("Complete")
		err = sp.Close()
		if err != nil {
			panic(err)
		}
		time.Sleep(400 * time.Millisecond)
	}
	// All three completed rows remain visible.
	time.Sleep(3 * time.Second)
}
