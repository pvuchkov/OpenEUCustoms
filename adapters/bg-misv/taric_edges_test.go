package misv

import (
	"strings"
	"testing"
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
