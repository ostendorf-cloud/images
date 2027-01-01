// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package unsplash

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Fetcher returns a fresh photo; *Client implements it.
type Fetcher interface {
	Random(ctx context.Context) (Photo, error)
}

// Cache keeps the current photo and refreshes it at most once per TTL.
//
// The request that finds the photo due fetches a new one; every request that
// arrives meanwhile gets the current photo at once, so a burst of requests
// causes one API call at most. A failed refresh keeps the last good photo and
// waits a full TTL too, to protect the rate limit.
type Cache struct {
	fetcher Fetcher
	ttl     time.Duration
	logger  *slog.Logger

	// Now is the clock; tests replace it.
	Now func() time.Time

	mu    sync.Mutex
	photo *Photo
	next  time.Time
}

// NewCache returns a cache that asks fetcher for a new photo once per ttl.
func NewCache(fetcher Fetcher, ttl time.Duration, logger *slog.Logger) *Cache {
	return &Cache{
		fetcher: fetcher,
		ttl:     ttl,
		logger:  logger,
		Now:     time.Now,
	}
}

// Photo returns the current photo, refreshing it first when it is due.
// It returns false while no photo has ever been fetched.
func (c *Cache) Photo(ctx context.Context) (Photo, bool) {
	c.mu.Lock()
	now := c.Now()
	if now.Before(c.next) {
		defer c.mu.Unlock()
		return c.current()
	}
	// Claim this refresh; concurrent callers see the next slot and do not fetch.
	c.next = now.Add(c.ttl)
	c.mu.Unlock()

	// A client that disconnects must not abort the refresh for everyone else.
	photo, err := c.fetcher.Random(context.WithoutCancel(ctx))

	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.logger.Error("refresh photo", "error", err.Error())
	} else {
		c.photo = &photo
	}
	return c.current()
}

// current must be called with mu held.
func (c *Cache) current() (Photo, bool) {
	if c.photo == nil {
		return Photo{}, false
	}
	return *c.photo, true
}
