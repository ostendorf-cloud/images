// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ostendorf-cloud/images/images/404-ostendorf-cloud/internal/unsplash"
)

var discard = slog.New(slog.NewJSONHandler(io.Discard, nil))

// fixedPhotos is a PhotoSource that counts how often it is asked.
type fixedPhotos struct {
	photo unsplash.Photo
	ok    bool
	calls atomic.Int32
}

func (f *fixedPhotos) Photo(context.Context) (unsplash.Photo, bool) {
	f.calls.Add(1)
	return f.photo, f.ok
}

var testPhoto = unsplash.Photo{
	ImageURL:         "https://images.unsplash.com/photo-1?ixid=abc&q=80&w=2400",
	PageURL:          "https://unsplash.com/photos/1?utm_medium=referral&utm_source=404.ostendorf.cloud",
	Alt:              "a lake",
	PhotographerName: `Ada <script>alert(1)</script>`,
	PhotographerURL:  "https://unsplash.com/@ada?utm_medium=referral&utm_source=404.ostendorf.cloud",
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func checkSecurityHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	want := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
		"Content-Security-Policy": "default-src 'none'; img-src 'self' https://images.unsplash.com; style-src 'self'; frame-ancestors 'none'; base-uri 'none'",
	}
	for k, v := range want {
		if got := rec.Header().Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
}

func TestEveryPathIsNotFound(t *testing.T) {
	srv := &Server{Photos: &fixedPhotos{photo: testPhoto, ok: true}, Logger: discard}
	for _, target := range []string{
		"http://unknown.example/",
		"http://404.ostendorf.cloud/some/page?x=1",
		"http://example.com//double",
		"http://example.com/a/../b",
		"http://example.com/favicon.ico",
		"http://example.com/healthz/extra",
		"http://example.com/static/",
		"http://example.com/static/missing.css",
		"http://example.com/static/../main.go",
		"http://example.com/templates/index.html",
	} {
		t.Run(target, func(t *testing.T) {
			rec := get(t, srv, target)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
				t.Errorf("Content-Type = %q", ct)
			}
			if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
			checkSecurityHeaders(t, rec)
			body := rec.Body.String()
			for _, want := range []string{
				"404 - Page Not Found",
				`href="https://www.simon-ostendorf.de/privacy"`,
				"Privacy Policy / Datenschutzerklärung",
				`href="https://www.simon-ostendorf.de/imprint"`,
				"Imprint / Impressum",
				`<link rel="stylesheet" href="/static/style.css">`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("body lacks %q", want)
				}
			}
		})
	}
}

func TestPageShowsPhotoAndCredit(t *testing.T) {
	srv := &Server{Photos: &fixedPhotos{photo: testPhoto, ok: true}, Logger: discard}
	body := get(t, srv, "/anything").Body.String()
	for _, want := range []string{
		`<img src="https://images.unsplash.com/photo-1?ixid=abc&amp;q=80&amp;w=2400" alt="a lake">`,
		`href="https://unsplash.com/photos/1?utm_medium=referral&amp;utm_source=404.ostendorf.cloud"`,
		`href="https://unsplash.com/@ada?utm_medium=referral&amp;utm_source=404.ostendorf.cloud"`,
		`href="https://unsplash.com/?utm_source=404.ostendorf.cloud&amp;utm_medium=referral"`,
		"Ada &lt;script&gt;alert(1)&lt;/script&gt;",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body lacks %q", want)
		}
	}
	if strings.Contains(body, "<script>") {
		t.Error("photographer name not escaped")
	}
	if strings.Contains(body, "gradient") {
		t.Error("gradient shown although there is a photo")
	}
}

func TestFallbackWithoutKey(t *testing.T) {
	srv := &Server{Logger: discard}
	rec := get(t, srv, "/")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `class="background gradient"`) {
		t.Error("no gradient background without a key")
	}
	if strings.Contains(body, "Photo by") || strings.Contains(body, "<img") {
		t.Error("photo credit or image shown without a photo")
	}
}

func TestFallbackWithoutPhotoYet(t *testing.T) {
	srv := &Server{Photos: &fixedPhotos{}, Logger: discard}
	body := get(t, srv, "/").Body.String()
	if !strings.Contains(body, "gradient") || strings.Contains(body, "Photo by") {
		t.Error("expected the gradient and no credit while there is no photo")
	}
}

