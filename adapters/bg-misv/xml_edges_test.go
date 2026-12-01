package misv

import (
	"openeucustoms/core"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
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

func hasIssue(issues []core.Issue, code string) bool {
	for _, i := range issues {
		if i.Code == code {
			return true
		}
	}
	return false
}

func TestXPathPredicatesAndRBG111(t *testing.T) {
	a := New()
	base := sampleXML(t)

	for name, tc := range map[string]struct {
		xml  string
		rule string
		want bool
	}{
		"RBG047 req 61 missing prev": {
			xml:  strings.Replace(base, "<requestedProcedure>40</requestedProcedure>", "<requestedProcedure>61</requestedProcedure>", 1),
			rule: "RBG047",
			want: true,
		},
		"RBG047 req 40 with prev": {
			xml:  strings.Replace(base, "</StatisticalValue>", "</StatisticalValue><StatisticalValuePrev>50</StatisticalValuePrev>", 1),
			rule: "RBG047",
			want: true,
		},
		"RBG047 req 61 with prev valid": {
			xml: strings.Replace(
				strings.Replace(base, "<requestedProcedure>40</requestedProcedure>", "<requestedProcedure>61</requestedProcedure>", 1),
				"</StatisticalValue>", "</StatisticalValue><StatisticalValuePrev>50</StatisticalValuePrev>", 1),
			rule: "RBG047",
			want: false,
		},
		"C0699 pref 200 missing pref origin": {
			xml:  strings.Replace(base, "<Preference>100</Preference>", "<Preference>200</Preference>", 1),
			rule: "C0699",
			want: true,
		},
		"C0699 pref 100 with pref origin": {
			xml:  strings.Replace(base, "</CountryOfOrigin>", "</CountryOfOrigin><CountryOfPrefOrigin>US</CountryOfPrefOrigin>", 1),
			rule: "C0699",
			want: true,
		},
		"C0699 pref 200 with pref origin valid": {
			xml: strings.Replace(
				strings.Replace(base, "<Preference>100</Preference>", "<Preference>200</Preference>", 1),
				"</CountryOfOrigin>", "</CountryOfOrigin><CountryOfPrefOrigin>US</CountryOfPrefOrigin>", 1),
			rule: "C0699",
			want: false,
		},
		"C0298 quantity without unit": {
			xml:  strings.Replace(base, "<type>N380</type>", "<type>N380</type><quantity>5</quantity>", 1),
			rule: "C0298",
			want: true,
		},
		"C0298 unit without quantity": {
			xml:  strings.Replace(base, "<type>N380</type>", "<type>N380</type><measurementUnitAndQualifier>KGM</measurementUnitAndQualifier>", 1),
			rule: "C0298",
			want: true,
		},
		"C0298 both present valid": {
			xml:  strings.Replace(base, "<type>N380</type>", "<type>N380</type><measurementUnitAndQualifier>KGM</measurementUnitAndQualifier><quantity>5</quantity>", 1),
			rule: "C0298",
			want: false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			issues := a.Validate(tc.xml)
			if got := hasIssue(issues, tc.rule); got != tc.want {
				t.Fatalf("rule %s: got=%v want=%v issues=%+v", tc.rule, got, tc.want, issues)
			}
		})
	}

	d, err := a.Import(base)
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		ba, ff string
		want   bool
	}{
		"FF greater than BA":    {ba: "2", ff: "10", want: true},
		"FF slightly greater":   {ba: "10.50", ff: "10.51", want: true},
		"FF equal to BA valid":  {ba: "10.50", ff: "10.50", want: false},
		"FF less than BA valid": {ba: "10", ff: "2", want: false},
	} {
		t.Run("RBG111 "+name, func(t *testing.T) {
			m := d
			m.Items = append([]core.Item{}, d.Items...)
			m.Items[0].InvoiceDestination = "1"
			m.Items[0].Adjustments = []core.Adjustment{
				{Code: "BA", Amount: tc.ba},
				{Code: "FF", Amount: tc.ff},
			}
			raw, err := a.Generate(m, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			issues := a.Validate(raw)
			if got := hasIssue(issues, "RBG111"); got != tc.want {
				t.Fatalf("RBG111: got=%v want=%v issues=%+v", got, tc.want, issues)
			}
		})
	}
}

