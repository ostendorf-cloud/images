// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package unsplash

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testKey = "test-access-key"

// fakeUnsplash serves /photos/random, numbering each photo so a test can tell
// a cached photo from a fresh one. Setting fail makes it answer 500.
type fakeUnsplash struct {
	t     *testing.T
	calls atomic.Int32
	fail  atomic.Bool
}

func (f *fakeUnsplash) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	n := f.calls.Add(1)
	if r.URL.Path != "/photos/random" {
		f.t.Errorf("path = %q, want /photos/random", r.URL.Path)
	}
	if got := r.Header.Get("Authorization"); got != "Client-ID "+testKey {
		f.t.Errorf("Authorization = %q", got)
	}
	if got := r.Header.Get("Accept-Version"); got != "v1" {
		f.t.Errorf("Accept-Version = %q, want v1", got)
	}
	q := r.URL.Query()
	if q.Get("orientation") != "landscape" || q.Get("query") != "mountains" {
		f.t.Errorf("query parameters = %v", q)
	}
	if f.fail.Load() {
		http.Error(w, `{"errors":["Rate Limit Exceeded"]}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{
		"alt_description": "photo %[1]d",
		"urls": {"regular": "https://images.unsplash.com/photo-%[1]d?ixid=abc&ixlib=rb-4.0.3&q=80&w=1080"},
		"links": {"html": "https://unsplash.com/photos/%[1]d"},
		"user": {"name": "Photographer %[1]d", "links": {"html": "https://unsplash.com/@user%[1]d"}}
	}`, n)
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// handlerTransport serves requests with an http.Handler in process, so the
// tests need neither network nor a listening port.
type handlerTransport struct{ h http.Handler }

func (t handlerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	t.h.ServeHTTP(rec, r)
	return rec.Result(), nil
}

func newTestCache(t *testing.T, ttl time.Duration) (*Cache, *fakeUnsplash, *fakeClock) {
	t.Helper()
	fake := &fakeUnsplash{t: t}

	client := NewClient(testKey, "mountains")
	client.BaseURL = "https://unsplash.test"
	client.HTTP = &http.Client{Transport: handlerTransport{fake}, Timeout: 5 * time.Second}

	clock := &fakeClock{now: time.Date(2026, 9, 29, 12, 0, 0, 0, time.UTC)}
	cache := NewCache(client, ttl, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	cache.Now = clock.Now
	return cache, fake, clock
}

func TestClientRandom(t *testing.T) {
	cache, _, _ := newTestCache(t, time.Minute)
	photo, ok := cache.Photo(context.Background())
	if !ok {
		t.Fatal("no photo")
	}

	img, err := url.Parse(photo.ImageURL)
	if err != nil {
		t.Fatal(err)
	}
	q := img.Query()
	if img.Host != "images.unsplash.com" || img.Path != "/photo-1" {
		t.Errorf("image URL = %q", photo.ImageURL)
	}
	if q.Get("w") != "2400" || q.Get("q") != "80" || q.Get("ixid") != "abc" || q.Get("ixlib") != "rb-4.0.3" {
		t.Errorf("image URL parameters = %v", q)
	}

	for name, link := range map[string]string{"page": photo.PageURL, "photographer": photo.PhotographerURL} {
		u, err := url.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
		if u.Query().Get("utm_source") != "404.ostendorf.cloud" || u.Query().Get("utm_medium") != "referral" {
			t.Errorf("%s link %q lacks referral parameters", name, link)
		}
	}
	if photo.PhotographerURL != "https://unsplash.com/@user1?utm_medium=referral&utm_source=404.ostendorf.cloud" {
		t.Errorf("photographer URL = %q", photo.PhotographerURL)
	}
	if photo.PhotographerName != "Photographer 1" {
		t.Errorf("photo = %+v", photo)
	}
}

func TestImageURLRejectsOtherHosts(t *testing.T) {
	for _, raw := range []string{
		"http://images.unsplash.com/photo-1",
		"https://evil.example/photo-1",
		"javascript:alert(1)",
	} {
		if _, err := imageURL(raw); err == nil {
			t.Errorf("imageURL(%q) accepted", raw)
		}
	}
}

func TestInvalidPhotosAreRejected(t *testing.T) {
	const valid = `{"urls":{"regular":"https://images.unsplash.com/p"},"links":{"html":"https://unsplash.com/p"},"user":{"name":"Ada","links":{"html":"https://unsplash.com/@ada"}}}`
	random := func(body string) error {
		client := NewClient(testKey, "mountains")
		client.HTTP = &http.Client{Transport: handlerTransport{http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, body)
		})}}
		_, err := client.Random(context.Background())
		return err
	}
	if err := random(valid); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string][2]string{
		"image on another host":  {"https://images.unsplash.com/p", "https://images.example.com/p"},
		"image without TLS":      {"https://images.unsplash.com/p", "http://images.unsplash.com/p"},
		"image with credentials": {"https://images.unsplash.com/p", "https://images.unsplash.com@example.com/p"},
		"photo link as script":   {"https://unsplash.com/p", "javascript:alert(1)"},
		"profile without TLS":    {"https://unsplash.com/@ada", "http://unsplash.com/@ada"},
		"missing photographer":   {`"Ada"`, `""`},
		"no JSON":                {"{", "<"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := random(strings.Replace(valid, change[0], change[1], 1)); err == nil {
				t.Error("photo accepted")
			}
		})
	}
}

