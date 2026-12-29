package main

import (
	"context"
	"os"
	"os/exec"
	"time"

	"github.com/nfx/go-tui"
)

func main() {
	// The terminal reads CI at package initialization, so start a fresh process.
	if os.Getenv("CI") != "true" {
		executable, err := os.Executable()
		if err != nil {
			panic(err)
		}
		cmd := exec.Command(executable)
		cmd.Env = append(os.Environ(), "CI=true")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		err = cmd.Run()
		if err != nil {
			panic(err)
		}
		return
	}

	ctx := context.Background()
	group, err := tui.NewSpinners(ctx)
	if err != nil {
		panic(err)
	}
	defer group.Close()

	sp, err := group.Add(ctx, tui.WithPrefixf("download"))
	if err != nil {
		panic(err)
	}
	sp.Update("Connecting")
	time.Sleep(600 * time.Millisecond)
	sp.Updatef("Downloaded %d files", 3)
	time.Sleep(600 * time.Millisecond)
	err = sp.Close()
	if err != nil {
		panic(err)
	}
}
