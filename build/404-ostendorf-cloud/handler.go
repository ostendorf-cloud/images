// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/ostendorf-cloud/images/build/404-ostendorf-cloud/internal/unsplash"
)

//go:embed templates/index.html static
var content embed.FS

var page = template.Must(template.New("index.html").
	Option("missingkey=error").
	Funcs(template.FuncMap{"asset": assetURL}).
	ParseFS(content, "templates/index.html"))

const contentSecurityPolicy = "default-src 'none'; img-src 'self' https://images.unsplash.com; " +
	"style-src 'self'; script-src 'self'; form-action 'none'; frame-ancestors 'none'; base-uri 'none'"

// PhotoSource returns the current background photo, false while there is none.
type PhotoSource interface {
	Photo(ctx context.Context) (unsplash.Photo, bool)
}

// Server answers every path with the 404 page, except /healthz and /static/.
type Server struct {
	// Photos is nil when no access key is configured.
	Photos PhotoSource
	// Domains lists the lower case domains whose addresses the page may show.
	Domains []string
	// ReportEmail receives the reports. The page has no report link without it.
	ReportEmail string
	Logger      *slog.Logger
}

type pageData struct {
	Locale      string
	Text        map[string]string
	Texts       map[string]map[string]string
	Address     string
	Photo       *unsplash.Photo
	UnsplashURL string
	// Nonce allows the style that holds the address of the photo.
	Nonce string
}

// assetURL names the content in the query, so a browser never combines a new
// page with an old cached file.
func assetURL(name string) (string, error) {
	data, err := content.ReadFile("static/" + name)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return "/static/" + name + "?v=" + hex.EncodeToString(sum[:6]), nil
}

// ServeHTTP dispatches without http.ServeMux, which would answer unclean
// paths like //x with a redirect instead of the 404 page.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", contentSecurityPolicy)

	switch {
	case r.URL.Path == "/healthz":
		h.Set("Content-Type", "text/plain; charset=utf-8")
		h.Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	case strings.HasPrefix(r.URL.Path, "/static/"):
		s.serveStatic(w, r)
	default:
		s.serveNotFound(w, r)
	}
}

func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if !fs.ValidPath(name) {
		s.serveNotFound(w, r)
		return
	}
	info, err := fs.Stat(content, name)
	if err != nil || !info.Mode().IsRegular() {
		s.serveNotFound(w, r)
		return
	}
	data, err := fs.ReadFile(content, name)
	if err != nil {
		s.serveNotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}

func (s *Server) serveNotFound(w http.ResponseWriter, r *http.Request) {
	locale := negotiateLocale(strings.Join(r.Header.Values("Accept-Language"), ","))
	address := redirectedAddress(r.URL.RawQuery, s.Domains)
	all := pageTexts(s.ReportEmail, address)
	data := pageData{
		Locale:      locale,
		Text:        all[locale],
		Texts:       all,
		Address:     address,
		UnsplashURL: unsplash.HomeURL,
		Nonce:       rand.Text(),
	}
	if s.Photos != nil {
		if photo, ok := s.Photos.Photo(r.Context()); ok {
			data.Photo = &photo
		}
	}

	var buf bytes.Buffer
	if err := page.Execute(&buf, data); err != nil {
		// The error can quote the address, which must stay out of the log.
		s.Logger.Error("cannot render the page")
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", strings.Replace(contentSecurityPolicy,
		"style-src 'self'", "style-src 'self' 'nonce-"+data.Nonce+"'", 1))
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write(buf.Bytes())
}
