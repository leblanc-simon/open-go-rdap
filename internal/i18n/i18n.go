// Package i18n provides internationalization support using Accept-Language
// header negotiation. It ships built-in translations for English (default),
// French, German, Italian, Spanish, Chinese and Russian.
package i18n

import (
	"strings"
)

// Lang represents a supported language tag.
type Lang string

const (
	En Lang = "en"
	Fr Lang = "fr"
	De Lang = "de"
	It Lang = "it"
	Es Lang = "es"
	Zh Lang = "zh"
	Ru Lang = "ru"
)

// Translations maps a message key to its localized string.
type Translations map[string]string

// catalog holds every supported language and its translations.
var catalog = map[Lang]Translations{
	En: en,
	Fr: fr,
	De: de,
	It: it,
	Es: es,
	Zh: zh,
	Ru: ru,
}

// supportedLangs is the ordered list used during negotiation.
var supportedLangs = []Lang{En, Fr, De, It, Es, Zh, Ru}

// Detect parses an Accept-Language header value and returns the best
// matching supported Lang. Falls back to En when nothing matches.
func Detect(acceptLang string) Lang {
	if acceptLang == "" {
		return En
	}
	for _, part := range strings.Split(acceptLang, ",") {
		tag, _, _ := strings.Cut(strings.TrimSpace(part), ";")
		tag = strings.TrimSpace(strings.ToLower(tag))
		if tag == "" {
			continue
		}
		// Exact match first (e.g. "fr", "en")
		for _, l := range supportedLangs {
			if tag == string(l) {
				return l
			}
		}
		// Prefix match (e.g. "fr-FR" → "fr", "en-US" → "en")
		prefix, _, _ := strings.Cut(tag, "-")
		for _, l := range supportedLangs {
			if prefix == string(l) {
				return l
			}
		}
	}
	return En
}

// T returns the translation for key in the given language.
// If the key is missing, it falls back to English; if still missing,
// it returns the key itself.
func T(lang Lang, key string) string {
	if tr, ok := catalog[lang]; ok {
		if v, ok := tr[key]; ok {
			return v
		}
	}
	// Fallback to English
	if v, ok := catalog[En][key]; ok {
		return v
	}
	return key
}

// For returns a single-argument translator function bound to a language.
// Useful as a template FuncMap entry.
func For(lang Lang) func(string) string {
	return func(key string) string {
		return T(lang, key)
	}
}
