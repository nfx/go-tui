package main

import (
	"context"
	"fmt"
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

	for _, task := range []string{"assets", "metadata", "index"} {
		sp, err := group.Add(ctx, tui.WithPrefixf("%s", task))
		if err != nil {
			panic(err)
		}
		sp.Update("Synchronizing")
	}
	time.Sleep(2 * time.Second)

	// Closing the group stops all three running spinners.
	group.Close()
	fmt.Println("All synchronization spinners stopped")
}
