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
	for i := 1; i <= 3; i++ {
		var sp *tui.Spinner
		if i == 2 {
			sp, err = group.Add(ctx, tui.WithPrefixf("task %d", i), tui.WithKeep())
		} else {
			sp, err = group.Add(ctx, tui.WithPrefixf("task %d", i))
		}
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
	// Only task 2 remains visible.
	time.Sleep(3 * time.Second)
}
