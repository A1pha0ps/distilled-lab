// Example for Lab 01: message passing.
//
// This is intentionally deterministic so you can follow every step. The
// network queue is separate from the nodes: Send does not immediately deliver.
package main

import "fmt"

type Message struct {
	From    string
	To      string
	Payload string
}

type Network struct {
	Queues map[string][]Message
}

func NewNetwork(nodeIDs ...string) *Network {
	queues := make(map[string][]Message, len(nodeIDs))
	for _, id := range nodeIDs {
		queues[id] = []Message{}
	}
	return &Network{Queues: queues}
}

// Send puts a message into the destination queue. It does not deliver it.
func (n *Network) Send(message Message) {
	n.Queues[message.To] = append(n.Queues[message.To], message)
	fmt.Printf("SEND      %s -> %s: %q\n", message.From, message.To, message.Payload)
}

// DeliverNext delivers one queued message to a node.
func (n *Network) DeliverNext(nodeID string) (Message, bool) {
	queue := n.Queues[nodeID]
	if len(queue) == 0 {
		return Message{}, false
	}

	message := queue[0]
	n.Queues[nodeID] = queue[1:]
	fmt.Printf("DELIVER   %s -> %s: %q\n", message.From, message.To, message.Payload)
	return message, true
}

func main() {
	network := NewNetwork("n-01", "n-02")

	// Step 1: n-01 sends a ping. n-02 has not received it yet.
	network.Send(Message{From: "n-01", To: "n-02", Payload: "ping"})
	fmt.Println("n-02 has not processed anything yet")

	// Step 2: time passes; the network delivers the queued message.
	message, ok := network.DeliverNext("n-02")
	if !ok {
		return
	}

	// Step 3: the receiver handles the message and sends an acknowledgement.
	if message.Payload == "ping" {
		network.Send(Message{From: "n-02", To: message.From, Payload: "ack"})
	}

	// Step 4: the acknowledgement is a second, independent delivery.
	network.DeliverNext("n-01")
}
