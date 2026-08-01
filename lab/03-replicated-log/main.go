package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type Entry struct {
	Index   int
	Term    int
	Command string
}

type Log struct {
	Entries     []Entry
	CommitIndex int
	Network     *framework.Network
}

func (l *Log) Append(command string, term int) Entry {
	// TODO: append an entry and replicate it before advancing CommitIndex.
	entry := Entry{Index: len(l.Entries) + 1, Term: term, Command: command}
	if l.Network != nil {
		l.Network.Send("n-01", "n-02", "AppendEntries", command)
	}
	fmt.Printf("TODO append index %d: %s\n", entry.Index, command)
	return entry
}

func main() {
	(&Log{Network: framework.NewNetwork(framework.ConsoleSink{})}).Append("SET lesson started", 1)
}