func TestHealthz(t *testing.T) {
	photos := &fixedPhotos{photo: testPhoto, ok: true}
	srv := &Server{Photos: photos, Logger: discard}
	rec := get(t, srv, "/healthz")
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("got %d %q, want 200 ok", rec.Code, rec.Body.String())
	}
	checkSecurityHeaders(t, rec)
	if n := photos.calls.Load(); n != 0 {
		t.Errorf("healthz asked for a photo %d times", n)
	}
}

func TestStaticStylesheet(t *testing.T) {
	srv := &Server{Logger: discard}
	rec := get(t, srv, "/static/style.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/css") {
		t.Errorf("Content-Type = %q", ct)
	}
	if !strings.Contains(rec.Body.String(), ".gradient") {
		t.Error("stylesheet content missing")
	}
	checkSecurityHeaders(t, rec)
}

// handlerTransport serves requests with an http.Handler in process, so the
// tests need neither network nor a listening port.
type handlerTransport struct{ h http.Handler }

func (t handlerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	t.h.ServeHTTP(rec, r)
	return rec.Result(), nil
}

// TestPageWithFakeUnsplash wires the real client and cache to a fake API.
func TestPageWithFakeUnsplash(t *testing.T) {
	var calls atomic.Int32
	var fail atomic.Bool
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if fail.Load() {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		fmt.Fprintf(w, `{"urls":{"regular":"https://images.unsplash.com/photo-%[1]d?w=1080"},
			"links":{"html":"https://unsplash.com/photos/%[1]d"},
			"user":{"name":"Photographer %[1]d","links":{"html":"https://unsplash.com/@p%[1]d"}}}`, n)
	})

	client := unsplash.NewClient("test-key", "landscape")
	client.BaseURL = "https://unsplash.test"
	client.HTTP = &http.Client{Transport: handlerTransport{api}, Timeout: 5 * time.Second}
	now := time.Date(2026, 9, 29, 12, 0, 0, 0, time.UTC)
	cache := unsplash.NewCache(client, 15*time.Minute, discard)
	cache.Now = func() time.Time { return now }
	srv := &Server{Photos: cache, Logger: discard}

	if body := get(t, srv, "/").Body.String(); !strings.Contains(body, "Photographer 1") {
		t.Fatal("first photo not shown")
	}
	get(t, srv, "/other")
	if n := calls.Load(); n != 1 {
		t.Fatalf("API calls = %d, want 1 within the TTL", n)
	}

	fail.Store(true)
	now = now.Add(15 * time.Minute)
	if body := get(t, srv, "/").Body.String(); !strings.Contains(body, "Photographer 1") {
		t.Fatal("last good photo not kept after an API error")
	}
	if n := calls.Load(); n != 2 {
		t.Fatalf("API calls = %d, want 2", n)
	}
}

func TestLoadConfig(t *testing.T) {
	cfg, err := loadConfig(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != ":8080" || cfg.Query != "landscape" || cfg.CacheTTL != 15*time.Minute || cfg.AccessKeyFile != "" {
		t.Errorf("defaults = %+v", cfg)
	}

	env := map[string]string{"LISTEN_ADDR": "127.0.0.1:9000", "UNSPLASH_QUERY": "mountains", "PHOTO_CACHE_TTL": "30m"}
	cfg, err = loadConfig(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:9000" || cfg.Query != "mountains" || cfg.CacheTTL != 30*time.Minute {
		t.Errorf("config = %+v", cfg)
	}

	for _, bad := range []string{"soon", "0s", "-1m"} {
		if _, err := loadConfig(func(k string) string {
			if k == "PHOTO_CACHE_TTL" {
				return bad
			}
			return ""
		}); err == nil {
			t.Errorf("PHOTO_CACHE_TTL=%q accepted", bad)
		}
	}
}

func TestReadAccessKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "access_key")
	if err := os.WriteFile(path, []byte("  test-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := readAccessKey(path, discard); got != "test-key" {
		t.Errorf("key = %q, want trimmed test-key", got)
	}
	if got := readAccessKey(filepath.Join(dir, "missing"), discard); got != "" {
		t.Errorf("missing file gave %q", got)
	}
	if got := readAccessKey("", discard); got != "" {
		t.Errorf("unset path gave %q", got)
	}
}
