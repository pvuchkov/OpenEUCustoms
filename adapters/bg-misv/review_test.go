package misv

import (
	"strings"
	"testing"
	"time"

	"openeucustoms/core"
)

func TestH1PackageCounts(t *testing.T) {
	a := New()
	d, err := a.Import(sampleXML(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ name, kind, count, total, issue string }{
		{"cartons need a count", "CT", "", "0", "C0060"},
		{"unpacked goods need a count", "NE", "", "0", "C0060"},
		{"bulk gas counts as one", "VG", "", "1", ""},
		{"bulk entry forbids a count", "VL", "5", "1", "RBG017"},
	} {
		t.Run(test.name, func(t *testing.T) {
			d.Items[0].PackageType = test.kind
			d.Items[0].Packages = test.count
			raw, err := a.Generate(d, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(raw, "<TotalPackages>"+test.total+"</TotalPackages>") {
				t.Error("wrong header package count")
			}
			issues := a.Validate(raw)
			if test.issue == "" && len(issues) > 0 || test.issue != "" && !hasIssue(issues, test.issue) {
				t.Fatalf("expected %q, got %+v", test.issue, issues)
			}
		})
	}
}

func TestH1SharedPackages(t *testing.T) {
	a := New()
	d, err := a.Import(sampleXML(t))
	if err != nil {
		t.Fatal(err)
	}
	first := d.Items[0]
	for _, test := range []struct {
		name        string
		marks, kind string
		valid       bool
	}{
		{"same marks and kind", first.Marks, first.PackageType, true},
		{"different marks", "EXAMPLE-OTHER", first.PackageType, false},
		{"different kind", first.Marks, "BX", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			d.Items = []core.Item{first, first}
			d.Items[0].Packages = "00"
			d.Items[1].Marks = test.marks
			d.Items[1].PackageType = test.kind
			raw, err := a.Generate(d, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			issues := a.Validate(raw)
			if hasIssue(issues, "TRBG001") == test.valid {
				t.Fatalf("issues %+v", issues)
			}
		})
	}
}

func TestH1InvoiceNeedsReference(t *testing.T) {
	raw := strings.Replace(sampleXML(t), "<referenceNumber>EXAMPLE-INV-1</referenceNumber>", "<referenceNumber>   </referenceNumber>", 1)
	if issues := New().Validate(raw); !hasIssue(issues, "RBG009") {
		t.Fatalf("empty invoice reference passed: %+v", issues)
	}
	raw = strings.Replace(raw, "</GOODSSHIPMENT>", "<SupportingDocument><referenceNumber>EXAMPLE-SHIP</referenceNumber><type>N380</type></SupportingDocument></GOODSSHIPMENT>", 1)
	if issues := New().Validate(raw); len(issues) > 0 {
		t.Fatalf("valid shipment invoice rejected: %+v", issues)
	}
}
