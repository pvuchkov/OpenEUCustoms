package misv

import (
	"openeucustoms/core"
	"strings"
	"testing"
	"time"
)

func TestResponseHeaderMatchesDocument(t *testing.T) {
	raw := strings.Replace(example(t, "BG426A.xml"), "<MessageType>BG426A", "<MessageType>BG429A", 1)
	if _, err := New().Decode(raw); err == nil {
		t.Fatal("contradictory status accepted")
	}
}
func TestReissueKeepsDocumentNodes(t *testing.T) {
	raw := strings.Replace(sampleXML(t), "<BG415A>", "<!-- before -->\n<BG415A>", 1) + "\n<!-- after -->"
	out, err := Reissue(raw, "260000999999999H000002", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"<?xml", "<!-- before -->", "<!-- after -->", "260000999999999H000002"} {
		if !strings.Contains(out, marker) {
			t.Errorf("lost %s", marker)
		}
	}
}
func TestDecimalInputs(t *testing.T) {
	for _, s := range []string{"1/2", "1e2", "0xff", "1_000"} {
		if _, err := total([]string{s}, 2); err == nil {
			t.Errorf("accepted non-XML decimal %s", s)
		}
	}
	if got, e := total([]string{" 008.25 ", "00010", "-.25"}, 2); e != nil || got != "18.00" {
		t.Errorf("decimal sum %q, %v", got, e)
	}
}
func TestCompensatingProductTotals(t *testing.T) {
	a := New()
	d, e := a.Import(sampleXML(t))
	if e != nil {
		t.Fatal(e)
	}
	for _, code := range []string{"F44", "F07", "000"} {
		t.Run(code, func(t *testing.T) {
			m := d
			m.Items = append([]core.Item{}, d.Items[0], d.Items[0])
			m.Items[1].Additional = []string{code}
			m.Items[1].Value = "25.50"
			m.Items[1].Gross = "1.25"
			raw, e := a.Generate(m, time.Now())
			if e != nil {
				t.Fatal(e)
			}
			if issues := a.Validate(raw); len(issues) != 0 {
				t.Fatal(issues)
			}
			if code != "000" && (!strings.Contains(raw, "<TotalAmountInvoiced>100.00<") || !strings.Contains(raw, "<TotalGrossMassKg>2.000000<")) {
				t.Fatal("expected first item totals")
			}
		})
	}
}
func TestCompensatingProductNeedsTwoItems(t *testing.T) {
	raw := strings.Replace(sampleXML(t), "</DECHEA>", "<CompensatingProduct>1</CompensatingProduct></DECHEA>", 1)
	raw = strings.Replace(raw, "<additionalProcedure>000", "<additionalProcedure>F44", 1)
	for _, i := range New().Validate(raw) {
		if i.Code == "RBG024" {
			return
		}
	}
	t.Fatal("missing RBG024 on single compensating item")
}
