package main

import "fmt"

type Member struct {
	ID        string
	Heartbeat int
	Status    string
}

func MergeMembership(local, remote []Member) []Member {
	// TODO: merge the newest heartbeat for each member and preserve tombstones.
	fmt.Printf("TODO merge %d local and %d remote members\n", len(local), len(remote))
	return local
}

func main() { MergeMembership([]Member{{ID: "n-01", Heartbeat: 1}}, nil) }
