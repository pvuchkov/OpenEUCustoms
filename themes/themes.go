package themes

import (
	"embed"
	"openeucustoms/internal/assets"
	"path/filepath"
)

//go:embed *.css
var builtins embed.FS

func Load(dir string) (map[string]string, error) {
	return assets.Read(builtins, filepath.Join(dir, "themes"), ".css")
}
