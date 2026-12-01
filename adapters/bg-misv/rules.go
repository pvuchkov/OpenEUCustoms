package misv

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jacoelho/xsd/xsderrors"

	"openeucustoms/core"
)

var portalLRN = regexp.MustCompile(`^[0-9]{15}H[09][0-9]{5}$`)

func in(s, choices string) bool { return slices.Contains(strings.Fields(choices), s) }
func number(s string) *big.Rat {
	n, _ := new(big.Rat).SetString(strings.Trim(s, " \t\n\r"))
	if n == nil {
		return new(big.Rat)
	}
	return n
}

func mapCoreField(field string) string {
	switch field {
	case "Office":
		return "LODGINGOFFICE/CustOfficeCode"
	case "Currency":
		return "DECHEA/InvoiceCurrency"
	case "Declarant.EORI":
		return "DECLARANT/TIN"
	case "Importer.Name":
		return "GOODSSHIPMENT/IMPORTER/Name"
	case "Items":
		return "GOODSSHIPMENT"
	}
	if rest, ok := strings.CutPrefix(field, "Items["); ok {
		if idxStr, tail, ok := strings.Cut(rest, "]."); ok {
			if idx, err := strconv.Atoi(idxStr); err == nil {
				p := fmt.Sprintf("GOODSSHIPMENT/GOODITEM[%d]/", idx+1)
				switch tail {
				case "Description":
					return p + "Commodity/descriptionOfGoods"
				case "Gross":
					return p + "Commodity/GOODSMEASURE/GrossMassKg"
				case "Commodity":
					return p + "Commodity/CommodityCode"
				}
			}
		}
	}
	return field
}

