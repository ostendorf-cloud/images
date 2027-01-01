// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"maps"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestNegotiateLocale(t *testing.T) {
	for header, want := range map[string]string{
		"":                              english,
		"de":                            german,
		"DE-at":                         german,
		"en-GB":                         english,
		"fr, it;q=0.5":                  english,
		"de, en":                        german,
		"en, de":                        english,
		"de;q=0.5, en;q=0.8":            english,
		"en;q=0.5, fr, de;q=0.8":        german,
		"fr;q=0.9, de;q=0.1":            german,
		"de;q=0":                        english,
		"de;q=0, en;q=0":                english,
		"en;q=0, *":                     german,
		"*":                             english,
		"de;q=0.5, *":                   english,
		"de;q=0.5, *;q=0.1":             german,
		"en;q=0.3, de-CH;q=0.2, de;q=1": german,
		"de;q=2, en;q=0.1":              english,
		"de;q=NaN":                      english,
		"de;q=high":                     english,
		"de;level=1":                    english,
		"den, english":                  english,
		",;,de ; Q = 0.4,":              german,
	} {
		if got := negotiateLocale(header); got != want {
			t.Errorf("negotiateLocale(%q) = %s, want %s", header, got, want)
		}
	}
}

func TestLanguagesHaveTheSameTexts(t *testing.T) {
	keys := func(locale string) []string { return slices.Sorted(maps.Keys(texts[locale])) }
	if !slices.Equal(keys(german), keys(english)) {
		t.Errorf("German keys %v, English keys %v", keys(german), keys(english))
	}
	for locale, text := range texts {
		for key, value := range text {
			if value == "" {
				t.Errorf("%s has no text for %s", locale, key)
			}
		}
	}
}

// parseReport reads a mailto link the way a mail program does: only the percent
// escapes are decoded.
func parseReport(t *testing.T, link string) (recipient, subject, body string) {
	t.Helper()
	target, query, _ := strings.Cut(strings.TrimPrefix(link, "mailto:"), "?")
	fields := strings.Split(query, "&")
	if len(fields) != 2 {
		t.Fatalf("%d header fields in %q, want subject and body", len(fields), link)
	}
	values := make([]string, 2)
	for i, name := range []string{"subject=", "body="} {
		value, ok := strings.CutPrefix(fields[i], name)
		if !ok {
			t.Fatalf("field %d of %q is not %s", i, link, name)
		}
		decoded, err := url.PathUnescape(value)
		if err != nil {
			t.Fatal(err)
		}
		values[i] = decoded
	}
	return target, values[0], values[1]
}

func TestReportLink(t *testing.T) {
	const recipient = "reports+404@example.com"
	for _, locale := range []string{german, english} {
		if link := reportLink("", "example.com/", mailTexts[locale]); link != "" {
			t.Errorf("link without a recipient: %q", link)
		}
		for _, address := range []string{
			"example.com/a+b&bcc=x@example.net&body=%0D%0ABcc:%20y",
			"example.com/büro%2F\"<b>'",
			"example.com/" + strings.Repeat("a", 255) + "…",
			"",
		} {
			to, subject, body := parseReport(t, reportLink(recipient, address, mailTexts[locale]))
			if to != recipient || subject != mailTexts[locale].subject {
				t.Errorf("%s: recipient %q, subject %q", locale, to, subject)
			}
			want := mailTexts[locale].withoutAddress
			if address != "" {
				want = mailTexts[locale].withAddress + address + "\r\n"
			}
			if body != want {
				t.Errorf("%s: body %q, want %q", locale, body, want)
			}
		}
	}
}
