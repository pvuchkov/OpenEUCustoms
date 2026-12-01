package misv

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/beevik/etree"

	"openeucustoms/core"
)

func party(e *etree.Element, k string, p core.Party) {
	n := e.CreateElement(k)
	optional(n, "Name", p.Name)
	optional(n, "TIN", p.EORI)
	if p.Address != (core.Address{}) {
		a := n.CreateElement("ADDRESS")
		put(a, "City", p.Address.City)
		put(a, "Country", p.Address.Country)
		put(a, "StreetAndNumber", p.Address.Street)
		optional(a, "Postcode", p.Address.Postcode)
	}
}
func readParty(r *etree.Element, k string) core.Party {
	n := r.FindElement(k)
	return core.Party{
		EORI: val(n, "TIN"),
		Name: val(n, "Name"),
		Address: core.Address{
			City:     val(n, "ADDRESS/City"),
			Country:  val(n, "ADDRESS/Country"),
			Street:   val(n, "ADDRESS/StreetAndNumber"),
			Postcode: val(n, "ADDRESS/Postcode"),
		},
	}
}

var xmlDecimal = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)$`)

func usesFirstItemTotals(items []core.Item) bool {
	for _, item := range items {
		if slices.Contains(item.Additional, "F44") || slices.Contains(item.Additional, "F07") {
			return true
		}
	}
	return false
}

func total(values []string, scale int) (string, error) {
	sum := new(big.Rat)
	for _, v := range values {
		if v == "" {
			continue
		}
		v = strings.Trim(v, " \t\n\r")
		if !xmlDecimal.MatchString(v) {
			return "", fmt.Errorf("invalid decimal %q", v)
		}
		n, _ := new(big.Rat).SetString(v)
		sum.Add(sum, n)
	}
	return sum.FloatString(scale), nil
}
func (*Adapter) Generate(d core.Declaration, t time.Time) (string, error) {
	if d.Dataset != "H1" {
		return "", fmt.Errorf("unsupported dataset %q", d.Dataset)
	}
	doc := etree.NewDocument()
	doc.CreateProcInst("xml", `version="1.0" encoding="UTF-8"`)
	r := doc.CreateElement("BG415A")
	id := strings.ToUpper(core.NewID()[:14])
	put(r, "Sender", "TRA.APP")
	put(r, "SenderCode", d.Declarant.EORI)
	put(r, "Recipient", "MISV.BG")
	put(r, "RecipientCode", d.Office)
	put(r, "preparationDateAndTime", t.Format("2006-01-02T15:04:05"))
	put(r, "IntConRef", id)
	put(r, "MessageId", id)
	put(r, "MessageType", r.Tag)
	h := r.CreateElement("DECHEA")
	put(h, "DeclarationCode", d.Dataset)
	put(h, "Lrn", d.LRN)
	put(h, "DeclarationType", d.Type)
	put(h, "AddDeclarationType", d.AdditionalType)
	var prices, masses, packages []string
	firstOnly := usesFirstItemTotals(d.Items)
	for index, i := range d.Items {
		if bulkPackage(i.PackageType) {
			packages = append(packages, "1")
		} else {
			packages = append(packages, i.Packages)
		}
		if firstOnly && index > 0 {
			continue
		}
		if i.Value != "" {
			prices = append(prices, i.Value)
		}
		masses = append(masses, i.Gross)
	}
	price, e := total(prices, 2)
	if e != nil {
		return "", e
	}
	mass, e := total(masses, 6)
	if e != nil {
		return "", e
	}
	packs, e := total(packages, 0)
	if e != nil {
		return "", e
	}
	if len(prices) > 0 {
		put(h, "TotalAmountInvoiced", price)
	}
	put(h, "InvoiceCurrency", d.Currency)
	put(h, "TotalGrossMassKg", mass)
	put(h, "TotalNumberOfItems", strconv.Itoa(len(d.Items)))
	put(h, "TotalPackages", packs)
	if d.TransportMode != "" || d.TransportCountry != "" {
		m := r.CreateElement("BORTRANSMEANS")
		optional(m, "NatOfMeansOfTransCrosBorder", d.TransportCountry)
		optional(m, "ModeOfTransAtBorder", d.TransportMode)
	}
	put(r.CreateElement("DECLARANT"), "TIN", d.Declarant.EORI)
	if d.Exporter != (core.Party{}) {
		party(r, "EXPORTER", d.Exporter)
	}
	s := r.CreateElement("GOODSSHIPMENT")
	optional(s, "NatureOfTransaction", d.Nature)
	if d.LocationOffice != "" || d.Container != "" {
		con := s.CreateElement("CONSIGNMENT")
		optional(con, "ContainerInd", d.Container)
		if d.LocationOffice != "" {
			loc := con.CreateElement("LocationOfGoods")
			put(loc, "typeOfLocation", "A")
			put(loc, "qualifierOfIdentification", "V")
			put(loc, "customsOffice", d.LocationOffice)
		}
	}
	nested(s, "DESTINATION", "DestinationCountryCode", d.Destination)
	nested(s, "EXPORTCOUNTRY", "CountryOfDispatch", d.Dispatch)
	for index, i := range d.Items {
		n := s.CreateElement("GOODITEM")
		put(n, "GoodsItemNo", strconv.Itoa(index+1))
		optional(n, "StatisticalValue", i.StatisticalValue)
		c := n.CreateElement("Commodity")
		put(c, "descriptionOfGoods", i.Description)
		cc := c.CreateElement("CommodityCode")
		code := []rune(i.Commodity)
		hs := min(6, len(code))
		cn := min(8, len(code))
		put(cc, "harmonizedSystemSubheadingCode", string(code[:hs]))
		put(cc, "combinedNomenclatureCode", string(code[hs:cn]))
		put(cc, "taricCode", string(code[cn:]))
		for _, v := range i.EUCodes {
			nested(cc, "ADDTARICCODE", "TaricAddCode", v)
		}
		for _, v := range i.NationalCodes {
			nested(cc, "ADDCOMMODITYCODE", "NationalCode", v)
		}
		if i.Preference != "" || i.Quota != "" {
			duty := c.CreateElement("DUTYTAXFEE")
			optional(duty, "Preference", i.Preference)
			optional(duty, "QuotaOrderNo", i.Quota)
		}
		m := c.CreateElement("GOODSMEASURE")
		put(m, "GrossMassKg", i.Gross)
		optional(m, "NetMassKg", i.Net)
		optional(m, "SupplementaryUnits", i.Quantity)
		if i.Value != "" {
			il := c.CreateElement("INVOICELINE")
			put(il, "ItemPrice", i.Value)
			put(il, "InvDest", i.InvoiceDestination)
		}
		if i.Valuation != "" || len(i.Adjustments) > 0 {
			v := n.CreateElement("CUSTOMSVALUATION")
			put(v, "ValuationMethod", i.Valuation)
			for _, cost := range i.Adjustments {
				a := v.CreateElement("AdditionsAndDeductions")
				put(a, "code", cost.Code)
				put(a, "amount", cost.Amount)
			}
		}
		p := n.CreateElement("Procedure")
		put(p, "requestedProcedure", i.Requested)
		put(p, "previousProcedure", i.Previous)
		for _, v := range i.Additional {
			nested(p, "AdditionalProcedure", "additionalProcedure", v)
		}
		if i.Origin != "" || i.PreferentialOrigin != "" {
			origin := n.CreateElement("ORIGIN")
			optional(origin, "CountryOfOrigin", i.Origin)
			optional(origin, "CountryOfPrefOrigin", i.PreferentialOrigin)
		}
		pack := n.CreateElement("PACKAGING")
		optional(pack, "ShippingMarks", i.Marks)
		optional(pack, "NumberOfPackages", i.Packages)
		put(pack, "TypeOfPackages", i.PackageType)
		for _, d := range i.Documents {
			sd := n.CreateElement("SupportingDocument")
			put(sd, "referenceNumber", d.Reference)
			put(sd, "type", d.Type)
			optional(sd, "attachmentUID", d.AttachmentID)
		}
		for _, v := range i.References {
			nested(n, "AdditionalReference", "type", v)
		}
	}
	party(s, "IMPORTER", d.Importer)
	if d.Incoterm != "" || d.DeliveryCountry != "" || d.DeliveryLocation != "" {
		dt := s.CreateElement("DeliveryTerms")
		put(dt, "incotermCode", d.Incoterm)
		optional(dt, "country", d.DeliveryCountry)
		optional(dt, "location", d.DeliveryLocation)
	}
	if d.PreviousType != "" || d.PreviousReference != "" {
		p := s.CreateElement("PreviousDocument")
		put(p, "referenceNumber", d.PreviousReference)
		put(p, "type", d.PreviousType)
	}
	put(r.CreateElement("LODGINGOFFICE"), "CustOfficeCode", d.Office)
	doc.Indent(2)
	return doc.WriteToString()
}
func (*Adapter) Import(raw string) (core.Declaration, error) {
	r, e := tree(raw)
	if e != nil {
		return core.Declaration{}, e
	}
	if r.Tag != "BG415A" || val(r, "DECHEA/DeclarationCode") != "H1" {
		return core.Declaration{}, fmt.Errorf("expected BG415A H1")
	}
	h := r.SelectElement("DECHEA")
	s := r.SelectElement("GOODSSHIPMENT")
	if s == nil {
		return core.Declaration{}, fmt.Errorf("missing GOODSSHIPMENT")
	}
	d := core.Declaration{
		Dataset:           "H1",
		Type:              val(h, "DeclarationType"),
		AdditionalType:    val(h, "AddDeclarationType"),
		LRN:               val(h, "Lrn"),
		Office:            val(r, "LODGINGOFFICE/CustOfficeCode"),
		Currency:          val(h, "InvoiceCurrency"),
		Declarant:         readParty(r, "DECLARANT"),
		Exporter:          readParty(r, "EXPORTER"),
		Importer:          readParty(s, "IMPORTER"),
		Dispatch:          val(s, "EXPORTCOUNTRY/CountryOfDispatch"),
		Destination:       val(s, "DESTINATION/DestinationCountryCode"),
		LocationOffice:    val(s, "CONSIGNMENT/LocationOfGoods/customsOffice"),
		PreviousType:      val(s, "PreviousDocument/type"),
		PreviousReference: val(s, "PreviousDocument/referenceNumber"),
	}
	d.TransportMode = val(r, "BORTRANSMEANS/ModeOfTransAtBorder")
	d.TransportCountry = val(r, "BORTRANSMEANS/NatOfMeansOfTransCrosBorder")
	d.Container = val(s, "CONSIGNMENT/ContainerInd")
	d.Nature = val(s, "NatureOfTransaction")
	d.Incoterm = val(s, "DeliveryTerms/incotermCode")
	d.DeliveryCountry = val(s, "DeliveryTerms/country")
	d.DeliveryLocation = val(s, "DeliveryTerms/location")
	for _, n := range s.SelectElements("GOODITEM") {
		c := n.SelectElement("Commodity")
		m := n.FindElement("Commodity/GOODSMEASURE")
		cc := n.FindElement("Commodity/CommodityCode")
		i := core.Item{
			Description:        val(c, "descriptionOfGoods"),
			Commodity:          val(cc, "harmonizedSystemSubheadingCode") + val(cc, "combinedNomenclatureCode") + val(cc, "taricCode"),
			Preference:         val(c, "DUTYTAXFEE/Preference"),
			Gross:              val(m, "GrossMassKg"),
			Net:                val(m, "NetMassKg"),
			Quantity:           val(m, "SupplementaryUnits"),
			Value:              val(c, "INVOICELINE/ItemPrice"),
			InvoiceDestination: val(c, "INVOICELINE/InvDest"),
			Valuation:          val(n, "CUSTOMSVALUATION/ValuationMethod"),
			Requested:          val(n, "Procedure/requestedProcedure"),
			Previous:           val(n, "Procedure/previousProcedure"),
			Additional:         list(n, "Procedure/AdditionalProcedure/additionalProcedure"),
			Origin:             val(n, "ORIGIN/CountryOfOrigin"),
			PackageType:        val(n, "PACKAGING/TypeOfPackages"),
			Packages:           val(n, "PACKAGING/NumberOfPackages"),
			Marks:              val(n, "PACKAGING/ShippingMarks"),
			EUCodes:            list(n, "Commodity/CommodityCode/ADDTARICCODE/TaricAddCode"),
			NationalCodes:      list(n, "Commodity/CommodityCode/ADDCOMMODITYCODE/NationalCode"),
			References:         list(n, "AdditionalReference/type"),
		}
		i.StatisticalValue = val(n, "StatisticalValue")
		i.PreferentialOrigin = val(n, "ORIGIN/CountryOfPrefOrigin")
		i.Quota = val(c, "DUTYTAXFEE/QuotaOrderNo")
		for _, cost := range n.FindElements("CUSTOMSVALUATION/AdditionsAndDeductions") {
			i.Adjustments = append(i.Adjustments, core.Adjustment{Code: val(cost, "code"), Amount: val(cost, "amount")})
		}
		for _, sd := range n.SelectElements("SupportingDocument") {
			i.Documents = append(i.Documents, core.Document{Type: val(sd, "type"), Reference: val(sd, "referenceNumber"), AttachmentID: val(sd, "attachmentUID")})
		}
		d.Items = append(d.Items, i)
	}
	return d, nil
}
