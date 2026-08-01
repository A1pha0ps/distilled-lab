# Lab 04: Raft key-value store

Turn committed log entries into a replicated state machine.

Implement:

- SET, GET, and DELETE commands;
- leader-only writes;
- applying committed entries in order;
- client retries without duplicate effects.

Invariant: all healthy nodes converge on the same state after applying the
same committed log.
