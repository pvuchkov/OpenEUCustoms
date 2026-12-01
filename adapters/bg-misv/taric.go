package misv

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
	"openeucustoms/core"
)

var (
	code2      = regexp.MustCompile(`^[A-Z]{2}$`)
	code3      = regexp.MustCompile(`^[A-Z0-9]{3}$`)
	code4      = regexp.MustCompile(`^[A-Z0-9]{4}$`)
	tenDigits  = regexp.MustCompile(`^[0-9]{10}$`)
	procedure  = regexp.MustCompile(`^[0-9]{4}$`)
	preference = regexp.MustCompile(`^[0-9]{3}$`)
	decimal    = regexp.MustCompile(`^[0-9]{1,16}([.][0-9]{1,6})?$`)
)

func query(i core.TariffInput) (url.Values, error) {
	date, e := time.Parse(time.DateOnly, i.Date)
	if e != nil {
		return nil, fmt.Errorf("invalid tariff date")
	}
	if !tenDigits.MatchString(i.Commodity) || !code2.MatchString(i.Origin) || !procedure.MatchString(i.Procedure) || !preference.MatchString(i.Preference) || !in(i.Currency, "EUR BGN") {
		return nil, fmt.Errorf("invalid commodity, origin, procedure, preference or currency")
	}
	for _, v := range []string{i.Value, i.Gross, i.Net} {
		if !decimal.MatchString(v) {
			return nil, fmt.Errorf("invalid tariff amount or mass")
		}
	}
	if i.Quantity != "" && !decimal.MatchString(i.Quantity) {
		return nil, fmt.Errorf("invalid supplementary quantity")
	}
	if !in(i.InvoiceDestination, "1 2 3") {
		return nil, fmt.Errorf("invalid invoice destination")
	}
	q := url.Values{"Year": {date.Format("2006")}, "Month": {date.Format("01")}, "Day": {date.Format("02")}, "declaration_date": {date.Format("02/01/2006")}, "commodity_code": {i.Commodity}, "country_region": {i.Origin}, "eu_proc_code": {i.Procedure}, "preference": {i.Preference}, "itmp_value": {i.Value}, "currency": {i.Currency}, "gross_mass": {i.Gross}, "net_mass": {i.Net}, "supplementary_unit_quantity": {i.Quantity}, "dstb_value": {i.InvoiceDestination}, "suplementary_units.size": {"0"}, "additional_costs.size": {"0"}}
	for _, g := range []struct {
		name, key string
		codes     []string
		pattern   *regexp.Regexp
	}{{"nat_proc_codes", "nat_proc_code", i.Additional, code3}, {"eu_codes", "code", i.EUCodes, code4}, {"nat_codes", "code", i.NationalCodes, code4}, {"certificates", "certificate_id", i.Certificates, code4}} {
		if len(g.codes) > 99 {
			return nil, fmt.Errorf("too many tariff codes")
		}
		q.Set(g.name+".size", strconv.Itoa(len(g.codes)))
		for n, v := range g.codes {
			if !g.pattern.MatchString(v) {
				return nil, fmt.Errorf("invalid code in %s", g.name)
			}
			q.Set(fmt.Sprintf("%s.%d.%s", g.name, n, g.key), v)
		}
	}
	return q, nil
}
func (a *Adapter) Preflight(ctx context.Context, i core.TariffInput) (core.TariffResult, error) {
	q, e := query(i)
	if e != nil {
		return core.TariffResult{}, e
	}
	req, e := http.NewRequestWithContext(ctx, "GET", a.endpoint+"?"+q.Encode(), nil)
	if e != nil {
		return core.TariffResult{}, e
	}
	resp, e := a.client.Do(req)
	if e != nil {
		return core.TariffResult{}, fmt.Errorf("TARIC unavailable: %w", ctxOrNetwork(ctx))
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return core.TariffResult{}, fmt.Errorf("TARIC HTTP %d", resp.StatusCode)
	}
	const limit = 4 << 20
	b, e := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if e != nil || len(b) > limit {
		return core.TariffResult{}, fmt.Errorf("incomplete or oversized TARIC result")
	}
	return parseTariff(string(b))
}
func ctxOrNetwork(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("network or timeout")
}
func content(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(t *html.Node) {
		if t.Type == html.TextNode {
			b.WriteString(t.Data)
			b.WriteByte(' ')
		}
		for c := t.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}
func parseTariff(body string) (core.TariffResult, error) {
	doc, e := html.Parse(strings.NewReader(body))
	out := core.TariffResult{Levies: []core.Levy{}, Errors: []string{}, Warnings: []string{}}
	if e != nil {
		return out, e
	}
	var summary *html.Node
	var broken bool
	var visit func(*html.Node, bool)
	visit = func(n *html.Node, inside bool) {
		if n.Type == html.ElementNode && n.Data == "h2" && content(n) == "Сума на налозите" {
			for next := n.NextSibling; next != nil; next = next.NextSibling {
				if next.Type == html.ElementNode {
					if next.Data == "table" {
						summary = next
					}
					break
				}
			}
		}
		if n == summary {
			inside = true
		}
		if n.Data == "tr" {
			var cells []*html.Node
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Data == "td" {
					cells = append(cells, c)
				}
			}
			for j := 0; j+1 < len(cells); j++ {
				if len(cells[j].Data) == 0 {
					continue
				}
				label := content(cells[j])
				switch label {
				case "Грешка:", "Предупреждение:":
					target := &out.Errors
					if label == "Предупреждение:" {
						target = &out.Warnings
					}
					v := content(cells[j+1])
					if !slices.Contains(*target, v) {
						*target = append(*target, v)
					}
				}
			}
			if inside && len(cells) == 7 {
				kind := content(cells[1])
				if kind != "-" {
					parts := strings.Fields(content(cells[5]))
					if len(parts) != 2 || !decimal.MatchString(parts[0]) || !in(parts[1], "EUR BGN") {
						broken = true
					} else {
						out.Levies = append(out.Levies, core.Levy{Type: kind, Basis: content(cells[3]), Rate: content(cells[4]), Amount: parts[0], Currency: parts[1]})
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			visit(c, inside)
		}
	}
	visit(doc, false)
	if broken || len(out.Levies) == 0 && len(out.Errors) == 0 {
		return out, fmt.Errorf("TARIC returned no recognised assessment")
	}
	return out, nil
}
