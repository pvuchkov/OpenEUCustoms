package misv

import (
	"fmt"
	"strings"
	"time"

	"github.com/beevik/etree"

	"openeucustoms/core"
)

// Reissue preserves all national sections. A signature on the old message cannot be reused.
func Reissue(raw, lrn string, t time.Time) (string, error) {
	r, e := tree(raw)
	if e != nil {
		return "", e
	}
	if r.Tag != "BG415A" {
		return "", fmt.Errorf("expected BG415A")
	}
	id := strings.ToUpper(core.NewID()[:14])
	for k, v := range map[string]string{
		"DECHEA/Lrn":             lrn,
		"MessageId":              id,
		"IntConRef":              id,
		"preparationDateAndTime": t.Format("2006-01-02T15:04:05"),
	} {
		n := r.FindElement(k)
		if n == nil {
			return "", fmt.Errorf("missing %s", k)
		}
		n.SetText(v)
	}
	for _, el := range r.ChildElements() {
		if el.Tag == "Signature" && el.NamespaceURI() == "http://www.w3.org/2000/09/xmldsig#" {
			r.RemoveChild(el)
		}
	}
	doc := etree.NewDocument()
	doc.SetRoot(r)
	return doc.WriteToString()
}
func Checklist(raw string) ([]core.Document, error) {
	r, e := tree(raw)
	if e != nil {
		return nil, e
	}
	out := []core.Document{}
	for _, doc := range r.FindElements(".//SupportingDocument") {
		out = append(out, core.Document{Type: val(doc, "type"), Reference: val(doc, "referenceNumber"), AttachmentID: val(doc, "attachmentUID")})
	}
	return out, nil
}
