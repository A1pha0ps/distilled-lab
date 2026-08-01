"use client";

import { useEffect, useMemo, useRef, useState } from "react";

type Role = "leader" | "follower" | "candidate";
type NodeState = { id: string; role: Role; term: number; online: boolean; log: number; commit: number };
type LabEvent = { id: number; at: string; tone: "blue" | "green" | "yellow" | "red" | "purple"; text: string };
type Pulse = { id: number; from: string; to: string; kind: string; status: "sent" | "dropped" };
type WireMessage = { type: "snapshot" | "event" | "rpc"; nodes?: NodeState[]; event?: LabEvent; rpc?: Pulse };

const nodeIds = ["n-01", "n-02", "n-03", "n-04", "n-05"];
const starterNodes = (): NodeState[] => nodeIds.map((id, index) => ({ id, role: index === 0 ? "leader" : "follower", term: 1, online: true, log: 3, commit: 3 }));
const replayTrace: LabEvent[] = [
  { id: 1, at: "00:00.000", tone: "blue", text: "n-01 sent heartbeat to 4 peers" },
  { id: 2, at: "00:00.018", tone: "green", text: "n-02 acknowledged term 1" },
  { id: 3, at: "00:00.025", tone: "red", text: "n-01 stopped responding" },
  { id: 4, at: "00:00.410", tone: "yellow", text: "n-03 election timeout; started term 2" },
  { id: 5, at: "00:00.424", tone: "purple", text: "n-03 requested votes from 4 peers" },
  { id: 6, at: "00:00.441", tone: "green", text: "n-03 won 4 / 5 votes" },
  { id: 7, at: "00:00.469", tone: "blue", text: "n-03 appended SET lesson:raft to its log" },
  { id: 8, at: "00:00.487", tone: "green", text: "quorum reached; commitIndex advanced to 4" },
];

function initialEvents() { return replayTrace.slice(0, 2); }

