// Lab 01 solution: message passing over an unreliable network.
//
// Compare this with ../main.go. The solution keeps the algorithm in Node and
// delegates queues, simulated time, drops, and partitions to framework.Network.
package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type Node struct {
	ID       string
	Network  *framework.Network
	Received int
}

func (n *Node) Receive(message framework.Message) {
	n.Received++
	fmt.Printf("NODE      %s received %s from %s: %q\n", n.ID, message.Kind, message.From, message.Payload)

	// A ping produces an acknowledgement. The acknowledgement is queued; it
	// will not be delivered until a later call to network.Step().
	if message.Kind == "ping" {
		n.Network.Send(n.ID, message.From, "ack", "pong")
	}
}

func main() {
	network := framework.NewNetwork(framework.ConsoleSink{})
	nodes := map[string]*Node{}
	for _, id := range []string{"n-01", "n-02", "n-03"} {
		nodes[id] = &Node{ID: id, Network: network}
	}

	// This callback is the boundary between the framework's network and the
	// lab's node algorithm.
	network.Deliver = func(message framework.Message) {
		node, ok := nodes[message.To]
		if !ok {
			fmt.Printf("UNKNOWN   destination %s\n", message.To)
			return
		}
		node.Receive(message)
	}

	fmt.Println("--- normal asynchronous delivery ---")
	network.Send("n-01", "n-02", "ping", "hello")
	fmt.Println("the ping is queued; no node has received it yet")
	network.Step() // deliver ping; n-02 queues an ack
	network.Step() // deliver ack

	fmt.Println("\n--- duplicate messages ---")
	network.Send("n-01", "n-02", "ping", "same command")
	network.Send("n-01", "n-02", "ping", "same command")
	network.Step()
	network.Step()
	network.Step()
	network.Step()

	fmt.Println("\n--- one dropped message ---")
	network.DropNextMessage("n-01", "n-02")
	network.Send("n-01", "n-02", "ping", "this never arrives")
	network.Step() // nothing is queued because the message was dropped

	fmt.Println("\n--- network partition ---")
	network.Partition([]string{"n-01"}, []string{"n-02", "n-03"})
	network.Send("n-01", "n-02", "ping", "partitioned")
	network.Step() // dropped at send time while the partition exists

	fmt.Println("\n--- heal the partition ---")
	network.Heal()
	network.Send("n-01", "n-02", "ping", "works again")
	network.Step()
	network.Step()

	fmt.Printf("\nmessages processed: n-01=%d n-02=%d n-03=%d\n", nodes["n-01"].Received, nodes["n-02"].Received, nodes["n-03"].Received)
}
