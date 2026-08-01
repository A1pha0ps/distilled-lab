// Lab 01 solution: message passing over an unreliable network.
//
// Compare this with ../main.go. The solution keeps the algorithm in Node and
// delegates queues, simulated time, drops, and partitions to framework.Network.
package main

import (
	"fmt"
	"log"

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
	visualizer := framework.NewVisualizerSink()
	go func() { log.Fatal(visualizer.Start(":8787")) }()

	network := framework.NewNetwork(framework.MultiSink{framework.ConsoleSink{}, visualizer})
	nodes := map[string]*Node{}
	for _, id := range []string{"n-01", "n-02", "n-03"} {
		nodes[id] = &Node{ID: id, Network: network}
	}
	visualizer.Snapshot([]framework.NodeState{
		{ID: "n-01", Role: "leader", Term: 1, Online: true},
		{ID: "n-02", Role: "follower", Term: 1, Online: true},
		{ID: "n-03", Role: "follower", Term: 1, Online: true},
		{ID: "n-04", Role: "follower", Term: 1, Online: true},
		{ID: "n-05", Role: "follower", Term: 1, Online: true},
	})
	fmt.Println("visualizer available at http://localhost:8787")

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

	stage := 0
	for action := range visualizer.Controls() {
		switch action {
		case "reset":
			stage = 0
			network.Heal()
			visualizer.Event(framework.Event{Tone: "blue", Text: "simulation reset; press Advance Go lab to begin"})
		case "kill-leader":
			network.Partition([]string{"n-01"}, []string{"n-02", "n-03"})
			visualizer.Event(framework.Event{Tone: "red", Text: "n-01 isolated from n-02 and n-03"})
		case "step":
			runStage(stage, network, visualizer)
			stage++
		}
	}
}

func runStage(stage int, network *framework.Network, visualizer *framework.VisualizerSink) {
	switch stage {
	case 0:
		visualizer.Event(framework.Event{Tone: "blue", Text: "n-01 queued a ping for n-02"})
		network.Send("n-01", "n-02", "ping", "hello")
	case 1:
		network.Step()
	case 2:
		network.Step()
	case 3:
		visualizer.Event(framework.Event{Tone: "yellow", Text: "sending the same message twice"})
		network.Send("n-01", "n-02", "ping", "duplicate")
		network.Send("n-01", "n-02", "ping", "duplicate")
	case 4, 5, 6, 7:
		network.Step()
	case 8:
		network.DropNextMessage("n-01", "n-02")
		network.Send("n-01", "n-02", "ping", "dropped")
	case 9:
		network.Partition([]string{"n-01"}, []string{"n-02", "n-03"})
		network.Send("n-01", "n-02", "ping", "partitioned")
	case 10:
		network.Heal()
		visualizer.Event(framework.Event{Tone: "green", Text: "partition healed"})
		network.Send("n-01", "n-02", "ping", "works again")
	case 11, 12:
		network.Step()
	default:
		visualizer.Event(framework.Event{Tone: "green", Text: "Lab 01 scenario complete; reset to run it again"})
	}
}