export default function Home() {
  const [nodes, setNodes] = useState<NodeState[]>(starterNodes);
  const [events, setEvents] = useState<LabEvent[]>(initialEvents);
  const [mode, setMode] = useState<"replay" | "live">("replay");
  const [connected, setConnected] = useState(false);
  const [running, setRunning] = useState(false);
  const [pulses, setPulses] = useState<Pulse[]>([]);
  const [view, setView] = useState("Visualizer");
  const [selectedEvent, setSelectedEvent] = useState<LabEvent | null>(null);
  const sourceRef = useRef<EventSource | null>(null);

  const healthy = nodes.filter((node) => node.online).length;
  const leader = nodes.find((node) => node.role === "leader" && node.online);
  const term = Math.max(...nodes.map((node) => node.term), 1);
  const majority = Math.floor(nodes.length / 2) + 1;

  function ingest(message: WireMessage) {
    if (message.nodes) setNodes(message.nodes);
    if (message.event) {
      setEvents((current) => [message.event!, ...current].slice(0, 24));
      setSelectedEvent(message.event);
    }
    if (message.rpc) showPulse(message.rpc);
  }

  function showPulse(pulse: Pulse) {
    setPulses((current) => [...current, pulse].slice(-12));
    window.setTimeout(() => setPulses((current) => current.filter((item) => item.id !== pulse.id)), 1100);
  }

  function connect() {
    sourceRef.current?.close();
    const source = new EventSource("http://localhost:8787/events");
    source.onopen = () => { setConnected(true); setMode("live"); };
    source.onmessage = (message) => { try { ingest(JSON.parse(message.data) as WireMessage); } catch { /* ignore malformed lab output */ } };
    source.onerror = () => { setConnected(false); source.close(); };
    sourceRef.current = source;
  }

  function disconnect() { sourceRef.current?.close(); sourceRef.current = null; setConnected(false); setMode("replay"); }

  function replay() {
    setMode("replay"); setRunning(true); setNodes(starterNodes()); setEvents([]); setSelectedEvent(null); setPulses([]);
    replayTrace.forEach((event, index) => window.setTimeout(() => {
      setEvents((current) => [event, ...current].slice(0, 24));
      setSelectedEvent(event);
      if (event.id === 1) { showPulse({ id: event.id * 10 + 1, from: "n-01", to: "n-02", kind: "heartbeat", status: "sent" }); showPulse({ id: event.id * 10 + 2, from: "n-01", to: "n-03", kind: "heartbeat", status: "sent" }); showPulse({ id: event.id * 10 + 3, from: "n-01", to: "n-04", kind: "heartbeat", status: "sent" }); showPulse({ id: event.id * 10 + 4, from: "n-01", to: "n-05", kind: "heartbeat", status: "sent" }); }
      if (event.id === 5) { showPulse({ id: event.id * 10 + 1, from: "n-03", to: "n-01", kind: "RequestVote", status: "sent" }); showPulse({ id: event.id * 10 + 2, from: "n-03", to: "n-02", kind: "RequestVote", status: "sent" }); showPulse({ id: event.id * 10 + 3, from: "n-03", to: "n-04", kind: "RequestVote", status: "sent" }); showPulse({ id: event.id * 10 + 4, from: "n-03", to: "n-05", kind: "RequestVote", status: "sent" }); }
      if (event.id === 7) { showPulse({ id: event.id * 10 + 1, from: "n-03", to: "n-01", kind: "AppendEntries", status: "sent" }); showPulse({ id: event.id * 10 + 2, from: "n-03", to: "n-02", kind: "AppendEntries", status: "sent" }); showPulse({ id: event.id * 10 + 3, from: "n-03", to: "n-04", kind: "AppendEntries", status: "sent" }); showPulse({ id: event.id * 10 + 4, from: "n-03", to: "n-05", kind: "AppendEntries", status: "sent" }); }
      if (event.id === 3) setNodes((current) => current.map((node) => node.id === "n-01" ? { ...node, online: false, role: "follower" } : node));
      if (event.id === 4) setNodes((current) => current.map((node) => node.id === "n-03" ? { ...node, role: "candidate", term: 2 } : { ...node, term: 2 }));
      if (event.id === 6) setNodes((current) => current.map((node) => node.id === "n-03" ? { ...node, role: "leader" } : node));
      if (event.id === 7) setNodes((current) => current.map((node) => node.online ? { ...node, log: 4 } : node));
      if (event.id === 8) setNodes((current) => current.map((node) => node.online ? { ...node, commit: 4 } : node));
      if (index === replayTrace.length - 1) setRunning(false);
    }, index * 520), 0);
  }

  function sendControl(action: "step" | "kill-leader" | "reset") {
    fetch("http://localhost:8787/control", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ action }) }).catch(() => {
      setSelectedEvent({ id: Date.now(), at: "local", tone: "yellow", text: "Start the Go lab to send controls to your process" });
    });
  }

  useEffect(() => () => sourceRef.current?.close(), []);

  const modeLabel = connected ? "LIVE · GO PROCESS" : "REPLAY · SAMPLE TRACE";
  const concept = healthy < majority ? "Safety over availability" : leader ? "The visualizer is downstream of your code" : "Leadership is a protocol, not a UI state";

  return <main className="app-shell">
    <header className="topbar"><div className="brand"><span className="brand-mark">⌁</span><span>Distilled<span className="brand-dot">.</span></span><span className="brand-tag">GO LAB VISUALIZER</span></div><nav className="main-nav" aria-label="Main navigation">{["Visualizer", "Protocol", "Lessons"].map((item) => <button key={item} className={view === item ? "nav-item active" : "nav-item"} onClick={() => setView(item)}>{item}</button>)}</nav><div className="top-actions"><span className={`connection ${connected ? "online" : ""}`}><span />{connected ? "GO CONNECTED" : "GO DISCONNECTED"}</span><button className="avatar">AZ</button></div></header>
    <div className="workspace"><aside className="sidebar"><div className="side-kicker">YOUR GO PATH</div><h2>Make your code<br />observable.</h2><div className="progress-row"><span>Lab 01 of 06</span><span>{connected ? "LIVE" : "START"}</span></div><div className="progress-track"><div style={{ width: connected ? "20%" : "8%" }} /></div><div className="lesson-list">{[{ id: "01", title: "Event-driven lab", text: "Your Go process is the source of truth.", active: true }, { id: "02", title: "Leader election", text: "Timeouts, terms, and votes." }, { id: "03", title: "Replicated log", text: "Make writes survive a node crash." }, { id: "04", title: "Partitions", text: "Separate the network and watch safety hold." }].map((lesson) => <button key={lesson.id} className={`lesson ${lesson.active ? "selected" : ""}`} onClick={() => setView(lesson.active ? "Visualizer" : "Lessons")}><span className="lesson-number">{lesson.id}</span><span className="lesson-copy"><strong>{lesson.title}</strong><small>{lesson.text}</small></span>{lesson.active && <span className="chevron">›</span>}</button>)}</div><div className="side-footer"><div className="tip-icon">✣</div><div><strong>Important distinction</strong><p>The browser renders events. It does not pretend to be your Go runtime.</p></div></div></aside>
      <section className="content"><div className="content-heading"><div><div className="eyebrow">LAB 01 / EVENT PIPELINE</div><h1>See what your Go code does.</h1><p>Run a real lab process locally. Its events, node state, and failures appear here as they happen.</p></div><div className={`mode-pill ${connected ? "live" : ""}`}><span className="pulse" /> {modeLabel}</div></div>
        {view === "Protocol" ? <Protocol /> : view === "Lessons" ? <Lessons onOpen={() => setView("Visualizer")} /> : <>
          <section className="panel connect-panel"><div><span className="panel-label">LOCAL GO LAB</span><h3>{connected ? "Your Go process is feeding the visualizer" : "Connect the Go process you write"}</h3><p>{connected ? "Every state change below came from the lab over the event protocol." : "Install Go, run the starter lab, then connect. Replay is available while you set up."}</p></div><div className="connect-actions">{connected ? <button className="button secondary" onClick={disconnect}>Disconnect</button> : <button className="button primary" onClick={connect}>Connect localhost:8787</button>}<button className="button ghost" onClick={replay} disabled={running}>▶ {running ? "Replaying…" : "Replay sample"}</button></div></section>
          <div className="lab-grid"><section className="panel cluster-panel"><div className="panel-header"><div><span className="panel-label">STATE FROM GO</span><h3>5-node cluster · term {term}</h3></div><span className="health"><span className="health-dot" />{healthy} / 5 healthy</span></div><div className="cluster-canvas"><div className="quorum-line"><span>QUORUM {majority} / {nodes.length}</span><i /></div><div className="nodes-row">{nodes.map((node) => <div className={`node-card ${node.role} ${node.online ? "" : "down"}`} key={node.id}><div className="node-top"><span className="node-id">{node.id}</span><span className="node-state">{node.online ? node.role.toUpperCase() : "OFFLINE"}</span></div><div className="node-icon">{node.role === "leader" && node.online ? "♛" : !node.online ? "×" : node.role === "candidate" ? "◇" : "◌"}</div><div className="node-meta"><span>TERM <b>{node.term}</b></span><span>LOG <b>{node.log}</b></span><span>COMMIT <b>{node.commit}</b></span></div><div className="latency"><span>EVENT SOURCE</span><div className="latency-bars"><i /><i /><i /></div></div></div>)}</div><div className="message-lane"><span>GO EVENTS</span><div className="message-arrow">→ <b>↔</b> →</div><span>{events.length} OBSERVED</span></div></div><NetworkMap nodes={nodes} pulses={pulses} /><div className="panel-actions"><button className="button primary" onClick={() => connected ? sendControl("step") : replay()} disabled={running}>▶ {connected ? "Advance Go lab" : "Run sample trace"}</button><button className="button secondary" onClick={() => connected ? sendControl("kill-leader") : setSelectedEvent(replayTrace[2])}>Inject leader crash</button><button className="button ghost" onClick={() => connected ? sendControl("reset") : setNodes(starterNodes())}>↺ Reset</button></div></section>
            <section className="panel code-panel"><div className="panel-header"><div><span className="panel-label">YOUR RUNTIME</span><h3>Go lab starter</h3></div><span className="code-lang">STANDARD LIBRARY</span></div><p className="code-help">The browser is not executing this code. Your local Go process owns the simulation and emits JSON events.</p><div className="terminal"><div className="terminal-bar"><span /><span /><span /><em>distilled-go-lab/main.go</em></div><pre><code><mark>func</mark> <b>step</b>() {"{"}<br />  leader := cluster.Leader()<br />  leader.BroadcastHeartbeat()<br />  cluster.Emit(<mark>Event</mark>{"{"}<br />    Type: <em>"heartbeat.sent"</em>,<br />    From: leader.ID,<br />  ){"}"}<br />{"}"}</code></pre><div className="terminal-command">$ cd distilled-go-lab && go run . <span>localhost:8787</span></div></div><div className="result-row"><span className="result-dot" /><span>Source</span><strong>{connected ? "YOUR GO PROCESS" : "SAMPLE REPLAY"}</strong><span className="result-time">{connected ? "SSE connected" : "No local process"}</span></div></section></div>
          <div className="lower-grid"><section className="panel event-panel"><div className="panel-header"><div><span className="panel-label">OBSERVED EVENT STREAM · {events.length}</span><h3>What your Go code emitted</h3></div><button className="filter" onClick={() => setEvents([])}>CLEAR</button></div><div className="events">{events.length ? events.slice(0, 8).map((event, i) => <button className={`event ${selectedEvent?.id === event.id ? "selected-event" : ""}`} key={`${event.id}-${i}`} onClick={() => setSelectedEvent(event)}><span className="event-time">{event.at}</span><span className={`event-dot ${event.tone}`} /><span>{event.text}</span></button>) : <div className="empty-event">Connect your Go lab or replay the sample trace.</div>}</div></section><section className="panel concept-panel"><span className="panel-label">CONCEPT IN FOCUS</span><h3>{concept}</h3><p>{healthy < majority ? `Only ${healthy} nodes are online. A correct Go implementation must stop writes when it cannot reach ${majority} nodes.` : "This surface is deliberately downstream. Change the Go algorithm, emit different events, and the visualization should change with it."}</p><div className="concept-foot"><span>{selectedEvent ? `Selected: ${selectedEvent.text}` : "Select an event to inspect it"}</span><span>↗</span></div></section></div>
          <div className="next-lesson"><span className="next-icon">→</span><span><small>NEXT UP</small><strong>Build the election state machine</strong></span><button onClick={() => setView("Lessons")}>Open the lesson <span>→</span></button></div>
        </>}
      </section></div>
  </main>;
}

