package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type ShardRouter struct {
	Owners  map[int]string
	Network *framework.Network
}

func (r *ShardRouter) ShardFor(key string) int {
	// TODO: hash the key and map it to a stable shard.
	if r.Network != nil {
		r.Network.Send("client", "router", "Route", key)
	}
	fmt.Printf("TODO route key %q\n", key)
	return 0
}

func main() {
	(&ShardRouter{Owners: map[int]string{0: "n-01"}, Network: framework.NewNetwork(framework.ConsoleSink{})}).ShardFor("user:42")
}
