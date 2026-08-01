package framework

import "fmt"

type Message struct {
	ID      int
	From    string
	To      string
	Kind    string
	Payload string
	At      int64
}

type Link struct {
	From string
	To   string
}

type Network struct {
	Now      int64
	NextID   int
	Queue    []Message
	Blocked  map[Link]bool
	DropNext map[Link]int
	Sink     Sink
	Deliver  func(Message)
}

func NewNetwork(sink Sink) *Network {
	return &Network{Blocked: map[Link]bool{}, DropNext: map[Link]int{}, Sink: sink}
}

func (n *Network) Send(from, to, kind, payload string) Message {
	n.NextID++
	message := Message{ID: n.NextID, From: from, To: to, Kind: kind, Payload: payload, At: n.Now}
	link := Link{From: from, To: to}
	if n.Blocked[link] || n.DropNext[link] > 0 {
		if n.DropNext[link] > 0 {
			n.DropNext[link]--
		}
		if n.Sink != nil {
			n.Sink.RPC(RPC{ID: message.ID, From: from, To: to, Kind: kind, Status: "dropped"})
		}
		return message
	}
	n.Queue = append(n.Queue, message)
	if n.Sink != nil {
		n.Sink.RPC(RPC{ID: message.ID, From: from, To: to, Kind: kind, Status: "sent"})
	}
	return message
}

// Step advances simulated time and delivers the oldest queued message.
func (n *Network) Step() bool {
	n.Now++
	if len(n.Queue) == 0 {
		return false
	}
	message := n.Queue[0]
	n.Queue = n.Queue[1:]
	if n.Sink != nil {
		n.Sink.Event(Event{ID: message.ID, At: Timestamp(n.Now), Tone: "green", Text: fmt.Sprintf("%s delivered from %s to %s", message.Kind, message.From, message.To)})
	}
	if n.Deliver != nil {
		n.Deliver(message)
	}
	return true
}

func (n *Network) Partition(left, right []string) {
	for _, from := range left {
		for _, to := range right {
			n.Blocked[Link{From: from, To: to}] = true
			n.Blocked[Link{From: to, To: from}] = true
		}
	}
}

func (n *Network) Heal() { n.Blocked = map[Link]bool{} }

func (n *Network) DropNextMessage(from, to string) { n.DropNext[Link{From: from, To: to}]++ }