function Protocol() { return <section className="panel reader"><span className="panel-label">GO ↔ VISUALIZER</span><h2>A small protocol keeps the boundary honest.</h2><p>Your lab owns truth: timers, messages, logs, faults, and invariants. The visualizer only consumes snapshots and events, then sends explicit controls back to the lab.</p><div className="reader-grid"><div><strong>1. Snapshot</strong><span>Go sends node state so the canvas can render the current cluster.</span></div><div><strong>2. Event</strong><span>Go emits one JSON event for each meaningful state transition.</span></div><div><strong>3. Control</strong><span>The UI asks the lab to step, reset, or inject a fault.</span></div></div><pre className="protocol-code">{`{"type":"event","event":{"tone":"green","text":"quorum reached"}}`}</pre></section>; }
function Lessons({ onOpen }: { onOpen: () => void }) { return <section className="panel reader"><span className="panel-label">HOW TO USE THE LAB</span><h2>Write the system. Watch the consequences.</h2><p>Start with the provided Go process, then change one behavior at a time: election timeouts, vote rules, replication, or fault injection. The event stream gives you a timeline for debugging distributed behavior.</p><div className="reader-grid"><div><strong>Install Go</strong><span>Use the official installer for your operating system.</span></div><div><strong>Run the lab</strong><span>Start the standard-library server on localhost:8787.</span></div><div><strong>Break it</strong><span>Inject crashes and partitions, then inspect the trace.</span></div></div><button className="button primary" onClick={onOpen}>Open visualizer →</button></section>; }

