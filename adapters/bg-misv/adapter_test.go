package misv

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"openeucustoms/core"
)

func example(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("../../examples/" + name)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func sampleXML(t *testing.T) string {
	t.Helper()
	var d core.Declaration
	if e := json.Unmarshal([]byte(example(t, "commercial.json")), &d); e != nil {
		t.Fatal(e)
	}
	raw, e := New().Generate(d, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	return raw
}
func TestH1(t *testing.T) {
	raw := sampleXML(t)
	a := New()
	if issues := a.Validate(raw); len(issues) > 0 {
		t.Fatal(issues)
	}
	if strings.Contains(raw, "attachmentUID") {
		t.Fatal("invented attachment")
	}
	d, e := a.Import(raw)
	if e != nil || len(d.Items) != 1 || d.Items[0].Commodity != "6109100010" || d.Items[0].Documents[0].Reference != "EXAMPLE-INV-1" {
		t.Fatal(d, e)
	}
	for _, c := range []struct{ old, new, rule string }{
		{"<NetMassKg>1", "<NetMassKg>3", "RBG196"},
		{"<Lrn>26", "<Lrn>A6", "RBG007"},
		{"<requestedProcedure>40", "<requestedProcedure>71", "RBG001"},
		{"<TotalPackages>1</TotalPackages>", "", "C0620"},
		{"<GoodsItemNo>1", "<GoodsItemNo>2", "R0007"},
		{"<InvoiceCurrency>EUR", "<InvoiceCurrency>EURO", "XSD"},
	} {
		ok := false
		for _, i := range a.Validate(strings.Replace(raw, c.old, c.new, 1)) {
			if i.Code == c.rule && i.Field != "" {
				ok = true
			}
		}
		if !ok {
			t.Errorf("missing %s", c.rule)
		}
	}
}
func TestResponse(t *testing.T) {
	res, e := New().Decode(example(t, "BG906A.xml"))
	if e != nil || res.Type != "BG906A" || len(res.Errors) != 1 || !strings.HasSuffix(res.Errors[0].Field, "NetMassKg") {
		t.Fatal(res, e)
	}
	for _, name := range []string{"BG426A", "BG428A", "BG429A", "BG460A"} {
		if _, e := schema(name); e != nil {
			t.Fatal(name, e)
		}
	}
	if _, e = New().Decode("<BG426A/>"); e == nil {
		t.Fatal("malformed registration accepted")
	}
}
func TestLRN(t *testing.T) {
	s := core.Store{Path: filepath.Join(t.TempDir(), "local.db")}
	seen := map[string]bool{}
	for range 4 {
		v, e := ReserveLRN(s, "999999999", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		if e != nil || !strings.HasPrefix(v, "260000999999999H0") || seen[v] {
			t.Fatal(v, e)
		}
		seen[v] = true
	}
}
func TestTariff(t *testing.T) {
	var in core.TariffInput
	json.Unmarshal([]byte(example(t, "tariff.json")), &in)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("commodity_code") != "6109100010" || q.Get("declaration_date") != "01/12/2026" || q.Get("certificates.0.certificate_id") != "Y900" {
			t.Error(q)
		}
		w.Write([]byte("<h2>Сума на налозите</h2><table><tr><td>1</td><td>B00</td><td>305</td><td>112.00</td><td>0.20</td><td>22.40&nbsp;EUR</td><td>-</td></tr></table><table><tr><td>Предупреждение:</td><td>Контрол (215-CR15)</td></tr></table>"))
	}))
	defer server.Close()
	a := New()
	a.endpoint = server.URL
	in.Certificates = []string{"Y900"}
	r, e := a.Preflight(context.Background(), in)
	if e != nil || len(r.Levies) != 1 || r.Levies[0].Amount != "22.40" || len(r.Warnings) != 1 {
		t.Fatal(r, e)
	}
	in.Certificates = []string{"personal data"}
	if _, e := query(in); e == nil {
		t.Fatal("allowed free text")
	}
	if _, e := parseTariff("<html>outage</html>"); e == nil {
		t.Fatal("unrecognised response accepted")
	}
	r, e = parseTariff("<table><tr><td>Грешка:</td><td>(109-VR9)</td></tr></table>")
	if e != nil || len(r.Errors) != 1 {
		t.Fatal(r, e)
	}
}
func TestStatusFiles(t *testing.T) {
	for _, kind := range []string{"BG426A", "BG429A", "BG460A"} {
		t.Run(kind, func(t *testing.T) {
			response, e := New().Decode(example(t, kind+".xml"))
			if e != nil || response.Type != kind || response.MRN != "26BGEXAMPLE0000001" {
				t.Fatal(response, e)
			}
		})
	}
}
func TestTariffProjection(t *testing.T) {
	raw := sampleXML(t)
	raw = strings.Replace(raw, "</GOODSSHIPMENT>", "<SupportingDocument><referenceNumber>PRIVATE-REF</referenceNumber><type>Y123</type><attachmentUID>PRIVATE-UID</attachmentUID></SupportingDocument></GOODSSHIPMENT>", 1)
	i, e := ItemParameters(raw, "2026-12-01", 0)
	if e != nil {
		t.Fatal(e)
	}
	q, e := query(i)
	if e != nil {
		t.Fatal(e)
	}
	for _, secret := range []string{"PRIVATE", "999999999", "EXAMPLE", "Example", "Street", "H000001"} {
		if strings.Contains(q.Encode(), secret) {
			t.Errorf("unexpected field in query: %s", secret)
		}
	}
	if q.Get("certificates.size") != "2" || q.Get("certificates.0.certificate_id") != "Y123" {
		t.Fatal(q)
	}
}
func TestDeclarativeChecks(t *testing.T) {
	raw := sampleXML(t)
	for _, c := range []struct{ old, new, rule string }{
		{"<ContainerInd>0</ContainerInd>", "", "CBG011"},
		{"<StatisticalValue>100", "<StatisticalValue>0", "RBG093"},
		{"<CountryOfOrigin>US</CountryOfOrigin>", "", "C0919"},
		{"<type>N380</type>", "<type>L100</type>", "SWV003"},
		{"<InvDest>2", "<InvDest>1", "RBG111"},
		{"<ModeOfTransAtBorder>3", "<ModeOfTransAtBorder>2", "C0931"},
	} {
		found := false
		for _, i := range New().Validate(strings.Replace(raw, c.old, c.new, 1)) {
			if i.Code == c.rule && i.Field != "" {
				found = true
			}
		}
		if !found {
			t.Error(c.rule)
		}
	}
}
