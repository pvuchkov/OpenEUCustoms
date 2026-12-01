package misv

import (
	"fmt"
	"strconv"

	"github.com/beevik/etree"

	"openeucustoms/core"
)

// Bulk forms in the MISV package list (CL017). Each bulk entry contributes one
// to the header even though the item itself must omit NumberOfPackages.
func bulkPackage(kind string) bool {
	switch kind {
	case "VG", "VL", "VO", "VQ", "VR", "VS", "VY":
		return true
	}
	return false
}

func validatePackaging(header *etree.Element, items []*etree.Element) []core.Issue {
	type packageKey struct{ kind, marks string }
	type sharedPackage struct {
		key   packageKey
		item  int
		field string
	}
	var issues []core.Issue
	var shared []sharedPackage
	// A zero count may refer to a positive count on another goods item.
	owners := map[packageKey]map[int]bool{}
	var total uint64
	firstOnly := val(header, "CompensatingProduct") == "1"
	for i, item := range items {
		for j, pk := range item.SelectElements("PACKAGING") {
			key := packageKey{val(pk, "TypeOfPackages"), val(pk, "ShippingMarks")}
			text := val(pk, "NumberOfPackages")
			field := fmt.Sprintf("GOODSSHIPMENT/GOODITEM[%d]/PACKAGING[%d]/NumberOfPackages", i+1, j+1)
			// XSD validation has already checked any supplied count against n..8.
			count, _ := strconv.ParseUint(text, 10, 64)
			switch {
			case bulkPackage(key.kind):
				if text != "" {
					issues = append(issues, core.Issue{Code: "RBG017", Field: field})
				}
				count = 1
			case text == "":
				issues = append(issues, core.Issue{Code: "C0060", Field: field})
			case count == 0:
				shared = append(shared, sharedPackage{key, i, field})
			default:
				if owners[key] == nil {
					owners[key] = map[int]bool{}
				}
				owners[key][i] = true
			}
			if !firstOnly || i == 0 {
				total += count
			}
		}
	}
	for _, p := range shared {
		matches := owners[p.key]
		if len(matches) == 0 || len(matches) == 1 && matches[p.item] {
			issues = append(issues, core.Issue{Code: "TRBG001", Field: p.field})
		}
	}
	const field = "DECHEA/TotalPackages"
	if text := val(header, "TotalPackages"); text == "" {
		issues = append(issues, core.Issue{Code: "C0620", Field: field})
	} else if declared, _ := strconv.ParseUint(text, 10, 64); declared != total {
		code := "RBG064"
		if header.SelectElement("CompensatingProduct") != nil {
			code = "RBG036"
		}
		issues = append(issues, core.Issue{Code: code, Field: field})
	}
	return issues
}
