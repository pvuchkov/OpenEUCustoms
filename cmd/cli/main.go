package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"openeucustoms/i18n"

	misv "openeucustoms/adapters/bg-misv"
	"openeucustoms/app"
	"openeucustoms/core"
)

const usage = "openeucustoms validate FILE.xml | generate H1.json [OPERATOR_ID] | taric-check PARAMS.json | decode RESPONSE.xml [LANG] | template commercial|relocation|blank"

func decodeJSON(b []byte, dst any) error {
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if e := dec.Decode(dst); e != nil {
		return e
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return errors.New("expected exactly one JSON object")
	}
	return nil
}

func run(args []string, out io.Writer) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, usage)
		return nil
	}
	if len(args) < 2 || len(args) > 3 || len(args) == 3 && args[0] != "generate" && args[0] != "decode" {
		return errors.New(usage)
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if args[0] == "template" {
		d, e := core.Scenario(args[1])
		if e != nil {
			return e
		}
		return enc.Encode(d)
	}
	f, e := os.Open(args[1])
	if e != nil {
		return e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, (16<<20)+1))
	if e != nil {
		return e
	}
	if len(b) > 16<<20 {
		return errors.New("file too large")
	}
	a := misv.New()
	switch args[0] {
	case "validate":
		issues := a.Validate(string(b))
		if e := enc.Encode(issues); e != nil {
			return e
		}
		if len(issues) > 0 {
			return errors.New("validation failed")
		}
		return nil
	case "decode":
		r, e := a.Decode(string(b))
		if e != nil {
			return e
		}
		lang := "bg"
		if len(args) == 3 {
			lang = args[2]
		}
		bin, e := os.Executable()
		if e != nil {
			return e
		}
		catalogs, e := i18n.Load(filepath.Dir(bin))
		if e != nil {
			return e
		}
		labels, ok := catalogs[lang]
		if !ok {
			return fmt.Errorf("unknown language %q", lang)
		}
		label := func(key string) string {
			if v := labels[key]; v != "" {
				return v
			}
			if v := catalogs["en"][key]; v != "" {
				return v
			}
			return key
		}
		explain := func(detail string) string {
			if v := label(detail); v != detail {
				return v
			}
			if head, rest, ok := strings.Cut(detail, " "); ok {
				if v := label(head); v != head {
					return strings.TrimSpace(v + " " + rest)
				}
			}
			return detail
		}
		messages := []string{}
		for _, issue := range r.Errors {
			messages = append(messages, strings.TrimSpace(label("CL049."+issue.Code)+" "+explain(issue.Detail)))
		}
		return enc.Encode(struct {
			core.Response
			Status   string
			Messages []string
		}{r, label(r.Type), messages})
	case "generate":
		var d core.Declaration
		if e := decodeJSON(b, &d); e != nil {
			return e
		}
		if len(args) == 3 {
			s, e := app.New()
			if e != nil {
				return e
			}
			numbered, e := s.Number(core.Draft{Declaration: d, OperatorID: args[2]})
			if e != nil {
				return e
			}
			d = numbered.Declaration
		}
		raw, e := a.Generate(d, time.Now())
		if e != nil {
			return e
		}
		if issues := a.Validate(raw); len(issues) > 0 {
			b, _ := json.Marshal(issues)
			return fmt.Errorf("validation: %s", b)
		}
		_, e = io.WriteString(out, raw)
		return e
	case "taric-check":
		var i core.TariffInput
		if e := decodeJSON(b, &i); e != nil {
			return e
		}
		s, e := app.New()
		if e != nil {
			return e
		}
		r, e := s.Tariff(i)
		if e != nil {
			return e
		}
		if e = enc.Encode(r); e != nil {
			return e
		}
		if len(r.Errors) > 0 {
			return errors.New("tariff assessment blocked")
		}
		return nil
	default:
		return errors.New(usage)
	}
}
func main() {
	if e := run(os.Args[1:], os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
