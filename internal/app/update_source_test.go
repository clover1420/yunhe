package app

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func updateTestData() []byte {
	data := make([]byte, 3*updateChunkSize+123)
	for i := range data {
		data[i] = byte(i * 7)
	}
	return data
}

func useUpdateTestMirror(t *testing.T, srv *httptest.Server) {
	t.Helper()
	old := updateMirrors
	updateMirrors = []string{srv.URL + "/"}
	t.Cleanup(func() { updateMirrors = old })
}

func TestUpdateSourceDownloadsInRanges(t *testing.T) {
	data := updateTestData()
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.ServeContent(w, r, "app.tar.gz", time.Time{}, bytes.NewReader(data))
	}))
	defer srv.Close()
	useUpdateTestMirror(t, srv)

	s := &mirroredUpdateSource{client: srv.Client()}
	body, err := s.Open(context.Background(), "https://github.com/o/r/releases/download/v1/app.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("downloaded %d bytes, want %d", len(got), len(data))
	}
	if requests < 2 {
		t.Fatalf("%d requests, want the download split into ranges", requests)
	}
}

func TestUpdateSourceFallsBackWithoutRanges(t *testing.T) {
	data := updateTestData()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No Accept-Ranges: the whole file, whatever the range asked.
		w.Write(data)
	}))
	defer srv.Close()
	useUpdateTestMirror(t, srv)

	s := &mirroredUpdateSource{client: srv.Client()}
	body, err := s.Open(context.Background(), "https://github.com/o/r/releases/download/v1/app.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("downloaded %d bytes, want %d", len(got), len(data))
	}
}

func TestUpdateSourceOrderPrefersLastAnswer(t *testing.T) {
	old := updateMirrors
	updateMirrors = []string{"https://a/", "https://b/"}
	defer func() { updateMirrors = old }()

	s := &mirroredUpdateSource{}
	order := s.order()
	if len(order) != 3 || order[len(order)-1] != "" {
		t.Fatalf("order = %q, want the mirrors then GitHub", order)
	}
	s.setBest("https://b/")
	order = s.order()
	if order[0] != "https://b/" || order[len(order)-1] != "" {
		t.Fatalf("order = %q, want the last answer first and GitHub last", order)
	}
}
