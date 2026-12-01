package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineCommands(t *testing.T) {
	var out bytes.Buffer
	if e := run([]string{"generate", "../../examples/commercial.json"}, &out); e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(t.TempDir(), "example.xml")
	if e := os.WriteFile(file, out.Bytes(), 0600); e != nil {
		t.Fatal(e)
	}
	out.Reset()
	if e := run([]string{"validate", file}, &out); e != nil || strings.TrimSpace(out.String()) != "[]" {
		t.Fatal(e, out.String())
	}
	out.Reset()
	if e := run([]string{"decode", "../../examples/BG906A.xml"}, &out); e != nil || !strings.Contains(out.String(), "RBG196") {
		t.Fatal(e, out.String())
	}
	if e := run([]string{"validate", "../../examples/BG906A.xml"}, &out); e == nil {
		t.Fatal("wrong root passed")
	}
	if e := run([]string{"template", "relocation"}, &out); e != nil {
		t.Fatal(e)
	}
}
