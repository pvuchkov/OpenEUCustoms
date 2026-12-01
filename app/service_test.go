package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	misv "openeucustoms/adapters/bg-misv"
	"openeucustoms/core"
)

func TestImportCorrectExport(t *testing.T) {
	dir := t.TempDir()
	s := &Service{Store: core.Store{Path: filepath.Join(dir, "store.db")}, Adapter: misv.New(), assetDir: dir}
	var m core.Declaration
	b, e := os.ReadFile("../examples/commercial.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &m); e != nil {
		t.Fatal(e)
	}
	m.LRN = time.Now().Format("06") + "0000999999999H000001"
	raw, e := s.Adapter.Generate(m, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	raw = strings.Replace(raw, "<GOODSSHIPMENT>", "<GOODSSHIPMENT><!-- example retained section -->", 1)
	imported, e := s.Import(raw)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.SaveDraft(imported); e != nil {
		t.Fatal(e)
	}
	cloned, e := s.Clone(imported)
	if e != nil || cloned.ID == imported.ID || cloned.Declaration.LRN != "" {
		t.Fatal(cloned, e)
	}
	cloned.OperatorID = "999999999"
	corrected, e := s.Number(cloned)
	if e != nil || corrected.Declaration.LRN == m.LRN || !strings.HasSuffix(corrected.Declaration.LRN, "00002") {
		t.Fatal(corrected, e)
	}
	report, e := s.Check(corrected)
	if e != nil || len(report.Issues) > 0 || !strings.Contains(report.XML, "example retained section") || len(report.Documents) != 1 {
		t.Fatal(report.Issues, e)
	}
	w, e := s.Workspace()
	if e != nil || len(w.Drafts) != 1 || w.Drafts[0].XML != raw || w.Codes["NL6013"]["N380"] == "" || w.Offices["BG001000"]["en"] == "" {
		t.Fatal("workspace", e)
	}
}
func TestExternalResources(t *testing.T) {
	dir := t.TempDir()
	s := &Service{Store: core.Store{Path: filepath.Join(dir, "data.db")}, Adapter: misv.New(), assetDir: dir}
	for _, sub := range []string{"themes", "locales"} {
		if e := os.Mkdir(filepath.Join(dir, sub), 0700); e != nil {
			t.Fatal(e)
		}
	}
	os.WriteFile(filepath.Join(dir, "locales", "en.json"), []byte(`{"workspace":"Example workspace"}`), 0600)
	os.WriteFile(filepath.Join(dir, "locales", "xx.json"), []byte(`{"language":"Example"}`), 0600)
	os.WriteFile(filepath.Join(dir, "themes", "example.css"), []byte(":root{--accent:#432}"), 0600)
	w, e := s.Workspace()
	if e != nil || w.Locales["en"]["workspace"] != "Example workspace" || w.Locales["en"]["BG906A"] == "" || w.Locales["xx"]["language"] != "Example" || w.Themes["example"] == "" {
		t.Fatal("overrides", e)
	}
	for k := range w.Locales["bg"] {
		if w.Locales["en"][k] == "" {
			t.Error("missing English", k)
		}
	}
}
func TestEmptyExpertXMLStaysInvalid(t *testing.T) {
	s := Service{Adapter: misv.New()}
	d := core.Draft{Expert: true}
	r, e := s.Check(d)
	if e != nil || len(r.Issues) == 0 || r.XML != "" {
		t.Fatal(r, e)
	}
}

func TestExpertNumberUsesEditedReference(t *testing.T) {
	s := Service{Store: core.Store{Path: filepath.Join(t.TempDir(), "workspace.db")}, Adapter: misv.New()}
	m, _ := core.Scenario("commercial")
	prefix := time.Now().Format("06") + "0000999999999H0"
	m.LRN = prefix + "00001"
	raw, e := s.Adapter.Generate(m, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	d, e := s.Import(raw)
	if e != nil {
		t.Fatal(e)
	}
	d.OperatorID = "999999999"
	d.XML = strings.Replace(d.XML, m.LRN, prefix+"00002", 1)
	if e = s.SaveDraft(d); e != nil {
		t.Fatal(e)
	}
	saved, e := s.Store.Drafts()
	if e != nil {
		t.Fatal(e)
	}
	if saved[0].Declaration.LRN != prefix+"00002" {
		t.Error("saved summary contains stale LRN")
	}
	next, e := s.Number(d)
	if e != nil || next.Declaration.LRN != prefix+"00003" {
		t.Errorf("reissue: %s %v", next.Declaration.LRN, e)
	}
}

func TestNumberDoesNotBurnSequenceOnIncompleteExpertXML(t *testing.T) {
	s := Service{Store: core.Store{Path: filepath.Join(t.TempDir(), "workspace.db")}, Adapter: misv.New()}
	broken := core.Draft{
		Expert:     true,
		OperatorID: "999999999",
		XML:        "<BG415A><DECHEA><DeclarationCode>H1</DeclarationCode></DECHEA><GOODSSHIPMENT/></BG415A>",
	}
	if _, err := s.Number(broken); err == nil {
		t.Fatal("expected error when envelope fields are missing")
	}
	m, _ := core.Scenario("commercial")
	numbered, err := s.Number(core.Draft{OperatorID: "999999999", Declaration: m})
	if err != nil || !strings.HasSuffix(numbered.Declaration.LRN, "00001") {
		t.Fatalf("expected first sequence 00001 after failed reissue, got %q, err=%v", numbered.Declaration.LRN, err)
	}
}

func TestAppImageExternalAssetLocation(t *testing.T) {
	base := t.TempDir()
	mount := filepath.Join(base, "mounted")
	portable := filepath.Join(base, "portable files")
	t.Setenv("APPDIR", mount)
	t.Setenv("APPIMAGE", filepath.Join(portable, "OpenEUCustoms.AppImage"))
	bin := filepath.Join(mount, "usr", "lib", "openeucustoms", "OpenEUCustoms")
	if got := desktopAssetDir(bin); got != portable {
		t.Fatalf("expected adjacent AppImage assets, got %q", got)
	}
	other := filepath.Join(base, "mounted-other", "OpenEUCustoms")
	if got := desktopAssetDir(other); got != filepath.Dir(other) {
		t.Fatalf("unexpected inherited AppImage directory %q", got)
	}
}
