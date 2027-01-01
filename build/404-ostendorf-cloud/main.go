// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Command 404-ostendorf-cloud serves the 404 page with the address of a
// redirect and a random photo from Unsplash.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/ostendorf-cloud/images/build/404-ostendorf-cloud/internal/unsplash"
)

type config struct {
	ListenAddr    string
	AccessKeyFile string
	APIURL        string
	Query         string
	CacheTTL      time.Duration
	Domains       []string
	ReportEmail   string
}

var mailboxPattern = regexp.MustCompile(`^[A-Za-z0-9._+-]+$`)

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		ListenAddr:    getenv("LISTEN_ADDR"),
		AccessKeyFile: getenv("UNSPLASH_ACCESS_KEY_FILE"),
		APIURL:        getenv("UNSPLASH_API_URL"),
		Query:         getenv("UNSPLASH_QUERY"),
		CacheTTL:      15 * time.Minute,
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":8080"
	}
	if cfg.Query == "" {
		cfg.Query = "landscape"
	}
	if raw := getenv("PHOTO_CACHE_TTL"); raw != "" {
		ttl, err := time.ParseDuration(raw)
		if err != nil {
			return config{}, fmt.Errorf("PHOTO_CACHE_TTL: %w", err)
		}
		if ttl <= 0 {
			return config{}, errors.New("PHOTO_CACHE_TTL must be positive")
		}
		cfg.CacheTTL = ttl
	}
	if cfg.APIURL == "" {
		cfg.APIURL = unsplash.DefaultBaseURL
	}
	if u, err := url.Parse(cfg.APIURL); err != nil || (u.Scheme != "https" && u.Scheme != "http") ||
		u.Host == "" || u.Scheme+"://"+u.Host != cfg.APIURL {
		return config{}, errors.New("UNSPLASH_API_URL must be an origin such as https://api.example.com")
	}
	var err error
	if cfg.Domains, err = parseDomains(getenv("ALLOWED_DOMAINS")); err != nil {
		return config{}, err
	}
	if cfg.ReportEmail, err = parseMailbox(getenv("REPORT_EMAIL")); err != nil {
		return config{}, err
	}
	return cfg, nil
}

func parseDomains(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var domains []string
	for entry := range strings.SplitSeq(raw, ",") {
		domain := strings.ToLower(strings.TrimSpace(entry))
		if !validHostname(domain) {
			return nil, fmt.Errorf("ALLOWED_DOMAINS: entry %d is not a domain such as example.com", len(domains)+1)
		}
		domains = append(domains, domain)
	}
	return domains, nil
}

// parseMailbox accepts only characters that need no escaping in a mailto link,
// so the recipient cannot add header fields. The error leaves out the value.
func parseMailbox(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	address, err := mail.ParseAddress(raw)
	if err == nil && address.Address == raw {
		if local, domain, _ := strings.Cut(raw, "@"); mailboxPattern.MatchString(local) && validHostname(domain) {
			return raw, nil
		}
	}
	return "", errors.New("REPORT_EMAIL must be one plain address such as reports@example.com")
}

// readAccessKey returns the trimmed key, or an empty string when there is no
// usable key file. The key itself is never logged.
func readAccessKey(path string, logger *slog.Logger) string {
	if path == "" {
		logger.Warn("UNSPLASH_ACCESS_KEY_FILE not set, serving without photos")
		return ""
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		logger.Warn("cannot read access key file, serving without photos", "path", path, "error", err.Error())
		return ""
	}
	key := strings.TrimSpace(string(raw))
	if key == "" {
		logger.Warn("access key file is empty, serving without photos", "path", path)
	}
	return key
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("exit", "error", err.Error())
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}

	handler := &Server{Logger: logger, Domains: cfg.Domains, ReportEmail: cfg.ReportEmail}
	if key := readAccessKey(cfg.AccessKeyFile, logger); key != "" {
		client := unsplash.NewClient(key, cfg.Query)
		client.BaseURL = cfg.APIURL
		handler.Photos = unsplash.NewCache(client, cfg.CacheTTL, logger)
	}

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// Leaves room for a photo refresh (5s client timeout) inside a request.
		WriteTimeout:   15 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 64 << 10,
		ErrorLog:       slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", cfg.ListenAddr, "photos", handler.Photos != nil,
			"domains", len(cfg.Domains), "reports", cfg.ReportEmail != "")
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
