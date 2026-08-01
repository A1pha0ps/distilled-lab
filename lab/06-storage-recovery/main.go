package main

import "fmt"

type WAL struct {
	Path string
}

func (w *WAL) Append(record []byte) error {
	// TODO: append, flush, and only then acknowledge the command.
	fmt.Printf("TODO persist %d bytes to %s\n", len(record), w.Path)
	return nil
}

func main() { _ = (&WAL{Path: "node.wal"}).Append([]byte("committed command")) }
