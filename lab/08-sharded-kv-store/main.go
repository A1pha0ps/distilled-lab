package main

import "fmt"

type ShardRouter struct {
	Owners map[int]string
}

func (r *ShardRouter) ShardFor(key string) int {
	// TODO: hash the key and map it to a stable shard.
	fmt.Printf("TODO route key %q\n", key)
	return 0
}

func main() { (&ShardRouter{Owners: map[int]string{0: "n-01"}}).ShardFor("user:42") }
