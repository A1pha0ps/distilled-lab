package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type Version struct {
	Node  string
	Clock map[string]int
	Value string
}

type Resolver struct{ Sink framework.Sink }

func (r Resolver) Merge(left, right Version) Version {
	if r.Sink != nil {
		r.Sink.Event(framework.Event{Tone: "purple", Text: "merging concurrent versions"})
	}
	return MergeVersions(left, right)
}

func MergeVersions(left, right Version) Version {
	// TODO: compare causality; merge concurrent versions deterministically.
	fmt.Printf("TODO merge versions from %s and %s\n", left.Node, right.Node)
	return left
}

func main() {
	Resolver{Sink: framework.ConsoleSink{}}.Merge(Version{Node: "n-01"}, Version{Node: "n-02"})
}
