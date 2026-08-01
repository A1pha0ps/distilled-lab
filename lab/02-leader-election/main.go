package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type Role string

const (
	Follower  Role = "follower"
	Candidate Role = "candidate"
	Leader    Role = "leader"
)

type Node struct {
	ID       string
	Role     Role
	Term     int
	VotedFor string
	Votes    int
	Network  *framework.Network
}

func (n *Node) StartElection() {
	// TODO: increment term, become candidate, vote for self, request votes.
	if n.Network != nil {
		n.Network.Send(n.ID, "n-02", "RequestVote", fmt.Sprintf("term=%d", n.Term+1))
	}
	fmt.Printf("%s would start an election in term %d\n", n.ID, n.Term+1)
}

func main() {
	node := &Node{ID: "n-01", Role: Follower, Term: 0, Network: framework.NewNetwork(framework.ConsoleSink{})}
	node.StartElection()
}
