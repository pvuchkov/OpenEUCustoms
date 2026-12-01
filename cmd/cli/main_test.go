package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestGenerateReservesFreshReference(t *testing.T) {
	t.Setenv("OPENEU_CUSTOMS_DATA", t.TempDir())
	b, e := os.ReadFile("../../examples/commercial.json")
	if e != nil {
		t.Fatal(e)
	}
	prefix := time.Now().Format("06") + "0000999999999H0"
	path := filepath.Join(t.TempDir(), "existing.json")
	if e = os.WriteFile(path, bytes.Replace(b, []byte("260000999999999H000001"), []byte(prefix+"00001"), 1), 0600); e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run([]string{"generate", path, "999999999"}, &out); e != nil || !strings.Contains(out.String(), "<Lrn>"+prefix+"00002</Lrn>") {
		t.Fatalf("expected a fresh reference, err=%v", e)
	}
}

func TestTariffRejectsTrailingJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tariff.json")
	for _, body := range []string{"{} {}", "{} trailing"} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if e := run([]string{"taric-check", path}, &out); e == nil || !strings.Contains(e.Error(), "JSON") {
			t.Fatalf("expected JSON input error, got %v", e)
		}
	}
}

func TestGenerateRejectsUnknownAndTrailingJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	for _, body := range []string{`{"Dataset":"H1","UnknownField":1}`, `{"Dataset":"H1"} {}`} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := run([]string{"generate", path}, &out); err == nil {
			t.Fatalf("expected error for %s", body)
		}
	}
}

func TestDecodeExplainsReasonWithDescription(t *testing.T) {
	b, err := os.ReadFile("../../examples/BG906A.xml")
	if err != nil {
		t.Fatal(err)
	}
	xml := strings.Replace(string(b), "</ErrorReason>", "</ErrorReason><ErrorDescription>Extra detail</ErrorDescription>", 1)
	path := filepath.Join(t.TempDir(), "BG906A.xml")
	if err := os.WriteFile(path, []byte(xml), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"decode", path, "en"}, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "Net mass exceeds gross mass.") || !strings.Contains(got, "Extra detail") {
		t.Fatalf("expected translated rule and description, got %s", got)
	}
}
