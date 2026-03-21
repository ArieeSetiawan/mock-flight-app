package locales

import (
	_ "embed"
	"encoding/json"
	"sync"
)

// Embed your JSON files
//
//go:embed en.json
var enJSON []byte

//go:embed id.json
var idJSON []byte

var (
	translations map[string]map[string]string
	once         sync.Once
)

func LoadLocales() error {
	once.Do(func() {
		translations = make(map[string]map[string]string)

		files := map[string][]byte{
			"en": enJSON,
			"id": idJSON,
		}

		for lang, data := range files {
			m := map[string]string{}
			if err := json.Unmarshal(data, &m); err != nil {
				panic(err)
			}
			translations[lang] = m
		}
	})
	return nil
}

func T(lang, key string) string {
	if m, ok := translations[lang]; ok {
		if val, ok := m[key]; ok {
			return val
		}
	}
	// fallback to English
	if m, ok := translations["en"]; ok {
		if val, ok := m[key]; ok {
			return val
		}
	}
	return key
}
