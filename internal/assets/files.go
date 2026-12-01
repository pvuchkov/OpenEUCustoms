// Package assets combines embedded resources with optional files beside the executable.
package assets

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func Read(base fs.FS, dir, extension string) (map[string]string, error) {
	m := map[string]string{}
	load := func(f fs.FS) error {
		entries, e := fs.ReadDir(f, ".")
		if e != nil {
			return e
		}
		for _, x := range entries {
			if !x.Type().IsRegular() || filepath.Ext(x.Name()) != extension {
				continue
			}
			b, e := fs.ReadFile(f, x.Name())
			if e != nil {
				return e
			}
			m[strings.TrimSuffix(x.Name(), extension)] = string(b)
		}
		return nil
	}
	if e := load(base); e != nil {
		return nil, e
	}
	if dir != "" {
		if e := load(os.DirFS(dir)); e != nil && !os.IsNotExist(e) {
			return nil, fmt.Errorf("%s: %w", dir, e)
		}
	}
	return m, nil
}
