package trace

import (
	"encoding/xml"
	"fmt"
	"io"
)

// Rule é o que a exportação precisa saber de uma regra.
type Rule struct {
	ID   string
	Rev  int
	Text string
	Unit string
}

type coverage struct {
	LinksTo    string `xml:"linksto"`
	DstVersion int    `xml:"dstversion"`
}

type specobject struct {
	ID          string    `xml:"id"`
	Version     int       `xml:"version"`
	SourceFile  string    `xml:"sourcefile,omitempty"`
	SourceLine  int       `xml:"sourceline,omitempty"`
	Description string    `xml:"description,omitempty"`
	Needs       *needs    `xml:"needscoverage,omitempty"`
	Covers      *provides `xml:"providescoverage,omitempty"`
}

// Ponteiros para que o elemento pai não saia vazio.
type needs struct {
	Objects []string `xml:"needsobj"`
}

type provides struct {
	Coverage []coverage `xml:"provcov"`
}

type group struct {
	DocType string       `xml:"doctype,attr"`
	Objects []specobject `xml:"specobject"`
}

// WriteSpecObjects grava o formato specobject do OpenFastTrace: regras no tipo
// "rule" e tags no tipo "impl". Experimental (ver docs/validacao.md).
func WriteSpecObjects(w io.Writer, rules []Rule, tags []Tag) error {
	doc := struct {
		XMLName xml.Name `xml:"specdocument"`
		Groups  []group  `xml:"specobjects"`
	}{Groups: []group{{DocType: "rule"}, {DocType: "impl"}}}
	for _, r := range rules {
		doc.Groups[0].Objects = append(doc.Groups[0].Objects,
			specobject{ID: r.ID, Version: r.Rev, Description: r.Text, Needs: &needs{[]string{"impl"}}})
	}
	seen := map[string]int{}
	for _, t := range tags {
		// Várias tags da mesma regra precisam de ids distintos.
		seen[t.Rule]++
		doc.Groups[1].Objects = append(doc.Groups[1].Objects, specobject{
			ID: fmt.Sprintf("%s.tag%d", t.Rule, seen[t.Rule]), Version: t.Rev,
			SourceFile: t.File, SourceLine: t.Line,
			Covers: &provides{[]coverage{{LinksTo: "rule:" + t.Rule, DstVersion: t.Rev}}},
		})
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	_, err := io.WriteString(w, "\n")
	return err
}