func TestFailuresDoNotLogTheKey(t *testing.T) {
	for name, transport := range map[string]http.RoundTripper{
		"refused": handlerTransport{http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, r.Header.Get("Authorization"), http.StatusUnauthorized)
		})},
		"no connection": failingTransport{},
	} {
		t.Run(name, func(t *testing.T) {
			var logs strings.Builder
			client := NewClient(testKey, "mountains")
			client.HTTP = &http.Client{Transport: transport}
			cache := NewCache(client, time.Minute, slog.New(slog.NewJSONHandler(&logs, nil)))
			if _, ok := cache.Photo(context.Background()); ok {
				t.Fatal("got a photo")
			}
			if got := logs.String(); !strings.Contains(got, "refresh photo") || strings.Contains(got, testKey) {
				t.Errorf("log = %s", got)
			}
		})
	}
}

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection refused")
}

func TestCacheRefreshesOnlyAfterTTL(t *testing.T) {
	cache, fake, clock := newTestCache(t, 15*time.Minute)
	ctx := context.Background()

	first, _ := cache.Photo(ctx)
	clock.Advance(14 * time.Minute)
	for range 10 {
		if p, _ := cache.Photo(ctx); p != first {
			t.Fatalf("photo changed before the TTL: %+v", p)
		}
	}
	if n := fake.calls.Load(); n != 1 {
		t.Fatalf("API calls before the TTL = %d, want 1", n)
	}

	clock.Advance(time.Minute)
	second, _ := cache.Photo(ctx)
	if second == first {
		t.Fatal("photo not refreshed after the TTL")
	}
	if n := fake.calls.Load(); n != 2 {
		t.Fatalf("API calls after the TTL = %d, want 2", n)
	}
}

func TestCacheErrorKeepsLastPhoto(t *testing.T) {
	cache, fake, clock := newTestCache(t, 15*time.Minute)
	ctx := context.Background()

	first, _ := cache.Photo(ctx)
	fake.fail.Store(true)
	clock.Advance(15 * time.Minute)

	got, ok := cache.Photo(ctx)
	if !ok || got != first {
		t.Fatalf("after a failed refresh got %+v, %v; want the last good photo", got, ok)
	}
	// The failed attempt waits a full TTL as well.
	cache.Photo(ctx)
	if n := fake.calls.Load(); n != 2 {
		t.Fatalf("API calls = %d, want 2", n)
	}
}

func TestCacheWithoutAnyPhoto(t *testing.T) {
	cache, fake, _ := newTestCache(t, 15*time.Minute)
	fake.fail.Store(true)
	if _, ok := cache.Photo(context.Background()); ok {
		t.Fatal("got a photo from a failing API")
	}
}

func TestCacheNoRequestStorm(t *testing.T) {
	block := make(chan struct{})
	fetcher := &blockingFetcher{block: block}
	cache := NewCache(fetcher, time.Minute, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	// The first caller claims the refresh and blocks in the fetch; every other
	// caller returns without fetching.
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { cache.Photo(context.Background()) })
	}
	for fetcher.calls.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	close(block)
	wg.Wait()

	if n := fetcher.calls.Load(); n != 1 {
		t.Fatalf("fetches = %d, want 1", n)
	}
}

type blockingFetcher struct {
	block chan struct{}
	calls atomic.Int32
}

func (f *blockingFetcher) Random(context.Context) (Photo, error) {
	f.calls.Add(1)
	<-f.block
	return Photo{ImageURL: "https://images.unsplash.com/photo"}, nil
}
