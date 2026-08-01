# Lab 03: Replicated log

Replicate an ordered sequence of commands from a leader to followers.

Implement:

- log entries with indexes and terms;
- AppendEntries requests and acknowledgements;
- follower catch-up after missing entries;
- commit only after a majority stores an entry.

Invariant: committed entries never change position or value.
