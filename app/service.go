// Package app composes the offline workspace used by Wails and the CLI.
package app

import (
	"context"

	"os"
	"path/filepath"
	"time"

	misv "openeucustoms/adapters/bg-misv"
	"openeucustoms/core"
	"openeucustoms/i18n"
	"openeucustoms/themes"
)

type Service struct {
	Store    core.Store
	Adapter  core.CountryAdapter
	assetDir string
}

func New() (*Service, error) {
	root, e := os.UserConfigDir()
	if e != nil {
		return nil, e
	}
	bin, e := os.Executable()
	if e != nil {
		return nil, e
	}
	if override := os.Getenv("OPENEU_CUSTOMS_DATA"); override != "" {
		root = override
	} else {
		root = filepath.Join(root, "OpenEUCustoms")
	}
	return &Service{
		Store:    core.Store{Path: filepath.Join(root, "workspace.db")},
		Adapter:  misv.New(),
		assetDir: desktopAssetDir(bin),
	}, nil
}

// The AppImage runtime executes the desktop binary inside a temporary mount.
func desktopAssetDir(bin string) string {
	dir, image := os.Getenv("APPDIR"), os.Getenv("APPIMAGE")
	if filepath.IsAbs(dir) && filepath.IsAbs(image) {
		if rel, err := filepath.Rel(dir, bin); err == nil && filepath.IsLocal(rel) {
			return filepath.Dir(image)
		}
	}
	return filepath.Dir(bin)
}

type Workspace struct {
	Drafts   []core.Draft
	Profiles []core.Profile
	Locales  map[string]map[string]string
	Themes   map[string]string
	Offices  map[string]map[string]string
	Codes    map[string]map[string]string
	Rules    map[string]string
	Fields   []map[string]any
	Version  string
}

func (s *Service) Workspace() (Workspace, error) {
	var w Workspace
	var e error
	if w.Drafts, e = s.Store.Drafts(); e != nil {
		return w, e
	}
	if w.Profiles, e = s.Store.Profiles(); e != nil {
		return w, e
	}
	if w.Locales, e = i18n.Load(s.assetDir); e != nil {
		return w, e
	}
	if w.Themes, e = themes.Load(s.assetDir); e != nil {
		return w, e
	}
	c, e := misv.Metadata()
	if e != nil {
		return w, e
	}
	w.Offices = c.Offices
	w.Codes = c.Codes
	w.Rules = c.Rules
	w.Version = c.Version
	w.Fields = c.Fields["BG415A"]
	return w, nil
}
func (s *Service) NewDraft(scenario string) (core.Draft, error) {
	d, e := core.Scenario(scenario)
	return core.Draft{ID: core.NewID(), Adapter: s.Adapter.ID(), Date: time.Now().Format(time.DateOnly), Declaration: d}, e
}
func (s *Service) SaveDraft(d core.Draft) error {
	if d.Expert || d.XML != "" {
		// Keep incomplete XML editable. A failed projection has no reliable LRN.
		d.Declaration, _ = s.Adapter.Import(d.XML)
	}
	if e := misv.ObserveLRN(s.Store, d.Declaration.LRN); e != nil {
		return e
	}
	return s.Store.SaveDraft(d)
}
func (s *Service) SaveProfile(p core.Profile) (core.Profile, error) {
	if p.ID == "" {
		p.ID = core.NewID()
	}
	return p, s.Store.SaveProfile(p)
}

// Project reads expert XML for the editor without reserving or observing an LRN.
func (s *Service) Project(raw string) (core.Declaration, error) {
	return s.Adapter.Import(raw)
}
func (s *Service) Import(raw string) (core.Draft, error) {
	d, e := s.Adapter.Import(raw)
	if e != nil {
		return core.Draft{}, e
	}
	if e = misv.ObserveLRN(s.Store, d.LRN); e != nil {
		return core.Draft{}, e
	}
	return core.Draft{
		ID:          core.NewID(),
		Adapter:     s.Adapter.ID(),
		Expert:      true,
		Name:        d.LRN,
		Date:        time.Now().Format(time.DateOnly),
		Declaration: d,
		XML:         raw,
	}, nil
}
func (s *Service) Number(d core.Draft) (core.Draft, error) {
	now := time.Now()
	if d.Expert || d.XML != "" {
		projection, err := s.Adapter.Import(d.XML)
		if err != nil {
			return d, err
		}
		if _, err = misv.Reissue(d.XML, "", now); err != nil {
			return d, err
		}
		d.Declaration = projection
	}
	if e := misv.ObserveLRN(s.Store, d.Declaration.LRN); e != nil {
		return d, e
	}
	lrn, e := misv.ReserveLRN(s.Store, d.OperatorID, now)
	if e != nil {
		return d, e
	}
	if d.Expert || d.XML != "" {
		d.XML, e = misv.Reissue(d.XML, lrn, now)
		if e != nil {
			return d, e
		}
	}
	d.Declaration.LRN = lrn
	return d, nil
}
func (s *Service) Clone(d core.Draft) (core.Draft, error) {
	if d.Expert || d.XML != "" {
		projection, err := s.Adapter.Import(d.XML)
		if err != nil {
			return d, err
		}
		d.Declaration = projection
	}
	if e := misv.ObserveLRN(s.Store, d.Declaration.LRN); e != nil {
		return d, e
	}
	d.ID = core.NewID()
	d.Name = ""
	d.Declaration.LRN = ""
	if d.Expert || d.XML != "" {
		var e error
		d.XML, e = misv.Reissue(d.XML, "", time.Now())
		if e != nil {
			return d, e
		}
	}
	return d, nil
}
func (s *Service) Preview(d core.Draft) (string, error) {
	if d.Expert || d.XML != "" {
		return d.XML, nil
	}
	return s.Adapter.Generate(d.Declaration, time.Now())
}

type Report struct {
	XML       string
	Issues    []core.Issue
	Documents []core.Document
}

func (s *Service) Check(d core.Draft) (Report, error) {
	x, e := s.Preview(d)
	if e != nil {
		return Report{}, e
	}
	out := Report{XML: x, Issues: s.Adapter.Validate(x)}
	if len(out.Issues) == 0 {
		out.Documents, e = misv.Checklist(x)
	}
	return out, e
}
func (s *Service) Decode(raw string) (core.Response, error) { return s.Adapter.Decode(raw) }
func (s *Service) Tariff(i core.TariffInput) (core.TariffResult, error) {
	return s.Adapter.Preflight(context.Background(), i)
}
func (s *Service) TariffItem(d core.Draft, index int) (core.TariffResult, error) {
	raw, e := s.Preview(d)
	if e != nil {
		return core.TariffResult{}, e
	}
	params, e := misv.ItemParameters(raw, d.Date, index)
	if e != nil {
		return core.TariffResult{}, e
	}
	return s.Tariff(params)
}
