# Lab 06: Storage and recovery

Make node state survive process crashes.

Implement:

- a write-ahead log;
- fsync-before-ack behavior;
- replay on startup;
- snapshots and log compaction.

Invariant: acknowledged committed data is recoverable after restart.
