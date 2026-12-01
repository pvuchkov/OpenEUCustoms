// Package core contains the country-neutral import model and adapter contracts.
package core

import (
	"context"
	"fmt"
	"regexp"
	"time"
)

type Address struct{ City, Country, Street, Postcode string }
type Party struct {
	EORI, Name string
	Address    Address
}
type Document struct{ Type, Reference, AttachmentID string }
type Adjustment struct{ Code, Amount string }
type Item struct {
	Adjustments                                                             []Adjustment
	StatisticalValue, PreferentialOrigin, Quota                             string
	InvoiceDestination, Valuation                                           string
	References                                                              []string
	Description, Commodity, Origin, Gross, Net, Value, Quantity, Preference string
	Requested, Previous, PackageType, Packages, Marks                       string
	Additional, EUCodes, NationalCodes                                      []string
	Documents                                                               []Document
}
type Declaration struct {
	TransportMode, TransportCountry, Container, Incoterm, DeliveryCountry, DeliveryLocation, Nature string
	Dataset, Type, AdditionalType, LRN, Office, Currency                                            string
	Dispatch, Destination, LocationOffice, PreviousType, PreviousReference                          string
	Declarant, Importer, Exporter                                                                   Party
	Items                                                                                           []Item
}
type Draft struct {
	Expert                              bool
	ID, Name, Adapter, OperatorID, Date string
	Declaration                         Declaration
	// Original XML is authoritative in expert mode, including unmodelled national sections.
	XML string
}
type Profile struct {
	ID, Name, OperatorID string
	Party                Party
}
type Issue struct{ Code, Field, Detail string }
type Response struct {
	Type, LRN, MRN string
	Errors         []Issue
}
type Supplement struct{ Unit, Quantity string }
type TariffInput struct {
	Supplements                                                                           []Supplement
	Adjustments                                                                           []Adjustment
	PreferentialOrigin, Quota                                                             string
	InvoiceDestination                                                                    string
	Date, Commodity, Origin, Procedure, Preference, Gross, Net, Value, Currency, Quantity string
	Additional, EUCodes, NationalCodes, Certificates                                      []string
}
type Levy struct{ Type, Basis, Rate, Amount, Currency string }
type TariffResult struct {
	Levies           []Levy
	Errors, Warnings []string
}
type CountryAdapter interface {
	ID() string
	Generate(Declaration, time.Time) (string, error)
	Import(string) (Declaration, error)
	Validate(string) []Issue
	Decode(string) (Response, error)
	Preflight(context.Context, TariffInput) (TariffResult, error)
	Codes(string, string) map[string]string
}

// Transport is a future boundary for remote submission, independent of file export.
type Transport interface {
	Send(context.Context, []byte) (string, error)
	Receive(context.Context, string) ([]byte, error)
}

func Scenario(name string) (Declaration, error) {
	item := Item{Additional: []string{}, Documents: []Document{}, EUCodes: []string{}, NationalCodes: []string{}}
	d := Declaration{Dataset: "H1", Items: []Item{item}}
	if name == "blank" {
		return d, nil
	}
	if name != "commercial" && name != "relocation" {
		return d, fmt.Errorf("unknown scenario %q", name)
	}
	d.Type = "IM"
	d.AdditionalType = "A"
	d.Currency = "EUR"
	i := &d.Items[0]
	i.Requested = "40"
	i.Previous = "00"
	i.Additional = []string{"000"}
	if name == "relocation" {
		i.Additional = []string{"C01"}
	}
	return d, nil
}

var commodity = regexp.MustCompile(`^[0-9]{10}$`)

func Validate(d Declaration) []Issue {
	issues := []Issue{}
	required := func(value, field string) {
		if value == "" {
			issues = append(issues, Issue{"required", field, ""})
		}
	}
	required(d.Office, "Office")
	required(d.Currency, "Currency")
	required(d.Declarant.EORI, "Declarant.EORI")
	if d.Importer.EORI == "" {
		required(d.Importer.Name, "Importer.Name")
	}
	if len(d.Items) == 0 {
		issues = append(issues, Issue{"required", "Items", ""})
	}
	for n, i := range d.Items {
		p := fmt.Sprintf("Items[%d].", n)
		required(i.Description, p+"Description")
		required(i.Gross, p+"Gross")
		if !commodity.MatchString(i.Commodity) {
			issues = append(issues, Issue{"commodity", p + "Commodity", ""})
		}
	}
	return issues
}
