// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package unsplash fetches a random photo from the Unsplash API and caches it,
// so the page stays well below the demo rate limit of 50 requests per hour.
package unsplash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the Unsplash API endpoint.
	DefaultBaseURL = "https://api.unsplash.com"

	// utmSource names this application in the referral links, as the
	// Unsplash API guidelines require on every link back to Unsplash.
	utmSource = "404.ostendorf.cloud"

	// imageHost is the only host the Content Security Policy allows images from.
	imageHost = "images.unsplash.com"

	// maxResponseBytes bounds the API response; a photo object is a few KiB.
	maxResponseBytes = 1 << 20
)

// HomeURL links to Unsplash itself with the referral parameters.
var HomeURL = "https://unsplash.com/?utm_source=" + url.QueryEscape(utmSource) + "&utm_medium=referral"

// Photo is everything the page needs to show a photo and credit it.
type Photo struct {
	// ImageURL is the hotlinked image on images.unsplash.com.
	ImageURL string
	// PageURL is the photo's page on Unsplash, with referral parameters.
	PageURL string
	// Alt describes the photo for screen readers; it may be empty.
	Alt string
	// PhotographerName is the name shown in the credit.
	PhotographerName string
	// PhotographerURL is the photographer's Unsplash profile, with referral parameters.
	PhotographerURL string
}

// Client calls the Unsplash API.
type Client struct {
	// BaseURL is the API endpoint without a trailing slash; tests point it at a fake.
	BaseURL string
	// AccessKey is the application's access key.
	AccessKey string
	// Query is the search term for the random photo.
	Query string
	// HTTP sends the requests.
	HTTP *http.Client
}

// NewClient returns a client for the real API with a 5 second timeout.
func NewClient(accessKey, query string) *Client {
	return &Client{
		BaseURL:   DefaultBaseURL,
		AccessKey: accessKey,
		Query:     query,
		HTTP:      &http.Client{Timeout: 5 * time.Second},
	}
}

type apiPhoto struct {
	AltDescription string `json:"alt_description"`
	URLs           struct {
		Regular string `json:"regular"`
	} `json:"urls"`
	Links struct {
		HTML string `json:"html"`
	} `json:"links"`
	User struct {
		Name  string `json:"name"`
		Links struct {
			HTML string `json:"html"`
		} `json:"links"`
	} `json:"user"`
}

// Random fetches one random landscape photo.
func (c *Client) Random(ctx context.Context) (Photo, error) {
	params := url.Values{}
	params.Set("orientation", "landscape")
	params.Set("query", c.Query)
	params.Set("content_filter", "high")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/photos/random?"+params.Encode(), nil)
	if err != nil {
		return Photo{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept-Version", "v1")
	req.Header.Set("Authorization", "Client-ID "+c.AccessKey)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Photo{}, fmt.Errorf("request random photo: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Photo{}, fmt.Errorf("request random photo: unexpected status %d", resp.StatusCode)
	}

	var p apiPhoto
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&p); err != nil {
		return Photo{}, fmt.Errorf("decode random photo: %w", err)
	}
	return p.toPhoto()
}

func (p apiPhoto) toPhoto() (Photo, error) {
	if p.URLs.Regular == "" || p.Links.HTML == "" || p.User.Name == "" || p.User.Links.HTML == "" {
		return Photo{}, errors.New("decode random photo: incomplete photo object")
	}
	image, err := imageURL(p.URLs.Regular)
	if err != nil {
		return Photo{}, err
	}
	page, err := withReferral(p.Links.HTML)
	if err != nil {
		return Photo{}, err
	}
	profile, err := withReferral(p.User.Links.HTML)
	if err != nil {
		return Photo{}, err
	}
	return Photo{
		ImageURL:         image,
		PageURL:          page,
		Alt:              strings.TrimSpace(p.AltDescription),
		PhotographerName: p.User.Name,
		PhotographerURL:  profile,
	}, nil
}

// imageURL keeps the returned URL and its parameters (hotlinking guideline)
// and only asks the image CDN for a larger rendition.
func imageURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse image URL: %w", err)
	}
	if u.Scheme != "https" || u.Host != imageHost {
		return "", fmt.Errorf("image URL not on https://%s", imageHost)
	}
	q := u.Query()
	q.Set("w", "2400")
	q.Set("q", "80")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// withReferral adds the referral parameters Unsplash asks for on every link.
func withReferral(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse link: %w", err)
	}
	if u.Scheme != "https" {
		return "", errors.New("link is not https")
	}
	q := u.Query()
	q.Set("utm_source", utmSource)
	q.Set("utm_medium", "referral")
	u.RawQuery = q.Encode()
	return u.String(), nil
}
