package istio

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"testing"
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
