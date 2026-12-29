package main

import (
	"context"
	"errors"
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
	sp.Update("Connecting to service")
	time.Sleep(2 * time.Second)
	sp.Fail(errors.New("connection timed out"))
	time.Sleep(time.Second)
}
