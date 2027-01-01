// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ostendorf-cloud/images/build/404-ostendorf-cloud/internal/unsplash"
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
	PhotographerName: `Ada <script>alert(1)</script>`,
	PhotographerURL:  "https://unsplash.com/@ada?utm_medium=referral&utm_source=404.ostendorf.cloud",
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

var nonce = regexp.MustCompile(` 'nonce-([A-Z2-7]{26,})'`)

func checkSecurityHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	want := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
		"Content-Security-Policy": "default-src 'none'; img-src 'self' https://images.unsplash.com; style-src 'self'; script-src 'self'; form-action 'none'; frame-ancestors 'none'; base-uri 'none'",
	}
	for k, v := range want {
		if got := nonce.ReplaceAllString(rec.Header().Get(k), ""); got != v {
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
				"Nothing to see here",
				`href="https://simon-ostendorf.de/privacy"`,
				`href="https://simon-ostendorf.de/imprint"`,
				`<link rel="stylesheet" href="/static/style.css?v=`,
				`<script src="/static/preferences.js?v=`,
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
	rec := get(t, srv, "/anything")
	body := rec.Body.String()
	allowed := nonce.FindStringSubmatch(rec.Header().Get("Content-Security-Policy"))
	if allowed == nil || allowed[1] == nonce.FindStringSubmatch(get(t, srv, "/").Header().Get("Content-Security-Policy"))[1] {
		t.Fatalf("nonce = %q, want a new one for each page", allowed)
	}
	for _, want := range []string{
		`<style nonce="` + allowed[1] + `">`,
		`url("https://images.unsplash.com/photo-1?ixid=abc&q=80&w=2400")`,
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
}

func TestPageWithoutPhoto(t *testing.T) {
	for name, photos := range map[string]PhotoSource{"no key": nil, "no photo yet": &fixedPhotos{}} {
		t.Run(name, func(t *testing.T) {
			rec := get(t, &Server{Photos: photos, Logger: discard}, "/")
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404", rec.Code)
			}
			if body := rec.Body.String(); strings.Contains(body, ">Photo:<") || strings.Contains(body, `class="photo"`) {
				t.Error("photo or credit shown without a photo")
			}
		})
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

func TestStaticFiles(t *testing.T) {
	srv := &Server{Logger: discard}
	for name, contentType := range map[string]string{
		"style.css":                        "text/css",
		"preferences.js":                   "text/javascript",
		"logos/ostendorf.dev.svg":          "image/svg+xml",
		"logos/ostendorf.tech.svg":         "image/svg+xml",
		"logos/me.ostendorf.link.svg":      "image/svg+xml",
		"logos/status.ostendorf.cloud.svg": "image/svg+xml",
	} {
		target, err := assetURL(name)
		if err != nil {
			t.Fatal(err)
		}
		rec := get(t, srv, target)
		if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			t.Errorf("%s: status %d with %d bytes", target, rec.Code, rec.Body.Len())
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, contentType) {
			t.Errorf("%s: Content-Type = %q", target, got)
		}
		checkSecurityHeaders(t, rec)
	}
}

func TestPageShowsAndMailsTheSameAddress(t *testing.T) {
	const marker = "synthetic-query-marker"
	var logs strings.Builder
	srv := &Server{
		Domains:     []string{"example.com"},
		ReportEmail: "reports@example.com",
		Logger:      slog.New(slog.NewJSONHandler(&logs, nil)),
	}
	address := regexp.MustCompile(`<div class="address"[^>]*>([^<]*)</div>`)
	report := regexp.MustCompile(`<a class="report" href="([^"]*)"`)
	for language, locale := range map[string]string{"de": german, "en": english} {
		for path, want := range map[string]string{
			"/a+b&c%2Fd%26?token=" + marker:        "shop.example.com/a+b&c%2Fd%26",
			"/<script>alert(1)</script>":           "shop.example.com/<script>alert(1)</script>",
			`/"onclick="x&bcc=x@example.net%0D%0A`: `shop.example.com/"onclick="x&bcc=x@example.net%0D%0A`,
			"missing-slash?" + marker:              "",
		} {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.URL.RawQuery = "host=shop.example.com&path=" + path
			req.Header.Set("Accept-Language", language)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			body := rec.Body.String()
			if rec.Code != http.StatusNotFound || !strings.Contains(body, `<html lang="`+locale+`">`) {
				t.Fatalf("status %d, want 404 in %s", rec.Code, locale)
			}
			if strings.Contains(body, marker) || strings.Contains(body, "<script>alert") {
				t.Errorf("%s: query or markup in the page", path)
			}

			shown := ""
			if match := address.FindStringSubmatch(body); match != nil {
				shown = html.UnescapeString(match[1])
			}
			if shown != want {
				t.Errorf("shown address = %q, want %q", shown, want)
			}
			match := report.FindStringSubmatch(body)
			if match == nil {
				t.Fatal("no report link")
			}
			recipient, _, mail := parseReport(t, html.UnescapeString(match[1]))
			if recipient != "reports@example.com" {
				t.Errorf("recipient = %q", recipient)
			}
			if want != "" && !strings.Contains(mail, "\r\n"+want+"\r\n") || want == "" && strings.Contains(mail, "example.com") {
				t.Errorf("mail for %q = %q", want, mail)
			}
		}
	}
	if logs.Len() > 0 {
		t.Errorf("requests were logged: %s", logs.String())
	}
}

func TestPageWithoutSettingsHidesAddressAndReport(t *testing.T) {
	body := get(t, &Server{Logger: discard}, "/?host=shop.example.com&path=/a").Body.String()
	for _, unwanted := range []string{"shop.example.com", "mailto:", `class="address"`, `class="report"`} {
		if strings.Contains(body, unwanted) {
			t.Errorf("page contains %q", unwanted)
		}
	}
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
	if cfg.Domains != nil || cfg.ReportEmail != "" || cfg.APIURL != unsplash.DefaultBaseURL {
		t.Errorf("defaults = %+v", cfg)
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

	env = map[string]string{"ALLOWED_DOMAINS": " Example.com,example.org ", "REPORT_EMAIL": " reports+404@example.com "}
	cfg, err = loadConfig(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cfg.Domains, []string{"example.com", "example.org"}) || cfg.ReportEmail != "reports+404@example.com" {
		t.Errorf("config = %+v", cfg)
	}
}

func TestLoadConfigRejects(t *testing.T) {
	for name, values := range map[string][]string{
		"PHOTO_CACHE_TTL": {"soon", "0s", "-1m"},
		"ALLOWED_DOMAINS": {
			"example", "example.com,", "example.com,,example.org", "*.example.com", ".example.com",
			"https://example.com", "example.com:443", "example.com example.org", "ex_ample.com",
		},
		"REPORT_EMAIL": {
			"reports", "reports@example", "Reports <reports@example.com>", "a@example.com,b@example.com",
			"a@example.com?bcc=b@example.com", "a&b@example.com", "a%0d@example.com", "a@example.com\r\nBcc: b@example.com",
		},
		"UNSPLASH_API_URL": {"api.example.com", "ftp://example.com", "https://", "https://u:p@example.com", "https://example.com/v1", "https://example.com?a"},
	} {
		for _, value := range values {
			t.Run(name+" "+value, func(t *testing.T) {
				_, err := loadConfig(func(k string) string {
					if k == name {
						return value
					}
					return ""
				})
				if err == nil || !strings.Contains(err.Error(), name) {
					t.Errorf("error = %v, want one that names %s", err, name)
				}
			})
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
