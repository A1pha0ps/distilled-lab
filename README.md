# Distilled Lab

A monorepo for learning distributed systems with Go and visualizing the results.

## Folders

- `lab/` — the Go process that owns the simulation.
- `visualizer/` — the React UI that renders Go events.

## Run the Go lab

```bash
cd lab
go run .
```

Then open the visualizer and connect to `localhost:8787`.

## Run the visualizer locally

In a second terminal:

```bash
cd visualizer
npm install
npm run dev
```

The hosted visualizer is also available at:
https://distilled-raft-lab.kz72205273.chatgpt.site
