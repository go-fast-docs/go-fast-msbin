// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"reflect"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// The label of a list item that numbers in a language's words or
// suffixes (the formats ordinal, cardinalText and ordinalText, MSONFC 5,
// 6 and 7) is written in the language the file states for it: that of
// the list's level, else of the paragraph's mark (its own, its character
// style's, its paragraph style's), else of the paragraph style the level
// belongs to ([MS-DOC] 2.4.6.3, 2.4.6.6 and 2.6.1, sprmCRgLid0_80 and
// sprmCRgLid0). French is written in French; every other language, and
// none, in English, as before.
func TestWordListLabelLanguage(tt *testing.T) {
	const (
		french   = 0x040C
		canadian = 0x0C0C
		german   = 0x0407
		english  = 0x0409
	)
	// The language as the change of Word 2000 and later states it, and
	// as that of Word 97 does.
	lid := func(v uint16) []byte { return t.Sprm(0x4873, byte(v), byte(v>>8)) }
	lid97 := func(v uint16) []byte { return t.Sprm(0x486D, byte(v), byte(v>>8)) }
	// A level: its format, the changes to the characters of its number,
	// and its label, the number alone.
	level := func(nfc byte, chpx []byte) []byte {
		return t.Cat(t.U32(1), []byte{nfc, 0}, make([]byte, 18), []byte{byte(len(chpx)), 0, 0, 0}, chpx, t.U16(1, 0))
	}
	// Lists of one level each, which the overrides 1, 2, ... name; istd
	// is the paragraph style each level belongs to.
	lists := func(istd uint16, levels ...[]byte) (lst, lfo []byte) {
		lst, lfo = t.U16(uint16(len(levels))), t.U32(uint32(len(levels)))
		var data []byte
		for i := range levels {
			lst = t.Cat(lst, t.U32(uint32(7+i)), t.U32(0), t.U16(istd, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF), []byte{1, 0})
			lfo = t.Cat(lfo, t.U32(uint32(7+i)), make([]byte, 12))
			data = append(data, 0xFF, 0xFF, 0xFF, 0xFF)
		}
		return t.Cat(lst, t.Cat(levels...)), t.Cat(lfo, data)
	}
	styles := func(normal []byte) []t.DocStyle {
		return []t.DocStyle{
			{Name: "Normal", Base: 0x0FFF, Chpx: normal},
			{Name: "Based", Base: 0},
			{Name: "Canadian", Base: 0x0FFF, Kind: 2, Chpx: lid(canadian)},
			{Name: "Apart", Base: 0x0FFF, Chpx: lid(french)},
		}
	}
	item := func(list byte, text string) t.DocPara {
		return t.DocPara{Text: text, Papx: t.Sprm(0x460B, list, 0)}
	}
	markers := func(doc *gofastcore.Document) (out []string) {
		for _, b := range doc.Parts[0].Blocks {
			if b.Kind != gofastcore.KindListItem || !b.Ordered {
				tt.Errorf("not an ordered list item: %+v", b)
			}
			out = append(out, b.Marker)
		}
		return out
	}
	// Three lists: ordinal, cardinalText, ordinalText.
	three := [][]byte{level(5, nil), level(6, nil), level(7, nil)}
	paras := []t.DocPara{item(1, "a"), item(1, "b"), item(2, "c"), item(2, "d"), item(3, "e"), item(3, "f")}
	for _, c := range []struct {
		name   string
		normal []byte
		want   []string
	}{
		{"French", lid(french), []string{"1er", "2e", "Un", "Deux", "Premier", "Deuxième"}},
		{"French, as Word 97 states it", lid97(french), []string{"1er", "2e", "Un", "Deux", "Premier", "Deuxième"}},
		{"French of Canada", lid(canadian), []string{"1er", "2e", "Un", "Deux", "Premier", "Deuxième"}},
		{"French of no region", lid(0x000C), []string{"1er", "2e", "Un", "Deux", "Premier", "Deuxième"}},
		{"a French identifier [MS-LCID] does not name", lid(0x7C0C), []string{"1er", "2e", "Un", "Deux", "Premier", "Deuxième"}},
		{"an identifier [MS-LCID] does not name", lid(0x7C09), []string{"1st", "2nd", "One", "Two", "First", "Second"}},
		{"German", lid(german), []string{"1st", "2nd", "One", "Two", "First", "Second"}},
		{"no language stated", nil, []string{"1st", "2nd", "One", "Two", "First", "Second"}},
		{"text that is not checked", lid(0x0400), []string{"1st", "2nd", "One", "Two", "First", "Second"}},
	} {
		lst, lfo := lists(0x0FFF, three...)
		doc := mustExtract(tt, wordFileOf(t.DocFile{Styles: styles(c.normal), Lists: lst, ListOverrides: lfo, Main: paras}), nil)
		if got := markers(doc); !reflect.DeepEqual(got, c.want) {
			tt.Errorf("%s: labels %q, want %q", c.name, got, c.want)
		}
	}

	// Which statement is the label's. In a German document: an item
	// whose mark states French, one whose mark has a French character
	// style, one of a style based on Normal, and one whose mark states
	// English over a French character style.
	lst, lfo := lists(0x0FFF, level(5, nil))
	main := []t.DocPara{
		item(1, "a"),
		{Text: "b", Papx: t.Sprm(0x460B, 1, 0), MarkChpx: lid(french)},
		{Text: "c", Papx: t.Sprm(0x460B, 1, 0), MarkChpx: t.Sprm(0x4A30, 2, 0)},
		{Text: "d", Style: 1, Papx: t.Sprm(0x460B, 1, 0)},
		{Text: "e", Papx: t.Sprm(0x460B, 1, 0), MarkChpx: t.Cat(t.Sprm(0x4A30, 2, 0), lid(english))},
		// The text of the item is French, its mark is not: the label is
		// the mark's.
		{Text: "f", Papx: t.Sprm(0x460B, 1, 0), Runs: []t.DocRun{{Len: 1, Chpx: lid(french)}}},
	}
	doc := mustExtract(tt, wordFileOf(t.DocFile{Styles: styles(lid(german)), Lists: lst, ListOverrides: lfo, Main: main}), nil)
	if got, want := markers(doc), []string{"1st", "2e", "3e", "4th", "5th", "6th"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("by the mark: labels %q, want %q", got, want)
	}

	// Text that is not proofed (0x0400) keeps the language stated before:
	// in the mark, in its character style and in the level.
	unproofed := lid(0x0400)
	lst, lfo = lists(0x0FFF, level(5, unproofed))
	main = []t.DocPara{
		{Text: "a", Papx: t.Sprm(0x460B, 1, 0), MarkChpx: unproofed},
		{Text: "b", Papx: t.Sprm(0x460B, 1, 0), MarkChpx: t.Cat(lid97(german), unproofed)},
		{Text: "c", Papx: t.Sprm(0x460B, 1, 0), MarkChpx: t.Cat(lid97(canadian), unproofed)},
	}
	doc = mustExtract(tt, wordFileOf(t.DocFile{Styles: styles(lid(french)), Lists: lst, ListOverrides: lfo, Main: main}), nil)
	if got, want := markers(doc), []string{"1er", "2nd", "3e"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("not proofed: labels %q, want %q", got, want)
	}

	// The level's own language comes before the mark's: a French level
	// in a German document, and a German level in a French one whose
	// marks state French too.
	lst, lfo = lists(0x0FFF, level(5, lid(french)), level(5, lid(german)))
	main = []t.DocPara{item(1, "a"), item(1, "b")}
	doc = mustExtract(tt, wordFileOf(t.DocFile{Styles: styles(lid(german)), Lists: lst, ListOverrides: lfo, Main: main}), nil)
	if got, want := markers(doc), []string{"1er", "2e"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("a French level: labels %q, want %q", got, want)
	}
	main = []t.DocPara{item(2, "a"), {Text: "b", Papx: t.Sprm(0x460B, 2, 0), MarkChpx: lid(french)}}
	doc = mustExtract(tt, wordFileOf(t.DocFile{Styles: styles(lid(french)), Lists: lst, ListOverrides: lfo, Main: main}), nil)
	if got, want := markers(doc), []string{"1st", "2nd"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("a German level: labels %q, want %q", got, want)
	}

	// Where neither the level nor the mark states a language, the
	// paragraph style the level belongs to does (style 3, which is
	// French), for a paragraph that is not of that style.
	lst, lfo = lists(3, level(5, nil))
	main = []t.DocPara{item(1, "a"), item(1, "b")}
	doc = mustExtract(tt, wordFileOf(t.DocFile{Styles: styles(nil), Lists: lst, ListOverrides: lfo, Main: main}), nil)
	if got, want := markers(doc), []string{"1er", "2e"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("the level's style: labels %q, want %q", got, want)
	}
	// The mark's language comes before it.
	doc = mustExtract(tt, wordFileOf(t.DocFile{Styles: styles(lid(german)), Lists: lst, ListOverrides: lfo, Main: main}), nil)
	if got, want := markers(doc), []string{"1st", "2nd"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("the mark before the level's style: labels %q, want %q", got, want)
	}

	// The formats that are no language's are written as before in a
	// French document: decimal, roman, letters.
	lst, lfo = lists(0x0FFF, level(0, nil), level(1, nil), level(4, nil))
	main = []t.DocPara{item(1, "a"), item(2, "b"), item(3, "c")}
	doc = mustExtract(tt, wordFileOf(t.DocFile{Styles: styles(lid(french)), Lists: lst, ListOverrides: lfo, Main: main}), nil)
	if got, want := markers(doc), []string{"1", "I", "a"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("other formats: labels %q, want %q", got, want)
	}
}
