package istio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/layer5io/meshery-adapter-library/adapter"
)

// The release is unpacked under downloadLocation, so that is where the bundled
// istioctl has to be looked up when it is not installed on the machine.
func TestGetExecutableFindsBundledIstioctl(t *testing.T) {
	old := downloadLocation
	t.Cleanup(func() { downloadLocation = old })
	downloadLocation = t.TempDir()
	t.Setenv("PATH", t.TempDir())

	const release, dirName = "0.0.1-test", "istio-0.0.1-test"
	want := filepath.Join(downloadLocation, dirName, "bin", generatePlatformSpecificBinaryName("istioctl", platform))
	if err := os.MkdirAll(filepath.Dir(want), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(want, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	istio := &Istio{Adapter: adapter.Adapter{Log: getLoggerHandler(t)}}
	got, err := istio.getExecutable(release, dirName)
	if err != nil {
		t.Fatalf("bundled istioctl not found: %v", err)
	}
	if filepath.Clean(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
