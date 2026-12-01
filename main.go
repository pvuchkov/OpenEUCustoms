package main

import (
	"context"
	"embed"
	"fmt"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"io"
	"log"
	"openeucustoms/app"
	"openeucustoms/core"
	"os"
	"path/filepath"
	"strings"
)

//go:embed all:web/dist
var frontend embed.FS

type Desktop struct {
	ctx     context.Context
	service *app.Service
}

func (d *Desktop) ready(ctx context.Context) {
	d.ctx = ctx
	runtime.OnFileDrop(ctx, func(_, _ int, paths []string) {
		if len(paths) != 1 || !strings.EqualFold(filepath.Ext(paths[0]), ".xml") {
			return
		}
		f, e := os.Open(paths[0])
		if e != nil {
			runtime.EventsEmit(ctx, "file-error", e.Error())
			return
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, (16<<20)+1))
		if e != nil || len(b) > 16<<20 {
			runtime.EventsEmit(ctx, "file-error", "XML > 16 MiB")
			return
		}
		runtime.EventsEmit(ctx, "dropped-xml", string(b))
	})
}
func (d *Desktop) Export(draft core.Draft) (bool, error) {
	r, e := d.service.Check(draft)
	if e != nil {
		return false, e
	}
	if len(r.Issues) > 0 {
		return false, fmt.Errorf("validation: %s %s", r.Issues[0].Code, r.Issues[0].Field)
	}
	dest, e := runtime.SaveFileDialog(d.ctx, runtime.SaveDialogOptions{DefaultFilename: "BG415A.xml", Filters: []runtime.FileFilter{{DisplayName: "XML", Pattern: "*.xml"}}})
	if dest == "" || e != nil {
		return false, e
	}
	f, e := os.CreateTemp(filepath.Dir(dest), ".openeucustoms-*.tmp")
	if e != nil {
		return false, e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(r.XML)
	closeErr := f.Close()
	if e != nil {
		return false, e
	}
	if closeErr != nil {
		return false, closeErr
	}
	e = os.Rename(f.Name(), dest)
	return e == nil, e
}
func main() {
	s, e := app.New()
	if e != nil {
		log.Fatal(e)
	}
	d := &Desktop{service: s}
	e = wails.Run(&options.App{Title: "OpenEUCustoms", Width: 1280, Height: 840, MinWidth: 780, MinHeight: 540, AssetServer: &assetserver.Options{Assets: frontend}, OnDomReady: d.ready, DragAndDrop: &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true}, Bind: []interface{}{s, d}})
	if e != nil {
		log.Fatal(e)
	}
}
