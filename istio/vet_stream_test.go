package istio

import (
	"io"
	"testing"
	"time"

	"github.com/layer5io/meshery-adapter-library/adapter"
	"github.com/layer5io/meshery-adapter-library/meshes"
	"github.com/layer5io/meshkit/logger"
	"github.com/layer5io/meshkit/utils/events"
)

// collectEvents returns the n events published to sub, failing the test if
// they don't arrive in time or more follow. Events are published on their own
// goroutines, so an extra one may arrive after the first n.
func collectEvents(t *testing.T, sub chan interface{}, n int) []*meshes.EventsResponse {
	t.Helper()
	var got []*meshes.EventsResponse
	for len(got) < n {
		select {
		case e := <-sub:
			got = append(got, e.(*meshes.EventsResponse))
		case <-time.After(5 * time.Second):
			t.Fatalf("got %d events, want %d", len(got), n)
		}
	}
	select {
	case e := <-sub:
		t.Fatalf("got an extra event %q, want %d events", e.(*meshes.EventsResponse).Summary, n)
	case <-time.After(200 * time.Millisecond):
	}
	return got
}

func TestStreamVetResults(t *testing.T) {
	tests := []struct {
		name          string
		results       []meshes.EventType
		wantCompleted string
		wantType      meshes.EventType
	}{
		{name: "no vetter reports", wantCompleted: "Istio vet completed", wantType: meshes.EventType_INFO},
		{
			name:          "notes and warnings",
			results:       []meshes.EventType{meshes.EventType_INFO, meshes.EventType_WARN, meshes.EventType_INFO},
			wantCompleted: "Istio vet completed",
			wantType:      meshes.EventType_INFO,
		},
		{
			name:          "vetters report errors",
			results:       []meshes.EventType{meshes.EventType_INFO, meshes.EventType_ERROR, meshes.EventType_ERROR},
			wantCompleted: "Istio vet completed with 2 error(s)",
			wantType:      meshes.EventType_ERROR,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := logger.New("test", logger.Options{Output: io.Discard})
			if err != nil {
				t.Fatal(err)
			}
			streamer := events.NewEventStreamer()
			sub := make(chan interface{}, 10)
			streamer.Subscribe(sub)
			istio := &Istio{Adapter: adapter.Adapter{Log: log, EventStreamer: streamer}}

			results := make(chan *meshes.EventsResponse, len(tt.results))
			for _, et := range tt.results {
				// Vet results don't know the operation they belong to.
				results <- &meshes.EventsResponse{EventType: et, Summary: "Vetter result", Details: "details"}
			}
			close(results)

			ee := &meshes.EventsResponse{OperationId: "op-1", Component: "adapter", ComponentName: "istio"}
			istio.streamVetResults(ee, results)

			var completed []*meshes.EventsResponse
			for _, e := range collectEvents(t, sub, len(tt.results)+1) {
				if e.OperationId != "op-1" || e.Component != "adapter" || e.ComponentName != "istio" {
					t.Errorf("event %q has operation %q, component %q/%q; want op-1, adapter/istio",
						e.Summary, e.OperationId, e.Component, e.ComponentName)
				}
				if e.Summary != "Vetter result" {
					completed = append(completed, e)
				}
			}
			if len(completed) != 1 {
				t.Fatalf("got %d completion events, want 1", len(completed))
			}
			if completed[0].Summary != tt.wantCompleted || completed[0].EventType != tt.wantType {
				t.Errorf("completion event = %q (type %v), want %q (type %v)",
					completed[0].Summary, completed[0].EventType, tt.wantCompleted, tt.wantType)
			}
		})
	}
}
