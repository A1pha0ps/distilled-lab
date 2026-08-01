# Lab framework

This package contains the mechanics shared by the exercises. It is deliberately
small: use it to model the world, but keep the algorithm for each lab in that
lab's folder.

The framework provides:

- deterministic simulated time;
- queued messages instead of direct function calls;
- configurable message drops and partitions;
- snapshots of node state;
- event and RPC sinks that can later feed the visualizer.

The learning labs should follow this boundary:

```text
your algorithm → framework.Network → Sink → visualizer
```

Do not put elections, replication, or conflict resolution in this package.
