// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"testing"

	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// A numbered level whose label holds presentation-form ligatures: they
// are written as their letters, in a label as in a paragraph, as
// go-fast-core's model has every marker. The document was not valid
// before: its markers held them (found by FuzzWord). In a bullet a
// ligature is not written at all, before as now.
func TestWordListLabelLigatures(tt *testing.T) {
	// Two lists of one level each. The first is decimal, its label
	// U+FB01, the number, U+FB04 and a full stop; the second a bullet,
	// its label U+FB01.
	level := func(nfc byte, text ...uint16) []byte {
		return t.Cat(t.U32(1), []byte{nfc, 0}, make([]byte, 18), []byte{0, 0, 0, 0}, t.U16(uint16(len(text))), t.U16(text...))
	}
	head := func(id uint32) []byte {
		return t.Cat(t.U32(id), t.U32(0), t.U16(0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF), []byte{1, 0})
	}
	lst := t.Cat(t.U16(2), head(7), head(8), level(0, 0xFB01, 0, 0xFB04, '.'), level(23, 0xFB01))
	lfo := t.Cat(t.U32(2), t.U32(7), make([]byte, 12), t.U32(8), make([]byte, 12), []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})
	item := func(text string, list byte) t.DocPara { return t.DocPara{Text: text, Papx: t.Sprm(0x460B, list, 0)} }
	// The second item is a heading: a numbered heading keeps its number.
	heading := item("b", 1)
	heading.Papx = t.Cat(heading.Papx, t.Sprm(0x2640, 0))
	doc := mustExtract(tt, wordFileOf(t.DocFile{Lists: lst, ListOverrides: lfo, Main: []t.DocPara{item("a", 1), heading, item("c", 2)}}), nil)
	if err := doc.Validate(); err != nil {
		tt.Fatal(err)
	}
	blocks := doc.Parts[0].Blocks
	want := []string{"fi1ffl.", "fi2ffl.", "•"}
	if len(blocks) != len(want) {
		tt.Fatalf("blocks %+v, want %d", blocks, len(want))
	}
	for i, w := range want {
		if blocks[i].Marker != w {
			tt.Errorf("block %d: marker %q, want %q", i, blocks[i].Marker, w)
		}
	}
}
