package istio

import (
	"reflect"
	"testing"
)

func TestSMIConformanceOptionsIncludeKubeconfigs(t *testing.T) {
	kubeConfigs := []string{"kubeconfig-a", "kubeconfig-b"}

	opts := smiConformanceOptions("test-operation", "test-manifest", kubeConfigs)

	if !reflect.DeepEqual(opts.Kubeconfigs, kubeConfigs) {
		t.Errorf("smiConformanceOptions() Kubeconfigs = %v, want %v", opts.Kubeconfigs, kubeConfigs)
	}
	if opts.OperationID != "test-operation" {
		t.Errorf("smiConformanceOptions() OperationID = %q, want %q", opts.OperationID, "test-operation")
	}
	if opts.Manifest != "test-manifest" {
		t.Errorf("smiConformanceOptions() Manifest = %q, want %q", opts.Manifest, "test-manifest")
	}
	if opts.Namespace != "meshery" {
		t.Errorf("smiConformanceOptions() Namespace = %q, want %q", opts.Namespace, "meshery")
	}
	if got := opts.Labels["istio-injection"]; got != "enabled" {
		t.Errorf("smiConformanceOptions() istio-injection label = %q, want %q", got, "enabled")
	}
}
