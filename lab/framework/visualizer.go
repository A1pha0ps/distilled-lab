package framework

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type wireMessage struct {
	Type  string      `json:"type"`
	Nodes []NodeState `json:"nodes,omitempty"`
	Event *Event      `json:"event,omitempty"`
	RPC   *RPC        `json:"rpc,omitempty"`
}

// VisualizerSink adapts framework output to the browser visualizer's SSE
// protocol. It also accepts UI controls such as "step" and "reset".
type VisualizerSink struct {
	mu       sync.Mutex
	clients  map[chan []byte]struct{}
	controls chan string
	snapshot []byte
}

func NewVisualizerSink() *VisualizerSink {
	return &VisualizerSink{clients: map[chan []byte]struct{}{}, controls: make(chan string, 16)}
}

func (s *VisualizerSink) Event(event Event) { s.broadcast(wireMessage{Type: "event", Event: &event}) }
func (s *VisualizerSink) RPC(rpc RPC)       { s.broadcast(wireMessage{Type: "rpc", RPC: &rpc}) }

func (s *VisualizerSink) Snapshot(nodes []NodeState) {
	s.broadcast(wireMessage{Type: "snapshot", Nodes: nodes})
}

func (s *VisualizerSink) Controls() <-chan string { return s.controls }

func (s *VisualizerSink) Start(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/events", s.events)
	mux.HandleFunc("/control", s.control)
	return http.ListenAndServe(addr, mux)
}

func (s *VisualizerSink) broadcast(message wireMessage) {
	data, err := json.Marshal(message)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if message.Type == "snapshot" {
		s.snapshot = data
	}
	for client := range s.clients {
		select {
		case client <- data:
		default:
		}
	}
}

func (s *VisualizerSink) events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unsupported", http.StatusInternalServerError)
		return
	}
	client := make(chan []byte, 16)
	s.mu.Lock()
	s.clients[client] = struct{}{}
	snapshot := s.snapshot
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.clients, client); s.mu.Unlock() }()
	if snapshot != nil {
		fmt.Fprintf(w, "data: %s\n\n", snapshot)
		flusher.Flush()
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case data := <-client:
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func (s *VisualizerSink) control(w http.ResponseWriter, r *http.Request) {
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
	var body struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	select {
	case s.controls <- body.Action:
	default:
	}
	w.WriteHeader(http.StatusNoContent)
}

type MultiSink []Sink

func (s MultiSink) Event(event Event) {
	for _, sink := range s {
		sink.Event(event)
	}
}
func (s MultiSink) RPC(rpc RPC) {
	for _, sink := range s {
		sink.RPC(rpc)
	}
}
