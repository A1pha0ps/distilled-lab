package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type Link struct {
	From, To string
	Blocked  bool
}

type FaultController struct {
	Links   []Link
	Network *framework.Network
}

func (f *FaultController) CanSend(from, to string) bool {
	// TODO: model directional or bidirectional partitions.
	// TODO: add richer fault policies; the framework handles basic partitions.
	blocked := f.Network != nil && f.Network.Blocked[framework.Link{From: from, To: to}]
	fmt.Printf("TODO check link %s -> %s\n", from, to)
	return !blocked
}

func main() {
	(&FaultController{Network: framework.NewNetwork(framework.ConsoleSink{})}).CanSend("n-01", "n-02")
}
