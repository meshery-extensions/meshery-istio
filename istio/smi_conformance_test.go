package istio

import (
	"errors"
	"reflect"
	"testing"

	"github.com/layer5io/meshery-adapter-library/adapter"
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

// RunSMITest workers share endpoint and result state across kubeconfigs, so
// clusters must be run one at a time, each with only its own kubeconfig, and
// a failure on one cluster must not stop the others from running.
func TestRunSMITestPerClusterRunsSequentiallyAndCollectsErrors(t *testing.T) {
	var calls [][]string
	run := func(opts adapter.SMITestOptions) error {
		calls = append(calls, opts.Kubeconfigs)
		if opts.Kubeconfigs[0] == "kubeconfig-b" {
			return errors.New("cluster b failed")
		}
		return nil
	}

	errs := runSMITestPerCluster(run, "test-operation", "test-manifest",
		[]string{"kubeconfig-a", "kubeconfig-b", "kubeconfig-c"})

	want := [][]string{{"kubeconfig-a"}, {"kubeconfig-b"}, {"kubeconfig-c"}}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("runSMITestPerCluster() calls = %v, want one call per kubeconfig %v", calls, want)
	}
	if len(errs) != 1 || errs[0].Error() != "cluster b failed" {
		t.Errorf("runSMITestPerCluster() errors = %v, want only cluster b's error", errs)
	}
}
