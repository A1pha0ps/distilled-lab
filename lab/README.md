# Go lab starter

This process is the source of truth for the visualizer. The browser does not
run a fake Raft engine: it subscribes to `/events` and sends controls to
`/control`.

## Run it

1. Install Go from https://go.dev/dl/.
2. From this folder, run `go run .`.
3. Open the deployed visualizer or a local dev page and choose **Connect localhost:8787**.

The starter uses only the standard library. Change `step`, add message
delivery, or introduce partitions; emit an `Event` whenever something
interesting happens and the visualizer will show it.
