package main

import "fmt"

type Role string

const (
	Follower Role = "follower"
	Candidate Role = "candidate"
	Leader Role = "leader"
)

type Node struct {
	ID        string
	Role      Role
	Term      int
	VotedFor  string
	Votes     int
}

func (n *Node) StartElection() {
	// TODO: increment term, become candidate, vote for self, request votes.
	fmt.Printf("%s would start an election in term %d\n", n.ID, n.Term+1)
}

func main() {
	node := &Node{ID: "n-01", Role: Follower, Term: 0}
	node.StartElection()
}
