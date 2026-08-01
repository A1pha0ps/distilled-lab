package framework

import "testing"

type testSink struct{ sent, dropped, events int }

func (s *testSink) Event(Event) { s.events++ }
func (s *testSink) RPC(r RPC) {
	if r.Status == "sent" {
		s.sent++
	}
	if r.Status == "dropped" {
		s.dropped++
	}
}

func TestNetworkQueuesThenDelivers(t *testing.T) {
	sink := &testSink{}
	network := NewNetwork(sink)
	network.Send("n-01", "n-02", "ping", "hello")
	if len(network.Queue) != 1 {
		t.Fatalf("expected one queued message, got %d", len(network.Queue))
	}
	if !network.Step() {
		t.Fatal("expected Step to deliver a message")
	}
	if sink.sent != 1 || sink.events != 1 {
		t.Fatalf("expected one sent RPC and event, got %d and %d", sink.sent, sink.events)
	}
}

func TestPartitionDropsTraffic(t *testing.T) {
	sink := &testSink{}
	network := NewNetwork(sink)
	network.Partition([]string{"n-01"}, []string{"n-02"})
	network.Send("n-01", "n-02", "ping", "hello")
	if len(network.Queue) != 0 {
		t.Fatal("partitioned message should not be queued")
	}
	if sink.dropped != 1 {
		t.Fatalf("expected one dropped RPC, got %d", sink.dropped)
	}
}
