package main

import "fmt"

type Command struct {
	Op, Key, Value string
}

type Store struct {
	Values map[string]string
}

func (s *Store) Apply(command Command) {
	// TODO: apply only committed commands and make client retries idempotent.
	if s.Values == nil { s.Values = map[string]string{} }
	if command.Op == "SET" { s.Values[command.Key] = command.Value }
	fmt.Printf("TODO apply %s %s\n", command.Op, command.Key)
}

func main() { store := &Store{}; store.Apply(Command{Op: "SET", Key: "lesson", Value: "raft"}) }
