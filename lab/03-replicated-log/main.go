package main

import "fmt"

type Entry struct {
	Index   int
	Term    int
	Command string
}

type Log struct {
	Entries     []Entry
	CommitIndex int
}

func (l *Log) Append(command string, term int) Entry {
	// TODO: append an entry and replicate it before advancing CommitIndex.
	entry := Entry{Index: len(l.Entries) + 1, Term: term, Command: command}
	fmt.Printf("TODO append index %d: %s\n", entry.Index, command)
	return entry
}

func main() { (&Log{}).Append("SET lesson started", 1) }
