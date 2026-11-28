// Package i18n translates stable application and database keys into user-facing text.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/text/language"
)

const (
	English = "en"
	German  = "de"
)

var (
	//go:embed locales/*.json
	localeFiles embed.FS

	supportedTags = []language.Tag{language.English, language.German}
	matcher       = language.NewMatcher(supportedTags)
	catalogs      = mustLoadCatalogs()
)

// Translator is immutable and safe to share within a request.
type Translator struct {
	language string
}

func New(language string) Translator {
	if !IsSupported(language) {
		language = English
	}
	return Translator{language: language}
}

func (tr Translator) Language() string {
	return tr.language
}

// T translates a fixed application message. English is the fallback locale and
// the key itself is returned when a catalog entry is missing.
func (tr Translator) T(key string, args ...any) string {
	message, ok := tr.lookup(key)
	if !ok {
		message = key
	}
	if len(args) == 0 {
		return message
	}
	return fmt.Sprintf(message, args...)
}

// DB translates a controlled database value. The database value remains a
// useful English fallback when a newly added code is not in the catalogs yet.
func (tr Translator) DB(domain string, code any, fallback string) string {
	key := domain + "." + fmt.Sprint(code)
	if message, ok := tr.lookup(key); ok {
		return message
	}
	return fallback
}

func (tr Translator) lookup(key string) (string, bool) {
	if messages, ok := catalogs[tr.language]; ok {
		if message, ok := messages[key]; ok {
			return message, true
		}
	}
	message, ok := catalogs[English][key]
	return message, ok
}

func IsSupported(value string) bool {
	return value == English || value == German
}

// Match chooses a supported language from an HTTP Accept-Language value.
func Match(acceptLanguage string) string {
	tag, _ := language.MatchStrings(matcher, acceptLanguage)
	base, _ := tag.Base()
	if base.String() == German {
		return German
	}
	return English
}

func mustLoadCatalogs() map[string]map[string]string {
	entries, err := localeFiles.ReadDir("locales")
	if err != nil {
		panic(fmt.Sprintf("read translation catalogs: %v", err))
	}

	result := make(map[string]map[string]string, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		language := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		contents, err := localeFiles.ReadFile("locales/" + entry.Name())
		if err != nil {
			panic(fmt.Sprintf("read translation catalog %s: %v", entry.Name(), err))
		}
		messages := map[string]string{}
		if err := json.Unmarshal(contents, &messages); err != nil {
			panic(fmt.Sprintf("parse translation catalog %s: %v", entry.Name(), err))
		}
		result[language] = messages
	}

	if _, ok := result[English]; !ok {
		panic("English translation catalog is required")
	}
	return result
}
