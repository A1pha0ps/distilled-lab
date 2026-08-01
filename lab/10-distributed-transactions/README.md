# Lab 10: Distributed transactions

Implement two-phase commit and then make the coordinator fail at every step.

Implement:

- prepare and commit phases;
- participant durable decisions;
- coordinator recovery;
- timeouts and the blocking failure mode.

Question: What can participants safely decide when the coordinator disappears?
