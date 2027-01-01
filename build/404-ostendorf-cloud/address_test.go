// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
)

func TestRedirectedAddress(t *testing.T) {
	domains := []string{"example.com", "example.org"}
	label := strings.Repeat("a", 63)
	for name, tc := range map[string]struct{ query, want string }{
		"exact domain":           {"host=example.com&path=/", "example.com/"},
		"subdomain":              {"host=shop.example.com&path=/light", "shop.example.com/light"},
		"nested subdomain":       {"host=a.b.example.org&path=/x", "a.b.example.org/x"},
		"upper case":             {"host=Shop.EXAMPLE.com&path=/X", "Shop.EXAMPLE.com/X"},
		"repeated slashes":       {"host=example.com&path=//a///b/", "example.com//a///b/"},
		"ampersand and plus":     {"host=example.com&path=/a&b+c&path=/d&host=x", "example.com/a&b+c&path=/d&host=x"},
		"encoded delimiters":     {"host=example.com&path=/a%2Fb%26c%3Fd%23e%2B%25", "example.com/a%2Fb%26c%3Fd%23e%2B%25"},
		"broken escape":          {"host=example.com&path=/100%&x%zz", "example.com/100%&x%zz"},
		"unicode":                {"host=example.com&path=/büro", "example.com/büro"},
		"literal query":          {"host=example.com&path=/a?token=secret&b=1", "example.com/a"},
		"literal fragment":       {"host=example.com&path=/a#secret", "example.com/a"},
		"markup":                 {"host=example.com&path=/<script>alert(1)</script>", "example.com/<script>alert(1)</script>"},
		"encoded line break":     {"host=example.com&path=/a%0D%0ABcc:x@example.net", "example.com/a%0D%0ABcc:x@example.net"},
		"longest label":          {"host=" + label + ".example.com&path=/", label + ".example.com/"},
		"too long label":         {"host=a" + label + ".example.com&path=/", ""},
		"too long host":          {"host=" + strings.Repeat("a.", 125) + "example.com&path=/", ""},
		"deceptive suffix":       {"host=evilexample.com&path=/", ""},
		"allowed name in front":  {"host=example.com.evil.net&path=/", ""},
		"other domain":           {"host=example.net&path=/", ""},
		"empty label":            {"host=.example.com&path=/", ""},
		"trailing dot":           {"host=example.com.&path=/", ""},
		"leading hyphen":         {"host=-a.example.com&path=/", ""},
		"port":                   {"host=example.com:443&path=/", ""},
		"credentials":            {"host=user@example.com&path=/", ""},
		"slash in host":          {"host=evil.net/.example.com&path=/", ""},
		"encoded host":           {"host=shop%2Eexample.com&path=/", ""},
		"line break in host":     {"host=example.com\n&path=/", ""},
		"control in path":        {"host=example.com&path=/a\x00b", ""},
		"line break in path":     {"host=example.com&path=/a\r\nb", ""},
		"bidirectional override": {"host=example.com&path=/a\u202eb", ""},
		"invalid UTF-8":          {"host=example.com&path=/a\xffb", ""},
		"path without slash":     {"host=example.com&path=a", ""},
		"query without path":     {"host=example.com&path=?a", ""},
		"empty path":             {"host=example.com&path=", ""},
		"missing path":           {"host=example.com", ""},
		"missing host":           {"path=/a", ""},
		"empty host":             {"host=&path=/a", ""},
		"wrong order":            {"path=/a&host=example.com", ""},
		"field in front":         {"x=1&host=example.com&path=/a", ""},
		"field between":          {"host=example.com&x=1&path=/a", ""},
		"upper case field":       {"Host=example.com&path=/a", ""},
		"empty":                  {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := redirectedAddress(tc.query, domains); got != tc.want {
				t.Errorf("redirectedAddress(%q) = %q, want %q", tc.query, got, tc.want)
			}
			if got := redirectedAddress(tc.query, nil); got != "" {
				t.Errorf("without domains got %q", got)
			}
		})
	}
}

func TestTruncatePath(t *testing.T) {
	fill := func(n int) string { return "/" + strings.Repeat("a", n-1) }
	for name, tc := range map[string]struct{ path, want string }{
		"limit":                         {fill(256), fill(256)},
		"over the limit":                {fill(257), fill(256) + "…"},
		"unicode character":             {fill(255) + "üü", fill(255) + "ü…"},
		"escape fits":                   {fill(253) + "%2Fa", fill(253) + "%2F…"},
		"escape would be split":         {fill(254) + "%2Fa", fill(254) + "…"},
		"encoded character fits":        {fill(250) + "%C3%BCa", fill(250) + "%C3%BC…"},
		"encoded character is split":    {fill(252) + "%C3%BCa", fill(252) + "…"},
		"four bytes are split":          {fill(247) + "%F0%9F%98%80", fill(247) + "…"},
		"broken sequence counts apart":  {fill(252) + "%C3%41a", fill(252) + "%C3…"},
		"unfinished sequence":           {fill(252) + "%C3aaaa", fill(252) + "%C3a…"},
		"percent sign without escape":   {fill(255) + "%zz", fill(255) + "%…"},
		"query does not use the budget": {fill(256) + "?" + fill(50), fill(256)},
	} {
		t.Run(name, func(t *testing.T) {
			got := redirectedAddress("host=example.com&path="+tc.path, []string{"example.com"})
			if got != "example.com"+tc.want {
				t.Errorf("got %q, want %q", got, "example.com"+tc.want)
			}
		})
	}
}
