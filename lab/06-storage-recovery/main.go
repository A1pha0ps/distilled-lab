package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type WAL struct {
	Path string
	Sink framework.Sink
}

func (w *WAL) Append(record []byte) error {
	// TODO: append, flush, and only then acknowledge the command.
	if w.Sink != nil {
		w.Sink.Event(framework.Event{Tone: "blue", Text: "WAL append requested"})
	}
	fmt.Printf("TODO persist %d bytes to %s\n", len(record), w.Path)
	return nil
}

func main() {
	_ = (&WAL{Path: "node.wal", Sink: framework.ConsoleSink{}}).Append([]byte("committed command"))
}
