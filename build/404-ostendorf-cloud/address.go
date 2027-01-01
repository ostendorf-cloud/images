// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/hex"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxPathRunes = 256

var hostnamePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)

func validHostname(host string) bool {
	return len(host) <= 253 && hostnamePattern.MatchString(strings.ToLower(host))
}

// redirectedAddress returns the address from the raw query of a redirect, or an
// empty string. The redirect appends the raw path without encoding it, so the
// path runs to the end of the query and url.ParseQuery would corrupt it.
//
// Anyone can write such a query. An accepted address is allowed to be shown,
// it does not prove that a redirect happened.
func redirectedAddress(rawQuery string, domains []string) string {
	pair, ok := strings.CutPrefix(rawQuery, "host=")
	if !ok {
		return ""
	}
	host, path, ok := strings.Cut(pair, "&path=")
	if !ok || !validHostname(host) || !allowedHost(host, domains) {
		return ""
	}
	if end := strings.IndexAny(path, "?#"); end >= 0 {
		path = path[:end]
	}
	if !strings.HasPrefix(path, "/") || !printable(path) {
		return ""
	}
	return host + truncatePath(path)
}

func allowedHost(host string, domains []string) bool {
	host = strings.ToLower(host)
	for _, domain := range domains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

// printable also rejects invisible and bidirectional formatting characters,
// which could make the shown address read as another one.
func printable(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsGraphic(r) })
}

func truncatePath(path string) string {
	if utf8.RuneCountInString(path) <= maxPathRunes {
		return path
	}
	end, runes := 0, 0
	for {
		size := characterSize(path[end:])
		runes += utf8.RuneCountInString(path[end : end+size])
		if runes > maxPathRunes {
			return path[:end] + "…"
		}
		end += size
	}
}

// characterSize returns the length in bytes of the first character of s. All
// percent escapes that encode one UTF-8 character count as one.
func characterSize(s string) int {
	lead, ok := unescape(s)
	if !ok {
		_, size := utf8.DecodeRuneInString(s)
		return size
	}
	encoded := []byte{lead}
	for len(encoded) < utf8.UTFMax && !utf8.FullRune(encoded) {
		next, ok := unescape(s[3*len(encoded):])
		if !ok {
			return 3
		}
		encoded = append(encoded, next)
	}
	_, size := utf8.DecodeRune(encoded)
	return 3 * size
}

func unescape(s string) (byte, bool) {
	if len(s) < 3 || s[0] != '%' {
		return 0, false
	}
	decoded, err := hex.DecodeString(s[1:3])
	if err != nil {
		return 0, false
	}
	return decoded[0], true
}
