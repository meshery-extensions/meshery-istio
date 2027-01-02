package istio

import (
	"testing"
	"time"

	"github.com/layer5io/meshery-adapter-library/meshes"
)

// Regression test for #789: RunVet closed its event channel as soon as it had
// started the per-cluster goroutines, so events were lost and the first send
// from a goroutine panicked with "send on closed channel". The channel must
// stay open until every goroutine has finished sending.
func TestRunVetDeliversEventsBeforeClosingChannel(t *testing.T) {
	ch := make(chan *meshes.EventsResponse, 1)

	// Invalid kubeconfigs make each goroutine report an error event
	// without needing a cluster.
	go (&Istio{}).RunVet(ch, []string{"not-a-kubeconfig", "also-not-a-kubeconfig"})

	var events []*meshes.EventsResponse
	timeout := time.After(30 * time.Second)
loop:
	for {
		select {
		case e, ok := <-ch:
			if !ok {
				break loop
			}
			events = append(events, e)
		case <-timeout:
			t.Fatal("timed out waiting for RunVet to close the channel")
		}
	}

	if len(events) != 2 {
		t.Fatalf("expected one error event per kubeconfig before the channel closed, got %d", len(events))
	}
	for _, e := range events {
		if e.EventType != meshes.EventType_ERROR {
			t.Errorf("expected error event, got %v: %s", e.EventType, e.Summary)
		}
		// Metadata must come from the constructed meshkit error, not the
		// raw client error: errors.GetCode/GetCause/GetRemedy panic on a
		// non-meshkit (or nil) error.
		if e.ErrorCode == "" || e.Details == "" {
			t.Errorf("expected error code and details from constructed error, got code=%q details=%q", e.ErrorCode, e.Details)
		}
	}
}

func TestRunVetClosesChannelWithNoKubeconfigs(t *testing.T) {
	ch := make(chan *meshes.EventsResponse, 1)

	go (&Istio{}).RunVet(ch, nil)

	select {
	case e, ok := <-ch:
		if ok {
			t.Fatalf("expected no events, got %v", e)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("timed out waiting for RunVet to close the channel")
	}
}
