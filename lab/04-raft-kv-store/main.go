package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type Command struct {
	Op, Key, Value string
}

type Store struct {
	Values  map[string]string
	Network *framework.Network
}

func (s *Store) Apply(command Command) {
	// TODO: apply only committed commands and make client retries idempotent.
	if s.Values == nil {
		s.Values = map[string]string{}
	}
	if s.Network != nil {
		s.Network.Send("client", "leader", "ClientCommand", command.Key)
	}
	if command.Op == "SET" {
		s.Values[command.Key] = command.Value
	}
	fmt.Printf("TODO apply %s %s\n", command.Op, command.Key)
}

func main() {
	store := &Store{Network: framework.NewNetwork(framework.ConsoleSink{})}
	store.Apply(Command{Op: "SET", Key: "lesson", Value: "raft"})
}
