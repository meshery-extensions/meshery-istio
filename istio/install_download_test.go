package istio

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/layer5io/meshery-adapter-library/adapter"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// A release that GitHub does not serve used to crash the adapter: the error was
// built from a nil error.
func TestDownloadTarReportsStatus(t *testing.T) {
	old := http.DefaultClient.Transport
	t.Cleanup(func() { http.DefaultClient.Transport = old })
	http.DefaultClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
	})

	_, err := downloadTar("istio-0.0.1", "0.0.1")
	if err == nil {
		t.Fatal("expected an error for a release that does not exist")
	}
	for _, want := range []string{"404 Not Found", "istio-0.0.1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

// The adapter reuses a release folder that is already there, so a failed
// extraction must not leave one behind.
func TestFailedExtractionIsNotReused(t *testing.T) {
	if platform == "windows" {
		t.Skip("the release for Windows is a zip, these archives are tar files")
	}
	oldLocation, oldTransport := downloadLocation, http.DefaultClient.Transport
	t.Cleanup(func() { downloadLocation, http.DefaultClient.Transport = oldLocation, oldTransport })
	downloadLocation = t.TempDir()

	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	for _, header := range []*tar.Header{
		{Name: "istio-0.0.1/", Typeflag: tar.TypeDir, Mode: 0750},
		{Name: "istio-0.0.1/link", Typeflag: tar.TypeSymlink, Linkname: "elsewhere"},
	} {
		if err := tw.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	downloads := 0
	http.DefaultClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		downloads++
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Body: io.NopCloser(bytes.NewReader(archive.Bytes())), Request: req}, nil
	})

	mesh := &Istio{Adapter: adapter.Adapter{Log: getLoggerHandler(t)}}
	for call := 1; call <= 2; call++ {
		if _, err := mesh.getIstioRelease("0.0.1"); err == nil {
			t.Fatalf("call %d: expected an error for a release that cannot be unpacked", call)
		}
		if _, err := os.Stat(path.Join(downloadLocation, "istio-0.0.1")); !os.IsNotExist(err) {
			t.Errorf("call %d: the partly unpacked release is still there (stat error: %v)", call, err)
		}
	}
	if downloads != 2 {
		t.Errorf("downloads = %d, want 2", downloads)
	}
}

type readFunc func([]byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

// While one install is still unpacking, another one must not see the release
// folder, because it would use it as it is.
func TestReleaseAppearsOnlyWhenComplete(t *testing.T) {
	if platform == "windows" {
		t.Skip("the release for Windows is a zip, these archives are tar files")
	}
	oldLocation, oldTransport := downloadLocation, http.DefaultClient.Transport
	t.Cleanup(func() { downloadLocation, http.DefaultClient.Transport = oldLocation, oldTransport })
	downloadLocation = t.TempDir()
	release := path.Join(downloadLocation, "istio-0.0.1")

	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "istio-0.0.1/", Typeflag: tar.TypeDir, Mode: 0750}); err != nil {
		t.Fatal(err)
	}
	if err := gz.Flush(); err != nil {
		t.Fatal(err)
	}
	firstPart := archive.Len()
	if err := tw.WriteHeader(&tar.Header{Name: "istio-0.0.1/manifest.yaml", Typeflag: tar.TypeReg, Mode: 0600, Size: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte("ok")); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}

	checked := false
	http.DefaultClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		// The folder entry is unpacked before the rest of the archive is read.
		rest := bytes.NewReader(archive.Bytes()[firstPart:])
		body := io.MultiReader(bytes.NewReader(archive.Bytes()[:firstPart]), readFunc(func(p []byte) (int, error) {
			if !checked {
				checked = true
				if _, err := os.Stat(release); !os.IsNotExist(err) {
					t.Errorf("the release folder is visible before it is complete (stat error: %v)", err)
				}
			}
			return rest.Read(p)
		}))
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Body: io.NopCloser(body), Request: req}, nil
	})

	mesh := &Istio{Adapter: adapter.Adapter{Log: getLoggerHandler(t)}}
	if _, err := mesh.getIstioRelease("0.0.1"); err != nil {
		t.Fatal(err)
	}
	if !checked {
		t.Error("the archive was not read in two parts")
	}
	if _, err := os.Stat(path.Join(release, "manifest.yaml")); err != nil {
		t.Error(err)
	}
	entries, err := os.ReadDir(downloadLocation)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("%d entries in the download folder, want only the release", len(entries))
	}
}

func TestTarxzfRejectsUnsupportedEntry(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "istio/link", Typeflag: tar.TypeSymlink, Linkname: "elsewhere"}); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}

	err := tarxzf(t.TempDir(), &buf)
	if err == nil {
		t.Fatal("expected an error for a symlink entry")
	}
	if !strings.Contains(err.Error(), "istio/link") {
		t.Errorf("error %q does not name the entry", err)
	}
}
