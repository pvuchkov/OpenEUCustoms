package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"openeucustoms/internal/assets"
	"path/filepath"
)

//go:embed core/*.json adapters/bg-misv/*.json
var resources embed.FS

func Load(dir string) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	for _, folder := range []string{"core", "adapters/bg-misv"} {
		sub, _ := fs.Sub(resources, folder)
		raw, e := assets.Read(sub, "", ".json")
		if e != nil {
			return nil, e
		}
		for lang, b := range raw {
			m := out[lang]
			if m == nil {
				m = map[string]string{}
				out[lang] = m
			}
			if e = json.Unmarshal([]byte(b), &m); e != nil {
				return nil, e
			}
		}
	}
	if dir != "" {
		empty, _ := fs.Sub(resources, "core")
		raw, e := assets.Read(empty, filepath.Join(dir, "locales"), ".json")
		if e != nil {
			return nil, e
		}
		for lang, b := range raw {
			m := out[lang]
			if m == nil {
				m = map[string]string{}
				out[lang] = m
			}
			if e = json.Unmarshal([]byte(b), &m); e != nil {
				return nil, fmt.Errorf("locales/%s.json: %w", lang, e)
			}
		}
	}
	return out, nil
}
