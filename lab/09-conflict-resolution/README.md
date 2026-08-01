# Lab 09: Conflict resolution

Allow replicas to accept concurrent writes and resolve conflicts explicitly.

Implement:

- Lamport timestamps or version vectors;
- causal versus concurrent updates;
- read repair;
- a deterministic merge policy or CRDT.

Invariant: replicas converge when no new writes arrive.
