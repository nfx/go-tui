package main

import (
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

	err := tui.TableAuto(os.Stdout, services, tui.WithNA("N/A"))
	if err != nil {
		panic(err)
	}
}
