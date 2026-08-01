package main

import "fmt"

type Link struct {
	From, To string
	Blocked  bool
}

type FaultController struct {
	Links []Link
}

func (f *FaultController) CanSend(from, to string) bool {
	// TODO: model directional or bidirectional partitions.
	fmt.Printf("TODO check link %s -> %s\n", from, to)
	return true
}

func main() { (&FaultController{}).CanSend("n-01", "n-02") }
