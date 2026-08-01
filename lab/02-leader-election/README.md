# Lab 02: Leader election

Implement an election state machine for a small cluster.

Implement:

- follower, candidate, and leader roles;
- election timeouts and terms;
- RequestVote messages and one vote per term;
- majority counting and leader heartbeats.

Invariant: never allow two leaders to win the same term.
