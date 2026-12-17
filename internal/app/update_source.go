package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"
)

// updateRepository is the GitHub repository that publishes the releases,
// as mygo.json's updates.github names it.
const updateRepository = "clover1420/yunhe"

// updateMirrors forward GitHub through a mirror that is quicker where
// GitHub's own download is slow, fastest first. The manifest's files are
// signed with the key the app was built with, so a mirror cannot forge an
// update.
var updateMirrors = []string{
	"https://gh-proxy.org/",
	"https://gh-proxy.com/",
	"https://ghfast.top/",
}

// updateChunkSize and updateWorkers split a download into ranges that run
// at once: one connection to GitHub's store is throttled, while several
// share the network's capacity.
const (
	updateChunkSize  = 512 << 10
	updateWorkers    = 16
	updateChunkTries = 3
	updateChunkWait  = time.Minute
	updateRaceWait   = 20 * time.Second
	updateProbeWait  = 8 * time.Second
)

// useUpdateMirrors makes the updater read the release's manifest and fetch
// its files through a mirror when one answers, and from GitHub otherwise.
// It must run before App.Run.
func useUpdateMirrors() {
	mygo.Updater.SetSource(&mirroredUpdateSource{client: newUpdateClient()})
}

func newUpdateClient() *http.Client {
	// No Client.Timeout: an archive takes as long as it takes; each request
	// has its own deadline.
	return &http.Client{Transport: netproxy.Transport().Clone()}
}

// mirroredUpdateSource is the UpdateSource of a release on GitHub, read
// through a mirror or GitHub itself.
type mirroredUpdateSource struct {
	client *http.Client

	mu   sync.Mutex
	best string // the mirror that answered last, "" for GitHub
}

func (s *mirroredUpdateSource) Manifest(ctx context.Context, prereleases bool) (io.ReadCloser, error) {
	// The app publishes no prereleases; the latest release is what both
	// asks of it.
	name := "update-" + runtime.GOOS + "-" + runtime.GOARCH + ".json"
	raw := "https://github.com/" + updateRepository + "/releases/latest/download/" + name
	return s.race(ctx, raw)
}

// race asks every source for raw at once and returns the first answer. A
// manifest is small, and the source that answers it first is the one whose
// download is likelier to be quick.
func (s *mirroredUpdateSource) race(ctx context.Context, raw string) (io.ReadCloser, error) {
	type answer struct {
		body   io.ReadCloser
		prefix string
		idx    int
		cancel context.CancelFunc
		err    error
	}
	prefixes := s.order()
	ch := make(chan answer, len(prefixes))
	cancels := make([]context.CancelFunc, len(prefixes))
	for i, prefix := range prefixes {
		reqCtx, cancel := context.WithTimeout(ctx, updateRaceWait)
		cancels[i] = cancel
		go func(idx int, prefix string, ctx context.Context, cancel context.CancelFunc) {
			body, err := s.get(ctx, prefix+raw)
			ch <- answer{body, prefix, idx, cancel, err}
		}(i, prefix, reqCtx, cancel)
	}
	var firstErr error
	remaining := len(prefixes)
	for remaining > 0 {
		a := <-ch
		remaining--
		if a.err == nil {
			// Keep the winner's context alive until its body is closed; the
			// others are cancelled so their requests end at once.
			for i, cancel := range cancels {
				if i != a.idx {
					cancel()
				}
			}
			for i := 0; i < remaining; i++ {
				r := <-ch
				r.cancel()
				if r.err == nil {
					r.body.Close()
				}
			}
			s.setBest(a.prefix)
			return &contextBody{ReadCloser: a.body, cancel: a.cancel}, nil
		}
		a.cancel()
		if firstErr == nil {
			firstErr = a.err
		}
	}
	return nil, firstErr
}

// contextBody keeps the request context of a response body alive until the
// body is closed, so it stays readable after race returns.
type contextBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *contextBody) Close() error {
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}

// Open downloads url, in ranges at once when the source serves them.
func (s *mirroredUpdateSource) Open(ctx context.Context, raw string) (io.ReadCloser, error) {
	size, prefix, err := s.probe(ctx, raw)
	if err != nil {
		// No ranges: one connection, as the updater would make.
		return s.open(ctx, raw)
	}
	return startParallel(ctx, s, raw, prefix, size), nil
}

