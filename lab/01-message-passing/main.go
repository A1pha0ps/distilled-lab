package main

import "fmt"

type Message struct {
	From, To string
	Payload  string
}

type Network struct {
	DropRate float64
	// TODO: add delay, duplication, and a queue of in-flight messages.
}

func (n *Network) Send(message Message) {
	// TODO: decide whether to drop the message, then deliver it later.
	fmt.Printf("TODO send %s -> %s: %s\n", message.From, message.To, message.Payload)
}

func main() {
	network := &Network{DropRate: 0.10}
	network.Send(Message{From: "n-01", To: "n-02", Payload: "ping"})
}