func TestInvoicePackagesAndRepresentativeSender(t *testing.T) {
	a := New()
	base := sampleXML(t)
	d, err := a.Import(base)
	if err != nil {
		t.Fatal(err)
	}

	// Negative item price and total invoice must trigger RBG057.
	neg := d
	neg.Items = append([]core.Item{}, d.Items...)
	neg.Items[0].Value = "-50.00"
	rawNeg, err := a.Generate(neg, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if issues := a.Validate(rawNeg); !hasIssue(issues, "RBG057") {
		t.Fatalf("expected RBG057 on negative invoice, got %+v", issues)
	}

	// RBG057 constrains TotalAmountInvoiced only: a free item is valid when the total is positive.
	free := d
	free.Items = []core.Item{d.Items[0], d.Items[0]}
	free.Items[1].Value = "0"
	rawFree, err := a.Generate(free, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if issues := a.Validate(rawFree); hasIssue(issues, "RBG057") {
		t.Fatalf("zero item price with a positive total must not trigger RBG057, got %+v", issues)
	}

	// Bulk goods without NumberOfPackages count as 1 in TotalPackages.
	bulk := d
	bulk.Items = append([]core.Item{}, d.Items...)
	bulk.Items[0].PackageType = "VQ"
	bulk.Items[0].Packages = ""
	rawBulk, err := a.Generate(bulk, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if issues := a.Validate(rawBulk); len(issues) != 0 {
		t.Fatalf("expected valid bulk packaging, got %+v", issues)
	}

	// Mismatched TotalPackages must trigger RBG064.
	badPacks := strings.Replace(base, "<TotalPackages>1</TotalPackages>", "<TotalPackages>9</TotalPackages>", 1)
	if issues := a.Validate(badPacks); !hasIssue(issues, "RBG064") {
		t.Fatalf("expected RBG064 on wrong TotalPackages, got %+v", issues)
	}

	// Direct representative requires SenderCode == REPRESENTATIVE/TIN.
	directRepBad := strings.Replace(base, "<BORTRANSMEANS>", "<REPRESENTATIVE><TIN>BG111111111</TIN><StatusCode>2</StatusCode></REPRESENTATIVE><BORTRANSMEANS>", 1)
	if issues := a.Validate(directRepBad); !hasIssue(issues, "sender") {
		t.Fatalf("expected sender issue when SenderCode != REPRESENTATIVE/TIN, got %+v", issues)
	}
	directRepOK := strings.Replace(directRepBad, "<SenderCode>BG999999999</SenderCode>", "<SenderCode>BG111111111</SenderCode>", 1)
	if issues := a.Validate(directRepOK); len(issues) != 0 {
		t.Fatalf("expected valid direct representation, got %+v", issues)
	}
}

func TestNonASCIICommodityAndMappedCoreField(t *testing.T) {
	a := New()
	d, err := a.Import(sampleXML(t))
	if err != nil {
		t.Fatal(err)
	}
	d.Items[0].Commodity = "1облекло"
	raw, err := a.Generate(d, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !utf8.ValidString(raw) {
		t.Fatalf("generated invalid UTF-8 XML: %q", raw)
	}
	// Verify non-numeric 10-char commodity maps core.Validate field to XML path.
	d.Items[0].Commodity = "61091000AB"
	rawAlpha, err := a.Generate(d, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range a.Validate(rawAlpha) {
		if i.Code == "commodity" && i.Field == "GOODSSHIPMENT/GOODITEM[1]/Commodity/CommodityCode" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected XML field path for commodity error, got %+v", a.Validate(rawAlpha))
	}
}