// probe asks for the first byte of raw to learn its size, from the source
// that answers first.
func (s *mirroredUpdateSource) probe(ctx context.Context, raw string) (int64, string, error) {
	var lastErr error
	for _, prefix := range s.order() {
		reqCtx, cancel := context.WithTimeout(ctx, updateProbeWait)
		size, err := s.probeAt(reqCtx, prefix+raw)
		cancel()
		if err == nil {
			s.setBest(prefix)
			return size, prefix, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	return 0, "", lastErr
}

func (s *mirroredUpdateSource) probeAt(ctx context.Context, url string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "mygo-updater")
	req.Header.Set("Range", "bytes=0-0")
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return 0, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	// Content-Range: bytes 0-0/<size>
	_, total, ok := strings.Cut(resp.Header.Get("Content-Range"), "/")
	if !ok {
		return 0, fmt.Errorf("GET %s: no size", url)
	}
	size, err := strconv.ParseInt(total, 10, 64)
	if err != nil || size <= 0 {
		return 0, fmt.Errorf("GET %s: invalid size %q", url, total)
	}
	return size, nil
}

// open downloads raw over one connection, from the first source that
// answers.
func (s *mirroredUpdateSource) open(ctx context.Context, raw string) (io.ReadCloser, error) {
	var lastErr error
	for _, prefix := range s.order() {
		body, err := s.get(ctx, prefix+raw)
		if err == nil {
			s.setBest(prefix)
			return body, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	return nil, lastErr
}

func (s *mirroredUpdateSource) get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mygo-updater")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp.Body, nil
}

// order lists the sources to try, the last answer first, GitHub last.
func (s *mirroredUpdateSource) order() []string {
	s.mu.Lock()
	best := s.best
	s.mu.Unlock()
	out := make([]string, 0, len(updateMirrors)+1)
	if best != "" {
		out = append(out, best)
	}
	for _, m := range updateMirrors {
		if m != best {
			out = append(out, m)
		}
	}
	return append(out, "")
}

func (s *mirroredUpdateSource) setBest(prefix string) {
	s.mu.Lock()
	s.best = prefix
	s.mu.Unlock()
}

// parallelBody reads the ranges startParallel downloads, in order.
type parallelBody struct {
	src    *mirroredUpdateSource
	ctx    context.Context
	cancel context.CancelFunc
	raw    string
	size   int64
	chunks []*updateChunk

	next int
	off  int
	done bool
	err  error
}

type updateChunk struct {
	data  []byte
	err   error
	ready chan struct{}
}

// startParallel begins downloading raw, size bytes, from prefix in ranges.
func startParallel(ctx context.Context, s *mirroredUpdateSource, raw, prefix string, size int64) *parallelBody {
	ctx, cancel := context.WithCancel(ctx)
	b := &parallelBody{src: s, ctx: ctx, cancel: cancel, raw: raw, size: size}
	count := (size + updateChunkSize - 1) / updateChunkSize
	b.chunks = make([]*updateChunk, count)
	jobs := make(chan int, updateWorkers)
	for i := range b.chunks {
		b.chunks[i] = &updateChunk{ready: make(chan struct{})}
	}
	for range updateWorkers {
		go func() {
			for i := range jobs {
				c := b.chunks[i]
				c.data, c.err = s.fetchChunk(ctx, raw, i, size)
				close(c.ready)
			}
		}()
	}
	go func() {
		defer close(jobs)
		for i := range b.chunks {
			select {
			case jobs <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return b
}

// fetchChunk downloads the range of chunk i, trying the sources in turn.
func (s *mirroredUpdateSource) fetchChunk(ctx context.Context, raw string, i int, size int64) ([]byte, error) {
	start := int64(i) * updateChunkSize
	end := min(start+updateChunkSize, size) - 1
	want := end - start + 1
	order := s.order()
	var lastErr error
	for try := 0; try < updateChunkTries; try++ {
		if ctx.Err() != nil {
			break
		}
		prefix := order[try%len(order)]
		reqCtx, cancel := context.WithTimeout(ctx, updateChunkWait)
		data, err := s.fetchRange(reqCtx, prefix+raw, start, end, want)
		cancel()
		if err == nil {
			s.setBest(prefix)
			return data, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = ctx.Err()
	}
	return nil, lastErr
}

func (s *mirroredUpdateSource) fetchRange(ctx context.Context, url string, start, end, want int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mygo-updater")
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, want))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != want {
		return nil, fmt.Errorf("GET %s: read %d of %d bytes", url, len(data), want)
	}
	return data, nil
}

func (b *parallelBody) Read(p []byte) (int, error) {
	for {
		if b.err != nil {
			return 0, b.err
		}
		if b.next >= len(b.chunks) {
			return 0, io.EOF
		}
		c := b.chunks[b.next]
		select {
		case <-c.ready:
		case <-b.ctx.Done():
			b.err = b.ctx.Err()
			return 0, b.err
		}
		if c.err != nil {
			b.err = c.err
			return 0, b.err
		}
		if b.off >= len(c.data) {
			b.next, b.off = b.next+1, 0
			continue
		}
		n := copy(p, c.data[b.off:])
		b.off += n
		return n, nil
	}
}

func (b *parallelBody) Close() error {
	if !b.done {
		b.done = true
		b.cancel()
	}
	return nil
}
