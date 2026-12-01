// Package misv implements the Bulgarian trader file interface.
package misv

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/beevik/etree"
	"github.com/jacoelho/xsd"

	"openeucustoms/core"
)

//go:embed data/schemas/*.xsd data/catalog.json
var data embed.FS

type Catalog struct {
	Version      string
	Offices      map[string]map[string]string
	Codes        map[string]map[string]string
	ExampleCodes map[string]map[string]string
	Rules        map[string]string
	Fields       map[string][]map[string]any
}

var catalog = sync.OnceValues(func() (*Catalog, error) {
	var c Catalog
	b, e := data.ReadFile("data/catalog.json")
	if e == nil {
		e = json.Unmarshal(b, &c)
	}
	return &c, e
})

func Metadata() (*Catalog, error) { return catalog() }

type Adapter struct {
	client   *http.Client
	endpoint string
}

func New() *Adapter {
	return &Adapter{
		client: &http.Client{
			Timeout:       12 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		endpoint: "https://taric.customs.bg/tariccm/tariccm/calcc_BG",
	}
}
func (*Adapter) ID() string { return "bg-misv" }
func (*Adapter) Codes(list, language string) map[string]string {
	c, e := Metadata()
	if e != nil {
		return nil
	}
	if list != "COL" {
		return c.Codes[list]
	}
	out := map[string]string{}
	for k, m := range c.Offices {
		out[k] = m[language]
		if out[k] == "" {
			out[k] = m["bg"]
		}
	}
	return out
}

type resolver struct{}

func (resolver) ResolveSchema(_, name string) (xsd.SchemaSource, error) {
	if path.Base(name) != name {
		return xsd.SchemaSource{}, fmt.Errorf("unknown schema")
	}
	b, err := data.ReadFile("data/schemas/" + name)
	return xsd.Bytes(name, b).WithResolver(resolver{}), err
}

var schemas sync.Map

func schema(name string) (*xsd.Engine, error) {
	compile, _ := schemas.LoadOrStore(name, sync.OnceValues(func() (*xsd.Engine, error) {
		src, e := (resolver{}).ResolveSchema("", name+".xsd")
		if e != nil {
			return nil, e
		}
		return xsd.Compile(src)
	}))
	return compile.(func() (*xsd.Engine, error))()
}
func parseDocument(raw string) (*etree.Document, error) {
	if len(raw) > 16<<20 || strings.Contains(raw, "<!DOCTYPE") {
		return nil, fmt.Errorf("unsupported XML size or DTD")
	}
	doc := etree.NewDocument()
	if err := doc.ReadFromString(raw); err != nil {
		return nil, err
	}
	if len(doc.ChildElements()) != 1 {
		return nil, fmt.Errorf("expected one XML document element")
	}
	return doc, nil
}
func tree(raw string) (*etree.Element, error) {
	doc, err := parseDocument(raw)
	if err != nil {
		return nil, err
	}
	return doc.Root(), nil
}
func val(e *etree.Element, p string) string {
	if e != nil {
		if n := e.FindElement(p); n != nil {
			return n.Text()
		}
	}
	return ""
}
func put(e *etree.Element, k, v string) { e.CreateElement(k).SetText(v) }
func optional(e *etree.Element, k, v string) {
	if v != "" {
		put(e, k, v)
	}
}
func nested(e *etree.Element, k, leaf, v string) {
	if v != "" {
		put(e.CreateElement(k), leaf, v)
	}
}
func list(e *etree.Element, p string) []string {
	var out []string
	for _, n := range e.FindElements(p) {
		out = append(out, n.Text())
	}
	return out
}

var operatorPattern = regexp.MustCompile(`^[0-9]{1,13}$`)

func ReserveLRN(s core.Store, operator string, now time.Time) (string, error) {
	if !operatorPattern.MatchString(operator) {
		return "", fmt.Errorf("operatorID: 1–13 digits (RBG007)")
	}
	prefix := now.Format("06") + strings.Repeat("0", 13-len(operator)) + operator + "H0"
	n, e := s.Next("bg-misv/"+prefix, 99999)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%s%05d", prefix, n), nil
}
func (*Adapter) Decode(raw string) (core.Response, error) {
	r, e := tree(raw)
	if e != nil {
		return core.Response{}, e
	}
	switch r.Tag {
	case "BG906A", "BG426A", "BG428A", "BG429A", "BG460A":
	default:
		return core.Response{}, fmt.Errorf("unsupported response %q", r.Tag)
	}
	engine, e := schema(r.Tag)
	if e != nil {
		return core.Response{}, e
	}
	if e = engine.Validate(strings.NewReader(raw)); e != nil {
		return core.Response{}, e
	}
	if val(r, "MessageType") != r.Tag {
		return core.Response{}, fmt.Errorf("MessageType does not match %s", r.Tag)
	}
	h := r.SelectElement("HEADER")
	if r.Tag == "BG906A" {
		h = r.SelectElement("DECHEA")
	}
	res := core.Response{Type: r.Tag, MRN: val(h, "Mrn"), LRN: val(h, "Lrn"), Errors: []core.Issue{}}
	for _, f := range r.SelectElements("FUNCTIONALERROR") {
		res.Errors = append(res.Errors, core.Issue{
			Code:   val(f, "ErrorType"),
			Field:  val(f, "ErrorPointer"),
			Detail: strings.TrimSpace(val(f, "ErrorReason") + " " + val(f, "ErrorDescription")),
		})
	}
	return res, nil
}

func ObserveLRN(s core.Store, lrn string) error {
	if !portalLRN.MatchString(lrn) || lrn[16] != '0' {
		return nil
	}
	n, e := strconv.ParseUint(lrn[17:], 10, 64)
	if e != nil {
		return e
	}
	return s.Observe("bg-misv/"+lrn[:17], n)
}
