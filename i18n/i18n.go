package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"openeucustoms/internal/assets"
)

//go:embed core/*.json adapters/bg-misv/*.json
var resources embed.FS

func Load(dir string) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	var layers []fs.FS
	for _, folder := range []string{"core", "adapters/bg-misv"} {
		sub, e := fs.Sub(resources, folder)
		if e != nil {
			return nil, e
		}
		layers = append(layers, sub)
	}
	if dir != "" {
		layers = append(layers, os.DirFS(filepath.Join(dir, "locales")))
	}
	for _, layer := range layers {
		catalogs, e := assets.Read(layer, "", ".json")
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return nil, e
		}
		for lang, b := range catalogs {
			labels := out[lang]
			if labels == nil {
				labels = map[string]string{}
			}
			var overrides map[string]string
			if e = json.Unmarshal([]byte(b), &overrides); e != nil {
				return nil, fmt.Errorf("%s.json: %w", lang, e)
			}
			for key, text := range overrides {
				labels[key] = text
			}
			out[lang] = labels
		}
	}
	return out, nil
}