function NetworkMap({ nodes, pulses }: { nodes: NodeState[]; pulses: Pulse[] }) {
  const positions: Record<string, { x: number; y: number }> = { "n-01": { x: 360, y: 42 }, "n-02": { x: 130, y: 112 }, "n-03": { x: 590, y: 112 }, "n-04": { x: 220, y: 226 }, "n-05": { x: 500, y: 226 } };
  const edges = nodeIds.flatMap((from, index) => nodeIds.slice(index + 1).map((to) => ({ from, to })));
  return <div className="network-map"><div className="network-map-header"><span className="panel-label">NETWORK TOPOLOGY</span><span>{pulses.length ? `${pulses.length} RPC IN FLIGHT` : "WAITING FOR RPC EVENTS"}</span></div><svg viewBox="0 0 720 280" role="img" aria-label="Live network topology showing nodes and RPC messages">{edges.map(({ from, to }) => <line className="network-edge" key={`${from}-${to}`} x1={positions[from].x} y1={positions[from].y} x2={positions[to].x} y2={positions[to].y} />)}{pulses.map((pulse) => { const from = positions[pulse.from]; const to = positions[pulse.to]; const x = (from.x + to.x) / 2; const y = (from.y + to.y) / 2; return <g key={pulse.id}><line className={`network-pulse ${pulse.status}`} x1={from.x} y1={from.y} x2={to.x} y2={to.y} /><circle className="network-packet" cx={x} cy={y} r="5" /><text className="network-label" x={x + 8} y={y - 8}>{pulse.kind}</text></g>; })}{nodes.map((node) => <g key={node.id} className={`network-node ${node.role} ${node.online ? "" : "offline"}`}><circle cx={positions[node.id].x} cy={positions[node.id].y} r="25" /><text x={positions[node.id].x} y={positions[node.id].y + 4} textAnchor="middle">{node.id}</text><text className="network-role" x={positions[node.id].x} y={positions[node.id].y + 42} textAnchor="middle">{node.online ? node.role : "offline"}</text></g>)}</svg><div className="network-legend"><span><i className="legend-dot leader" /> leader</span><span><i className="legend-dot follower" /> follower</span><span><i className="legend-line" /> RPC in flight</span></div></div>; }
