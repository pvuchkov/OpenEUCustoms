package misv

import (
	"encoding/json"
	"strings"
	"testing"

	"openeucustoms/core"
)

func TestIncompleteTariffSummary(t *testing.T) {
	const heading = "<h2>Сума на налозите</h2>"
	const duty = "<tr><td>1</td><td>A00</td><td>103</td><td>100</td><td>0.12</td><td>12.00 EUR</td><td>-</td></tr>"
	for name, row := range map[string]string{
		"missing VAT cell":    "<tr><td>2</td><td>B00</td><td>305</td><td>112</td><td>0.20</td><td>22.40 EUR</td></tr>",
		"unidentified levy":   strings.Replace(duty, "A00", "", 1),
		"non-levy with money": strings.Replace(duty, "A00", "-", 1),
	} {
		t.Run(name, func(t *testing.T) {
			r, err := parseTariff(heading + "<table>" + duty + row + "</table>")
			if err == nil || len(r.Levies) != 0 {
				t.Fatalf("returned partial assessment: %+v, %v", r, err)
			}
		})
	}
}

func TestNestedTariffDetails(t *testing.T) {
	const detail = "<table><tr><td>1</td><td>A00</td><td>103</td><td>50</td><td>0.12</td><td>6.00 EUR</td><td>-</td></tr><tr><td>Предупреждение:</td><td>215-CR15</td></tr></table>"
	body := "<h2>Сума на налозите</h2><table><thead><tr><th>Тип налог</th></tr></thead><tbody><tr><td>1</td><td>A00</td><td>103</td><td>100</td><td>0.12</td><td>12.00 EUR</td><td>" + detail + "</td></tr></tbody></table>"
	r, err := parseTariff(body)
	if err != nil || len(r.Levies) != 1 || r.Levies[0].Amount != "12.00" || len(r.Warnings) != 1 || r.Warnings[0] != "215-CR15" {
		t.Fatalf("%+v, %v", r, err)
	}
}

func TestTariffNonMonetarySummary(t *testing.T) {
	body := "<h2>Сума на налозите</h2><table><tr><td>1</td><td>-</td><td>103</td><td>-</td><td>-</td><td>-</td><td>-</td></tr></table>"
	r, err := parseTariff(body)
	if err != nil || len(r.Levies) != 0 || len(r.Errors) != 0 {
		t.Fatalf("expected valid zero-levy assessment, got %+v, %v", r, err)
	}
}

func TestTariffCurrenciesOptionalFieldsAndWhitespace(t *testing.T) {
	var in core.TariffInput
	if err := json.Unmarshal([]byte(example(t, "tariff.json")), &in); err != nil {
		t.Fatal(err)
	}
	// The H1 invoice may be in USD, but the live calculator offers only EUR and BGN.
	for _, c := range []string{"USD", "ZZZ"} {
		other := in
		other.Currency = c
		if q, err := query(other); err == nil || q != nil || !strings.Contains(err.Error(), "EUR") {
			t.Errorf("expected actionable unsupported currency error for %s, got %v", c, err)
		}
	}
	// F15 allows omitted Net and Preference.
	f15 := in
	f15.Additional = []string{"F15"}
	f15.Net = ""
	f15.Preference = ""
	if _, err := query(f15); err != nil {
		t.Fatalf("expected F15 without Net/Preference accepted, got %v", err)
	}

	// Preference 200 with PreferentialOrigin and omitted Origin.
	pref := in
	pref.Preference = "200"
	pref.Origin = ""
	pref.PreferentialOrigin = "DE"
	if _, err := query(pref); err != nil {
		t.Fatalf("expected preferential origin without CountryOfOrigin accepted, got %v", err)
	}

	// XML whitespace around numeric fields is trimmed by ItemParameters.
	raw := strings.Replace(sampleXML(t), "<GrossMassKg>2</GrossMassKg>", "<GrossMassKg> 2 </GrossMassKg>", 1)
	params, err := ItemParameters(raw, "2026-12-01", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := query(params); err != nil {
		t.Fatalf("expected trimmed XML params accepted, got %v", err)
	}
}