func (a *Adapter) Validate(raw string) []core.Issue {
	issues := []core.Issue{}
	add := func(code, field string) { issues = append(issues, core.Issue{Code: code, Field: field}) }
	engine, e := schema("BG415A")
	if e != nil {
		return []core.Issue{{Code: "schema", Detail: e.Error()}}
	}
	if len(raw) > 16<<20 {
		return []core.Issue{{Code: "size"}}
	}
	if e = engine.Validate(strings.NewReader(raw)); e != nil {
		for _, err := range xsderrors.Flatten(e) {
			field := "XML"
			var x *xsderrors.Error
			if errors.As(err, &x) {
				field = x.Path()
			}
			issues = append(issues, core.Issue{Code: "XSD", Field: field, Detail: err.Error()})
		}
		return issues
	}
	d, e := a.Import(raw)
	if e != nil {
		return []core.Issue{{Code: "dataset", Field: "DECHEA/DeclarationCode", Detail: e.Error()}}
	}
	for _, issue := range core.Validate(d) {
		issue.Field = mapCoreField(issue.Field)
		issues = append(issues, issue)
	}
	r, _ := tree(raw)
	h := r.SelectElement("DECHEA")
	s := r.SelectElement("GOODSSHIPMENT")
	if !portalLRN.MatchString(d.LRN) {
		add("RBG007", "DECHEA/Lrn")
	}
	if !in(d.Type, "IM CO") {
		add("RBG033", "DECHEA/DeclarationType")
	}
	if !in(d.AdditionalType, "A D X Y Z U V") {
		add("RBG002", "DECHEA/AddDeclarationType")
	}
	if in(d.AdditionalType, "X Y Z U V") {
		add("RBG101", "DECHEA/AddDeclarationType")
	}
	for _, pair := range []struct{ field, expected string }{{"MessageType", "BG415A"}, {"Sender", "TRA.APP"}, {"Recipient", "MISV.BG"}, {"IntConRef", val(r, "MessageId")}} {
		if val(r, pair.field) != pair.expected {
			issues = append(issues, core.Issue{Code: "envelope", Field: pair.field, Detail: pair.expected})
		}
	}
	if val(r, "RecipientCode") != d.Office {
		add("RBG095", "RecipientCode")
	}
	expectedSender := d.Declarant.EORI
	if rep := val(r, "REPRESENTATIVE/TIN"); rep != "" {
		expectedSender = rep
	}
	if val(r, "SenderCode") != expectedSender {
		add("sender", "SenderCode")
	}
	location := s.FindElement("CONSIGNMENT/LocationOfGoods")
	if (d.AdditionalType == "D") == (location != nil) {
		add("RBG037", "GOODSSHIPMENT/CONSIGNMENT/LocationOfGoods")
	}
	mass, invoice := new(big.Rat), new(big.Rat)
	special := usesFirstItemTotals(d.Items)
	items := s.SelectElements("GOODITEM")
	if h.SelectElement("TotalPackages") == nil {
		add("C0620", "DECHEA/TotalPackages")
	} else {
		packs := new(big.Rat)
		packItems := items
		if special && val(h, "CompensatingProduct") == "1" && len(items) > 0 {
			packItems = items[:1]
		}
		for _, item := range packItems {
			for _, pk := range item.SelectElements("PACKAGING") {
				if v := val(pk, "NumberOfPackages"); v != "" {
					packs.Add(packs, number(v))
				} else {
					packs.Add(packs, big.NewRat(1, 1))
				}
			}
		}
		if packs.Cmp(number(val(h, "TotalPackages"))) != 0 {
			code := "RBG064"
			if h.SelectElement("CompensatingProduct") != nil {
				code = "RBG036"
			}
			add(code, "DECHEA/TotalPackages")
		}
	}
	for index, i := range d.Items {
		n := items[index]
		p := fmt.Sprintf("GOODSSHIPMENT/GOODITEM[%d]/", index+1)
		if !in(i.Requested, "01 07 40 42 43 44 45 46 48 61 63 68") {
			add("RBG001", p+"Procedure/requestedProcedure")
		}
		if i.Requested != d.Items[0].Requested {
			add("RBG042", p+"Procedure/requestedProcedure")
		}
		if val(n, "GoodsItemNo") != strconv.Itoa(index+1) {
			add("R0007", p+"GoodsItemNo")
		}
		if i.Gross != "" && number(i.Gross).Sign() <= 0 {
			add("RBG198", p+"Commodity/GOODSMEASURE/GrossMassKg")
		}
		if i.Net != "" && number(i.Net).Sign() <= 0 {
			add("RBG198", p+"Commodity/GOODSMEASURE/NetMassKg")
		}
		if number(i.Net).Cmp(number(i.Gross)) > 0 {
			add("RBG196", p+"Commodity/GOODSMEASURE/NetMassKg")
		}
		if n.SelectElement("ORIGIN") == nil {
			add("C0710", p+"ORIGIN")
		}
		if i.Value == "" {
			add("C0710", p+"Commodity/INVOICELINE")
		}
		if i.Valuation == "" && !slices.Contains(i.Additional, "F15") {
			add("RBG084", p+"CUSTOMSVALUATION")
		}
		if i.Valuation == "1" && n.FindElement("SupportingDocument[type='N380']") == nil && s.FindElement("SupportingDocument[type='N380']") == nil {
			add("RBG009", p+"SupportingDocument")
		}
		if i.InvoiceDestination == "1" {
			ba, ff := new(big.Rat), new(big.Rat)
			var hasBA, hasFF bool
			for _, cost := range i.Adjustments {
				switch cost.Code {
				case "BA":
					hasBA = true
					ba.Add(ba, number(cost.Amount))
				case "FF":
					hasFF = true
					ff.Add(ff, number(cost.Amount))
				}
			}
			if !hasBA || !hasFF || ff.Cmp(ba) > 0 {
				add("RBG111", p+"CUSTOMSVALUATION/AdditionsAndDeductions")
			}
		}
		dest := n.SelectElement("DESTINATION") != nil
		global := s.SelectElement("DESTINATION") != nil
		if !dest && !global {
			add("RBG108", p+"DESTINATION")
		}
		if dest && global {
			add("CBG017", p+"DESTINATION")
		}
		mass.Add(mass, number(i.Gross))
		invoice.Add(invoice, number(i.Value))
	}
	if special {
		mass = number(d.Items[0].Gross)
		invoice = number(d.Items[0].Value)
	}
	if mass.Cmp(number(val(h, "TotalGrossMassKg"))) != 0 {
		add("RBG022", "DECHEA/TotalGrossMassKg")
	}
	if v := val(h, "TotalAmountInvoiced"); v != "" {
		if number(v).Sign() <= 0 {
			add("RBG057", "DECHEA/TotalAmountInvoiced")
		}
		if invoice.Cmp(number(v)) != 0 {
			add("RBG021", "DECHEA/TotalAmountInvoiced")
		}
	}
	if special && val(h, "CompensatingProduct") == "1" {
		if len(items) < 2 {
			add("RBG024", "GOODSSHIPMENT/GOODITEM")
		}
	} else if val(h, "TotalNumberOfItems") != strconv.Itoa(len(items)) {
		add("RBG024", "DECHEA/TotalNumberOfItems")
	}
	more, err := evaluate(raw)
	if err != nil {
		return append(issues, core.Issue{Code: "rules", Field: "XML", Detail: err.Error()})
	}
	return append(issues, more...)
}
