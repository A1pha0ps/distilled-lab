package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type Message struct {
	From, To string
	Payload  string
}

func main() {
	network := framework.NewNetwork(framework.ConsoleSink{})
	// TODO: add delay, duplication, and a delivery callback for node inboxes.
	network.Send("n-01", "n-02", "message", "ping")
	network.Step()
	fmt.Println("Now extend framework.Network with the unreliable behavior.")
}
