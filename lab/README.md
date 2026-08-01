# Distributed systems labs

Each numbered folder is a self-contained Go exercise. The code is intentionally
incomplete: run it first, read the lab brief, then implement the TODOs.

The shared `framework/` package supplies simulated time, message queues, fault
injection, and observer events. Your job is to build the algorithm on top of
those mechanics.

## Suggested order

1. `01-message-passing` — asynchronous messages and unreliable delivery
2. `02-leader-election` — terms, timeouts, and votes
3. `03-replicated-log` — ordered replication and commit indexes
4. `04-raft-kv-store` — a replicated state machine
5. `05-network-partitions` — quorum safety during failures
6. `06-storage-recovery` — write-ahead logs, replay, and snapshots
7. `07-gossip-membership` — failure suspicion and convergence
8. `08-sharded-kv-store` — partitioning and rebalancing
9. `09-conflict-resolution` — causality and eventual consistency
10. `10-distributed-transactions` — two-phase commit and coordinator failure

Run any lab from its folder:

```bash
cd lab/01-message-passing
go run .
```

When a lab becomes visual, emit the event protocol used by the visualizer:
snapshots for state, events for state transitions, and RPC messages for network
traffic.

## Framework pattern

Each lab should look conceptually like this:

```go
network := framework.NewNetwork(framework.ConsoleSink{})
network.Deliver = func(message framework.Message) {
		// Your lab's node algorithm handles the delivered message.
}
network.Send("n-01", "n-02", "AppendEntries", "payload")
network.Step()
```
