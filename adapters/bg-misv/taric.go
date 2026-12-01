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
	f15 := slices.Contains(i.Additional, "F15")
	originOK := (i.Origin == "" && i.PreferentialOrigin != "") || code2.MatchString(i.Origin)
	prefOK := (i.Preference == "" && f15) || preference.MatchString(i.Preference)
	if !tenDigits.MatchString(i.Commodity) || !originOK || !procedure.MatchString(i.Procedure) || !prefOK {
		return nil, fmt.Errorf("invalid commodity, origin, procedure or preference")
	}
	if !in(i.Currency, "EUR BGN") {
		return nil, fmt.Errorf("TARIC calculator supports invoice currency EUR or BGN")
	}
	for _, v := range []string{i.Value, i.Gross} {
		if !decimal.MatchString(v) {
			return nil, fmt.Errorf("invalid tariff amount or mass")
		}
	}
	if !(i.Net == "" && f15) && !decimal.MatchString(i.Net) {
		return nil, fmt.Errorf("invalid tariff amount or mass")
	}
	if i.Quantity != "" && !decimal.MatchString(i.Quantity) {
		return nil, fmt.Errorf("invalid supplementary quantity")
	}
	if !in(i.InvoiceDestination, "1 2 3") {
		return nil, fmt.Errorf("invalid invoice destination")
	}
	q := url.Values{
		"Year":                        {date.Format("2006")},
		"Month":                       {date.Format("01")},
		"Day":                         {date.Format("02")},
		"declaration_date":            {date.Format("02/01/2006")},
		"commodity_code":              {i.Commodity},
		"country_region":              {i.Origin},
		"eu_proc_code":                {i.Procedure},
		"preference":                  {i.Preference},
		"itmp_value":                  {i.Value},
		"currency":                    {i.Currency},
		"gross_mass":                  {i.Gross},
		"net_mass":                    {i.Net},
		"supplementary_unit_quantity": {i.Quantity},
		"dstb_value":                  {i.InvoiceDestination},
		"suplementary_units.size":     {"0"},
		"additional_costs.size":       {"0"},
	}
	if i.PreferentialOrigin != "" && !(code2.MatchString(i.PreferentialOrigin) || procedure.MatchString(i.PreferentialOrigin)) {
		return nil, fmt.Errorf("invalid preferential origin")
	}
	if i.Quota != "" && !regexp.MustCompile(`^[0-9]{6}$`).MatchString(i.Quota) {
		return nil, fmt.Errorf("invalid quota order")
	}
	q.Set("country_preference", i.PreferentialOrigin)
	q.Set("quota", i.Quota)
	if len(i.Adjustments) > 99 {
		return nil, fmt.Errorf("too many adjustments")
	}
	q.Set("additional_costs.size", strconv.Itoa(len(i.Adjustments)))
	for n, cost := range i.Adjustments {
		if !code2.MatchString(cost.Code) || !decimal.MatchString(cost.Amount) {
			return nil, fmt.Errorf("invalid tariff adjustment")
		}
		q.Set(fmt.Sprintf("additional_costs.%d.ac_amount", n), cost.Amount)
		q.Set(fmt.Sprintf("additional_costs.%d.ac_code", n), cost.Code)
	}
	if len(i.Supplements) > 99 {
		return nil, fmt.Errorf("too many supplementary units")
	}
	q.Set("suplementary_units.size", strconv.Itoa(len(i.Supplements)))
	for n, s := range i.Supplements {
		if !regexp.MustCompile(`^[A-Z0-9]{1,4}$`).MatchString(s.Unit) || !decimal.MatchString(s.Quantity) {
			return nil, fmt.Errorf("invalid supplementary unit")
		}
		q.Set(fmt.Sprintf("suplementary_units.%d.amount", n), s.Quantity)
		q.Set(fmt.Sprintf("suplementary_units.%d.measurement_unit", n), s.Unit)
	}
	for _, g := range []struct {
		name, key string
		codes     []string
		pattern   *regexp.Regexp
	}{
		{"nat_proc_codes", "nat_proc_code", i.Additional, code3},
		{"eu_codes", "code", i.EUCodes, code4},
		{"nat_codes", "code", i.NationalCodes, code4},
		{"certificates", "certificate_id", i.Certificates, code4},
	} {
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

// A summary can contain nested tables with measure details or warnings.
func isSummaryRow(row, table *html.Node) bool {
	parent := row.Parent
	if parent == nil || table == nil {
		return false
	}
	switch parent.Data {
	case "thead", "tbody", "tfoot":
		parent = parent.Parent
	}
	return parent == table
}

func parseLevy(cells []*html.Node) (core.Levy, bool, error) {
	if len(cells) != 7 {
		return core.Levy{}, false, fmt.Errorf("unexpected TARIC summary row with %d columns", len(cells))
	}
	kind := content(cells[1])
	amount := content(cells[5])
	if kind == "-" && amount == "-" {
		return core.Levy{}, false, nil
	}
	parts := strings.Fields(amount)
	if !code3.MatchString(kind) || len(parts) != 2 || !decimal.MatchString(parts[0]) || !in(parts[1], "EUR BGN") {
		return core.Levy{}, false, fmt.Errorf("unrecognised TARIC levy or amount")
	}
	return core.Levy{Type: kind, Basis: content(cells[3]), Rate: content(cells[4]), Amount: parts[0], Currency: parts[1]}, true, nil
}

func parseTariff(body string) (core.TariffResult, error) {
	doc, e := html.Parse(strings.NewReader(body))
	out := core.TariffResult{Levies: []core.Levy{}, Errors: []string{}, Warnings: []string{}}
	if e != nil {
		return out, e
	}
	var summary *html.Node
	var summaryRows int
	var summaryErr error
	var visit func(*html.Node)
	visit = func(n *html.Node) {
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
		if n.Data == "tr" {
			var cells []*html.Node
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Data == "td" {
					cells = append(cells, c)
				}
			}
			for j := 0; j+1 < len(cells); j++ {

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
			if len(cells) > 0 && isSummaryRow(n, summary) && summaryErr == nil {
				summaryRows++
				var levy core.Levy
				var monetary bool
				levy, monetary, summaryErr = parseLevy(cells)
				if monetary {
					out.Levies = append(out.Levies, levy)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			visit(c)
		}
	}
	visit(doc)
	if summaryErr != nil {
		out.Levies = nil
		return out, summaryErr
	}
	if len(out.Levies) == 0 && len(out.Errors) == 0 && summaryRows == 0 {
		return out, fmt.Errorf("TARIC returned no recognised assessment")
	}
	return out, nil
}

func trimAll(values []string) []string {
	if len(values) == 0 {
		return values
	}
	out := make([]string, len(values))
	for n, v := range values {
		out[n] = strings.TrimSpace(v)
	}
	return out
}

// ItemParameters projects the XML so shipment-level codes also apply to imported items.
// The DTO has no fields for party data, document references, attachment IDs or free text.
func ItemParameters(raw, date string, index int) (core.TariffInput, error) {
	model, e := New().Import(raw)
	if e != nil {
		return core.TariffInput{}, e
	}
	if index < 0 || index >= len(model.Items) {
		return core.TariffInput{}, fmt.Errorf("unknown item")
	}
	root, e := tree(raw)
	if e != nil {
		return core.TariffInput{}, e
	}
	ship := root.SelectElement("GOODSSHIPMENT")
	item := ship.SelectElements("GOODITEM")[index]
	i := model.Items[index]
	var codes []string
	for _, path := range []string{"SupportingDocument/type", "AdditionalReference/type"} {
		codes = append(codes, trimAll(list(ship, path))...)
		codes = append(codes, trimAll(list(item, path))...)
	}
	var adjustments []core.Adjustment
	for _, a := range i.Adjustments {
		adjustments = append(adjustments, core.Adjustment{Code: strings.TrimSpace(a.Code), Amount: strings.TrimSpace(a.Amount)})
	}
	var supplements []core.Supplement
	for _, v := range item.SelectElements("EXTRASUPPLEMENTARYCODES") {
		supplements = append(supplements, core.Supplement{
			Unit:     strings.TrimSpace(val(v, "SupplementaryCodeType")),
			Quantity: strings.TrimSpace(val(v, "SupplementaryQuantity")),
		})
	}
	return core.TariffInput{
		Date:               strings.TrimSpace(date),
		Commodity:          strings.TrimSpace(i.Commodity),
		Origin:             strings.TrimSpace(i.Origin),
		Procedure:          strings.TrimSpace(i.Requested) + strings.TrimSpace(i.Previous),
		Preference:         strings.TrimSpace(i.Preference),
		Value:              strings.TrimSpace(i.Value),
		Currency:           strings.TrimSpace(model.Currency),
		Gross:              strings.TrimSpace(i.Gross),
		Net:                strings.TrimSpace(i.Net),
		Quantity:           strings.TrimSpace(i.Quantity),
		InvoiceDestination: strings.TrimSpace(i.InvoiceDestination),
		PreferentialOrigin: strings.TrimSpace(i.PreferentialOrigin),
		Quota:              strings.TrimSpace(i.Quota),
		Adjustments:        adjustments,
		Additional:         trimAll(i.Additional),
		EUCodes:            trimAll(i.EUCodes),
		NationalCodes:      trimAll(i.NationalCodes),
		Certificates:       codes,
		Supplements:        supplements,
	}, nil
}
