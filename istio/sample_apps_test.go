package istio

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/layer5io/meshery-adapter-library/adapter"
	"github.com/layer5io/meshery-adapter-library/common"
	"github.com/layer5io/meshery-adapter-library/meshes"
	"github.com/layer5io/meshery-adapter-library/status"
	meshkitCfg "github.com/layer5io/meshkit/config"
	"github.com/layer5io/meshkit/utils/events"
)

// fixedOperations is a config that only holds the operations.
type fixedOperations struct {
	meshkitCfg.Handler
	operations adapter.Operations
}

func (f fixedOperations) GetObject(_ string, result interface{}) error {
	*result.(*adapter.Operations) = f.operations
	return nil
}

const serviceManifest = `{"apiVersion": "v1", "kind": "Service", "metadata": {"name": "app"}}`

// Nothing listens on this address, so every apply fails.
const unreachableKubeconfig = `apiVersion: v1
kind: Config
current-context: test
contexts: [{name: test, context: {cluster: test, user: test}}]
clusters: [{name: test, cluster: {server: "http://127.0.0.1:1"}}]
users: [{name: test, user: {}}]
`

// SetKey and SetObject let CreateKubeconfigs run without writing a file.
func (fixedOperations) SetKey(string, string) {}

func (fixedOperations) SetObject(string, interface{}) error { return nil }

// A failed sample app used to be reported as a failed Istio install.
func TestApplyOperationNamesFailedSampleApp(t *testing.T) {
	for _, tc := range []struct {
		name  string
		isDel bool
		want  string
	}{
		{"install", false, "Error while " + status.Installing + " Book Info application"},
		{"remove", true, "Error while " + status.Removing + " Book Info application"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			streamer := events.NewEventStreamer()
			received := make(chan interface{}, 1)
			streamer.Subscribe(received)
			istio := &Istio{Adapter: adapter.Adapter{
				Config: fixedOperations{operations: adapter.Operations{
					common.BookInfoOperation: &adapter.Operation{
						Templates:            []adapter.Template{serviceManifest},
						AdditionalProperties: map[string]string{common.ServiceName: "Book Info"},
					},
				}},
				KubeconfigHandler: fixedOperations{},
				Log:               getLoggerHandler(t),
				EventStreamer:     streamer,
			}}

			_, installErr := istio.installSampleApp("default", tc.isDel, []adapter.Template{serviceManifest}, []string{unreachableKubeconfig})
			if installErr == nil {
				t.Fatal("the sample app has to fail for this test")
			}
			if err := istio.ApplyOperation(context.Background(), adapter.OperationRequest{
				OperationName:     common.BookInfoOperation,
				Namespace:         "default",
				IsDeleteOperation: tc.isDel,
				K8sConfigs:        []string{unreachableKubeconfig},
			}); err != nil {
				t.Fatal(err)
			}

			select {
			case got := <-received:
				event, ok := got.(*meshes.EventsResponse)
				if !ok {
					t.Fatalf("unexpected event %T", got)
				}
				if event.Summary != tc.want {
					t.Errorf("summary = %q, want %q", event.Summary, tc.want)
				}
				if !strings.Contains(event.Details, installErr.Error()) {
					t.Errorf("details %q do not contain the error %q", event.Details, installErr)
				}
			case <-time.After(30 * time.Second):
				t.Fatal("no event received")
			}
		})
	}
}
