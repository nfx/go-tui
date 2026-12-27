package main

import (
	"fmt"
	"os"

	"github.com/nfx/go-tui"
)

type Service struct {
	Name    string
	Region  string
	Latency *int
}

func main() {
	latency := 35
	services := []Service{
		{Name: "auth", Region: "eu-west", Latency: &latency},
		{Name: "api", Region: "us-east"},
		{Name: "worker"},
	}

	fmt.Println("Default")
	err := tui.TableAuto(os.Stdout, services)
	if err != nil {
		panic(err)
	}

	fmt.Println("\nWithNA")
	err = tui.TableAuto(os.Stdout, services, tui.WithNA("N/A"))
	if err != nil {
		panic(err)
	}
}
