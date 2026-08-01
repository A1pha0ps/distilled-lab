package framework

import (
	"fmt"
	"time"
)

type NodeState struct {
	ID     string `json:"id"`
	Role   string `json:"role"`
	Term   int    `json:"term"`
	Online bool   `json:"online"`
	Log    int    `json:"log"`
	Commit int    `json:"commit"`
}

type Event struct {
	ID   int    `json:"id"`
	At   string `json:"at"`
	Tone string `json:"tone"`
	Text string `json:"text"`
}

type RPC struct {
	ID     int    `json:"id"`
	From   string `json:"from"`
	To     string `json:"to"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}

// Sink is the boundary between a lab's algorithm and an observer such as the
// console, a test, or the browser visualizer.
type Sink interface {
	Event(Event)
	RPC(RPC)
}

type ConsoleSink struct{}

func (ConsoleSink) Event(event Event) {
	fmt.Printf("EVENT  [%s] %s\n", event.Tone, event.Text)
}

func (ConsoleSink) RPC(rpc RPC) {
	fmt.Printf("RPC    %s -> %s  %s (%s)\n", rpc.From, rpc.To, rpc.Kind, rpc.Status)
}

func Timestamp(step int64) string {
	return time.Unix(0, step*int64(time.Millisecond)).UTC().Format("15:04:05.000")
}
