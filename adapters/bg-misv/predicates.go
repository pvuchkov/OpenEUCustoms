package misv

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/antchfx/xmlquery"
	"github.com/antchfx/xpath"

	"openeucustoms/core"
)

//go:embed h1-rules.json
var definitions []byte

type predicate struct {
	ID, Invalid, Field string
	selector           *xpath.Expr
}

var predicates = sync.OnceValues(func() ([]predicate, error) {
	var rules []predicate
	if e := json.Unmarshal(definitions, &rules); e != nil {
		return nil, e
	}
	for i, r := range rules {
		sel, e := xpath.Compile(r.Invalid)
		if e != nil {
			return nil, fmt.Errorf("%s: %w", r.ID, e)
		}
		rules[i].selector = sel
	}
	return rules, nil
})

func indexedPath(n *xmlquery.Node) string {
	var parts []string
	for ; n != nil && n.Type == xmlquery.ElementNode; n = n.Parent {
		index := 1
		for s := n.PrevSibling; s != nil; s = s.PrevSibling {
			if s.Type == xmlquery.ElementNode && s.Data == n.Data {
				index++
			}
		}
		name := n.Data
		if index > 1 {
			name = fmt.Sprintf("%s[%d]", name, index)
		}
		parts = append(parts, name)
	}
	slices.Reverse(parts)
	return strings.Join(parts, "/")
}
func evaluate(raw string) ([]core.Issue, error) {
	rules, e := predicates()
	if e != nil {
		return nil, e
	}
	doc, e := xmlquery.Parse(strings.NewReader(raw))
	if e != nil {
		return nil, e
	}
	var out []core.Issue
	for _, r := range rules {
		for _, node := range xmlquery.QuerySelectorAll(doc, r.selector) {
			p := indexedPath(node)
			if r.Field != "" {
				p += "/" + r.Field
			}
			out = append(out, core.Issue{Code: r.ID, Field: p})
		}
	}
	return out, nil
}
