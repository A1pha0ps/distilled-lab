package main

// This starter deliberately uses only the Go standard library. It is a small
// event-driven lab: the Go process owns the state, and the browser only renders
// snapshots/events and sends explicit controls.

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Node struct {
	ID     string `json:"id"`
	Role   string `json:"role"`
	Term   int    `json:"term"`
	Online bool   `json:"online"`
	Log    int    `json:"log"`
	Commit int    `json:"commit"`
}

type Event struct {
	ID   int    `json:"id"`
	At   string `json:"at"`
	Tone string `json:"tone"`
	Text string `json:"text"`
}

type RPC struct {
	ID     int    `json:"id"`
	From   string `json:"from"`
	To     string `json:"to"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}

type Message struct {
	Type  string  `json:"type"`
	Nodes []Node  `json:"nodes,omitempty"`
	Event *Event  `json:"event,omitempty"`
	RPC   *RPC    `json:"rpc,omitempty"`
}

type Lab struct {
	mu      sync.Mutex
	nodes   []Node
	eventID int
	clients map[chan []byte]struct{}
}

func newLab() *Lab {
	nodes := make([]Node, 5)
	for i := range nodes {
		nodes[i] = Node{ID: fmt.Sprintf("n-%02d", i+1), Role: "follower", Term: 1, Online: true, Log: 3, Commit: 3}
	}
	nodes[0].Role = "leader"
	return &Lab{nodes: nodes, clients: map[chan []byte]struct{}{}}
}

func (l *Lab) snapshot() Message { return Message{Type: "snapshot", Nodes: append([]Node(nil), l.nodes...)} }

func (l *Lab) emit(tone, text string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.eventID++
	message := Message{Type: "event", Event: &Event{ID: l.eventID, At: time.Now().Format("15:04:05.000"), Tone: tone, Text: text}}
	data, _ := json.Marshal(message)
	for client := range l.clients {
		select { case client <- data: default: }
	}
}

func (l *Lab) emitRPC(from, to, kind string) {
	l.mu.Lock()
	l.eventID++
	message := Message{Type: "rpc", RPC: &RPC{ID: l.eventID, From: from, To: to, Kind: kind, Status: "sent"}}
	data, _ := json.Marshal(message)
	for client := range l.clients {
		select { case client <- data: default: }
	}
	l.mu.Unlock()
}

func (l *Lab) broadcastSnapshot() {
	l.mu.Lock()
	data, _ := json.Marshal(l.snapshot())
	for client := range l.clients { select { case client <- data: default: } }
	l.mu.Unlock()
}

func (l *Lab) step() {
	l.mu.Lock()
	leader := -1
	for i := range l.nodes { if l.nodes[i].Online && l.nodes[i].Role == "leader" { leader = i } }
	if leader >= 0 {
		leaderID := l.nodes[leader].ID
		targets := make([]string, 0, len(l.nodes)-1)
		for i := range l.nodes { if i != leader && l.nodes[i].Online { targets = append(targets, l.nodes[i].ID) } }
		l.mu.Unlock()
		for _, target := range targets { l.emitRPC(leaderID, target, "heartbeat") }
		l.emit("blue", leaderID+" sent heartbeat to live peers")
		return
	}
	for i := range l.nodes { if l.nodes[i].Online { l.nodes[i].Role = "follower"; l.nodes[i].Term++ } }
	for i := range l.nodes { if l.nodes[i].Online { l.nodes[i].Role = "leader"; l.mu.Unlock(); l.emit("green", l.nodes[i].ID+" won a majority and became leader"); l.broadcastSnapshot(); return } }
	l.mu.Unlock()
	l.emit("red", "election stalled: no live nodes")
}

func (l *Lab) control(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct{ Action string `json:"action"` }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
	switch body.Action {
	case "step": l.step()
	case "kill-leader":
		crashed := ""
		l.mu.Lock(); for i := range l.nodes { if l.nodes[i].Role == "leader" && l.nodes[i].Online { l.nodes[i].Online = false; l.nodes[i].Role = "follower"; crashed = l.nodes[i].ID; break } }; l.mu.Unlock()
		if crashed != "" { l.emit("red", crashed+" crashed — election required") }
		l.broadcastSnapshot()
	case "reset": l.mu.Lock(); l.nodes = newLab().nodes; l.mu.Unlock(); l.emit("green", "lab reset to a clean cluster"); l.broadcastSnapshot()
	default: http.Error(w, "unknown action", http.StatusBadRequest); return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (l *Lab) events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	flusher, ok := w.(http.Flusher); if !ok { http.Error(w, "stream unsupported", http.StatusInternalServerError); return }
	client := make(chan []byte, 8)
	l.mu.Lock(); l.clients[client] = struct{}{}; snapshot, _ := json.Marshal(l.snapshot()); l.mu.Unlock()
	defer func() { l.mu.Lock(); delete(l.clients, client); l.mu.Unlock() }()
	fmt.Fprintf(w, "data: %s\n\n", snapshot); flusher.Flush()
	for { select { case <-r.Context().Done(): return; case data := <-client: fmt.Fprintf(w, "data: %s\n\n", data); flusher.Flush() } }
}

func main() {
	lab := newLab()
	http.HandleFunc("/events", lab.events)
	http.HandleFunc("/control", lab.control)
	log.Println("Go lab listening on http://localhost:8787")
	log.Fatal(http.ListenAndServe(":8787", nil))
}
