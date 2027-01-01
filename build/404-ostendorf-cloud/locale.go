// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"maps"
	"net/url"
	"strconv"
	"strings"
)

const (
	german  = "de-DE"
	english = "en-US"
)

var texts = map[string]map[string]string{
	german: {
		"heading":  "Hier gibt es nichts zu sehen",
		"text":     "Unter dieser Adresse ist keine Seite eingerichtet. Vielleicht ein Tippfehler, vielleicht ist sie umgezogen.",
		"report":   "Fehlende Weiterleitung melden",
		"address":  "Aufgerufene Adresse",
		"links":    "Weitere Seiten",
		"person":   "Über mich",
		"dev":      "DevOps, Cloud und Projekte",
		"tech":     "Veranstaltungstechnik",
		"profiles": "Alle Profile und Kontakte",
		"status":   "Läuft gerade alles?",
		"imprint":  "Impressum",
		"privacy":  "Datenschutz",
		"photo":    "Foto:",
		"unsplash": "auf Unsplash",
		"language": "Sprache: Deutsch",
		"theme":    "Farbschema",
		"light":    "Hell",
		"dark":     "Dunkel",
		"system":   "System",
	},
	english: {
		"heading":  "Nothing to see here",
		"text":     "There is no page at this address. It may be a typo, or the page has moved.",
		"report":   "Report a missing redirect",
		"address":  "Requested address",
		"links":    "Other pages",
		"person":   "About me",
		"dev":      "DevOps, cloud and projects",
		"tech":     "Event technology",
		"profiles": "All profiles and contacts",
		"status":   "Is everything running?",
		"imprint":  "Imprint",
		"privacy":  "Privacy",
		"photo":    "Photo:",
		"unsplash": "on Unsplash",
		"language": "Language: English",
		"theme":    "Theme",
		"light":    "Light",
		"dark":     "Dark",
		"system":   "System",
	},
}

type mailText struct{ subject, withAddress, withoutAddress string }

var mailTexts = map[string]mailText{
	german: {
		subject:        "Fehlende Weiterleitung",
		withAddress:    "Hallo,\r\n\r\nfür diese Adresse fehlt eine Weiterleitung:\r\n\r\n",
		withoutAddress: "Hallo,\r\n\r\nmir ist eine fehlende Weiterleitung aufgefallen. Ich wollte diese Adresse öffnen:\r\n\r\n",
	},
	english: {
		subject:        "Missing redirect",
		withAddress:    "Hello,\r\n\r\nthis address has no redirect:\r\n\r\n",
		withoutAddress: "Hello,\r\n\r\nI noticed a missing redirect. I tried to open this address:\r\n\r\n",
	},
}

// pageTexts returns the texts of every language with the matching report link,
// so the script can change all of them together.
func pageTexts(recipient, address string) map[string]map[string]string {
	all := make(map[string]map[string]string, len(texts))
	for locale, text := range texts {
		all[locale] = maps.Clone(text)
		all[locale]["mail"] = reportLink(recipient, address, mailTexts[locale])
	}
	return all
}

func reportLink(recipient, address string, text mailText) string {
	if recipient == "" {
		return ""
	}
	body := text.withoutAddress
	if address != "" {
		body = text.withAddress + address + "\r\n"
	}
	return "mailto:" + recipient + "?subject=" + mailEscape(text.subject) + "&body=" + mailEscape(body)
}

// mailEscape writes spaces as %20, because a plus sign in a mailto link stays a
// plus sign.
func mailEscape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

// negotiateLocale picks German or English by the weights of Accept-Language.
// The language that is listed first wins a tie.
func negotiateLocale(header string) string {
	weights := map[string]float64{}
	first := ""
	for entry := range strings.SplitSeq(header, ",") {
		tag, params, _ := strings.Cut(entry, ";")
		primary, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		if primary != "de" && primary != "en" && primary != "*" {
			continue
		}
		weight, ok := qualityValue(params)
		if !ok {
			continue
		}
		if first == "" && primary != "*" {
			first = primary
		}
		if old, seen := weights[primary]; !seen || weight > old {
			weights[primary] = weight
		}
	}
	weightOf := func(language string) float64 {
		if weight, ok := weights[language]; ok {
			return weight
		}
		return weights["*"]
	}
	de, en := weightOf("de"), weightOf("en")
	if de > en || de == en && de > 0 && first == "de" {
		return german
	}
	return english
}

func qualityValue(params string) (float64, bool) {
	params = strings.TrimSpace(params)
	if params == "" {
		return 1, true
	}
	name, value, _ := strings.Cut(params, "=")
	if !strings.EqualFold(strings.TrimSpace(name), "q") {
		return 0, false
	}
	weight, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return weight, err == nil && weight >= 0 && weight <= 1
}
