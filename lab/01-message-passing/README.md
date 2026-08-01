# Lab 01: Message passing

Build a tiny network where nodes send messages through an unreliable transport.

Implement:

- message delivery with configurable delay;
- dropped and duplicated messages;
- node inboxes and a delivery loop;
- events for sent, delivered, and dropped messages.

Questions: What does a timeout prove? Can a sender know whether a message was
received?

## Completed example

Run the guided example before implementing the template:

```bash
go run ./example
```

Then edit `../main.go` and add your own queue, delay, drop, and duplicate
behavior.

## Full solution

The completed reference implementation is in `solution/main.go`. Run it with:

```bash
go run ./solution
```

Read it after attempting the template. Pay particular attention to the
`network.Deliver` callback: the framework owns transport mechanics, while the
node owns what a delivered message means.
