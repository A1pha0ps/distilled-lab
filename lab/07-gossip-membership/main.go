package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type Member struct {
	ID        string
	Heartbeat int
	Status    string
}

type Gossip struct{ Network *framework.Network }

func (g Gossip) Send(from, to string) {
	if g.Network != nil {
		g.Network.Send(from, to, "Gossip", "membership update")
	}
}

func MergeMembership(local, remote []Member) []Member {
	// TODO: merge the newest heartbeat for each member and preserve tombstones.
	fmt.Printf("TODO merge %d local and %d remote members\n", len(local), len(remote))
	return local
}

func main() {
	gossip := Gossip{Network: framework.NewNetwork(framework.ConsoleSink{})}
	gossip.Send("n-01", "n-02")
	MergeMembership([]Member{{ID: "n-01", Heartbeat: 1}}, nil)
}
