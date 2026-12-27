// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"encoding/binary"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// Footnotes are numbered as the document says, as go-fast-ooxml numbers
// them from numFmt, numStart and numRestart: in a file of Word 97 or
// 2000 the Dop gives the format (nfcFtnRef), the first number (nFtn) and
// when the count restarts (rncFtn); a section's own changes (sprmSNFtn,
// sprmSNfcFtnRef, sprmSRncFtn) say more for the section. Before, every
// document gave 1, 2, 3.
func TestFootnoteNumbering(tt *testing.T) {
	notes := [][]t.DocPara{{{Text: "\x02 First."}}, {{Text: "\x02 Second."}}, {{Text: "\x02 Third."}}}
	main := []t.DocPara{{Text: "One\x02 two\x02."}, {Text: "Three\x02."}}
	markers := func(d t.DocFile) string {
		doc := mustExtract(tt, wordFileOf(d), nil)
		var m []string
		for _, b := range doc.Parts[0].Blocks {
			if b.Kind == gofastcore.KindFootnote {
				m = append(m, b.Marker)
			}
		}
		return strings.Join(m, " ")
	}
	if got := markers(t.DocFile{Main: main, Footnotes: notes}); got != "1 2 3" {
		tt.Errorf("default: %s", got)
	}
	// The Dop: lower-case letters from 5.
	dop := make([]byte, 500)
	binary.LittleEndian.PutUint16(dop[2:], 5<<2)
	binary.LittleEndian.PutUint16(dop[492:], 4)
	if got := markers(t.DocFile{Main: main, Footnotes: notes, Dop: dop}); got != "e f g" {
		tt.Errorf("the Dop: %s", got)
	}
	// A second section (from the second paragraph) that restarts the
	// count in upper-case Roman numerals.
	sections := []t.DocSection{{CP: 0}, {CP: len(main[0].Text) + 1, Sepx: t.Cat(t.Sprm(0x303C, 1), t.Sprm(0x5040, 1, 0))}}
	if got := markers(t.DocFile{Main: main, Footnotes: notes, Sections: sections}); got != "1 2 I" {
		tt.Errorf("sections: %s", got)
	}
}

// TestNoteNumberLanguage: a note number in a format made of a language's
// words is written in the language of its reference: the reference's own
// (sprmCRgLid0), else its paragraph's style's; French in French, every
// other language and none in English. Before, all were English.
func TestNoteNumberLanguage(tt *testing.T) {
	lid := func(v uint16) []byte { return t.Sprm(0x4873, byte(v), byte(v>>8)) }
	const french, english = 0x040C, 0x0409
	for _, c := range []struct {
		name        string
		nfc         uint16
		style, own  []byte
		first, next string
	}{
		{"French style, ordinal", 5, lid(french), nil, "1er", "2e"},
		{"French style, words", 6, lid(french), nil, "Un", "Deux"},
		{"French style, ordinal words", 7, lid(french), nil, "Premier", "Deuxième"},
		{"the second reference is English", 7, lid(french), lid(english), "Premier", "Second"},
		{"the second reference is French", 7, lid(english), lid(french), "First", "Deuxième"},
		{"no language", 7, nil, nil, "First", "Second"},
		{"decimal", 0, lid(french), nil, "1", "2"},
	} {
		dop := make([]byte, 500)
		binary.LittleEndian.PutUint16(dop[2:], 1<<2)
		binary.LittleEndian.PutUint16(dop[492:], c.nfc)
		doc := mustExtract(tt, wordFileOf(t.DocFile{
			Main:      []t.DocPara{{Text: "One\x02 two\x02.", Runs: []t.DocRun{{Len: 8}, {Len: 1, Chpx: c.own}, {Len: 1}}}},
			Footnotes: [][]t.DocPara{{{Text: "\x02 First."}}, {{Text: "\x02 Second."}}},
			Dop:       dop,
			Styles:    []t.DocStyle{{Name: "Normal", Base: 0x0FFF, Chpx: c.style}},
		}), nil)
		var m []string
		for _, b := range doc.Parts[0].Blocks {
			if b.Kind == gofastcore.KindFootnote {
				m = append(m, b.Marker)
			}
		}
		if got, want := strings.Join(m, " "), c.first+" "+c.next; got != want {
			tt.Errorf("%s: %s, want %s", c.name, got, want)
		}
	}
}
