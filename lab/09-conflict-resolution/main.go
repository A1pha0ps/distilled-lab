package main

import "fmt"

type Version struct {
	Node  string
	Clock map[string]int
	Value string
}

func MergeVersions(left, right Version) Version {
	// TODO: compare causality; merge concurrent versions deterministically.
	fmt.Printf("TODO merge versions from %s and %s\n", left.Node, right.Node)
	return left
}

func main() { MergeVersions(Version{Node: "n-01"}, Version{Node: "n-02"}) }
