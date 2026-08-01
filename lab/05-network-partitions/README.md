# Lab 05: Network partitions

Add fault injection to a quorum-based cluster.

Implement:

- partitions between selected node groups;
- message drops across partitioned links;
- majority checks for elections and commits;
- partition healing and log reconciliation.

Invariant: a minority side must not commit conflicting work.
