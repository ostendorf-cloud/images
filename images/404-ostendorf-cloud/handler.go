// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/ostendorf-cloud/images/images/404-ostendorf-cloud/internal/unsplash"
)

//go:embed templates/index.html static
var content embed.FS

var page = template.Must(template.ParseFS(content, "templates/index.html"))

const contentSecurityPolicy = "default-src 'none'; img-src 'self' https://images.unsplash.com; " +
	"style-src 'self'; frame-ancestors 'none'; base-uri 'none'"

// PhotoSource returns the current background photo, false while there is none.
type PhotoSource interface {
	Photo(ctx context.Context) (unsplash.Photo, bool)
}

// Server answers every path with the 404 page, except /healthz and /static/.
type Server struct {
	// Photos is nil when no access key is configured.
	Photos PhotoSource
	Logger *slog.Logger
}

type pageData struct {
	Photo       *unsplash.Photo
	UnsplashURL string
}

// ServeHTTP dispatches without http.ServeMux, which would answer unclean
// paths like //x with a redirect instead of the 404 page.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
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
	data := pageData{UnsplashURL: unsplash.HomeURL}
	if s.Photos != nil {
		if photo, ok := s.Photos.Photo(r.Context()); ok {
			data.Photo = &photo
		}
	}

	var buf bytes.Buffer
	if err := page.Execute(&buf, data); err != nil {
		s.Logger.Error("render page", "error", err.Error())
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write(buf.Bytes())
}
