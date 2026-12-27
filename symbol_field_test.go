// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"slices"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// The paragraphs of the SYMBOL field tests, the same for Word 97 and for
// Word 6 and 95: a field is the mark that begins it (0x13), its code,
// the mark before its result (0x14) where it has one, and the mark that
// ends it (0x15).
var symbolFieldParas = []string{
	// An empty result; no separator, as Word 6 writes an inserted symbol.
	"Tick \x13 SYMBOL 252 \\f \"Wingdings\" \\s 11 \x14\x15 done",
	"No separator \x13 SYMBOL 183 \\f \"Symbol\" \x15 item",
	"Euro \x13 SYMBOL 8364 \\u \x14\x15, ansi \x13 SYMBOL 233 \\a \x14\x15, hex \x13 symbol 0xE9 \x14\x15, " +
		"Shift-JIS \x13 SYMBOL 0x82A0 \\j \x14\x15, ordinary font \x13 SYMBOL 233 \\f \"Arial\" \x14\x15",
	// A code the font has no character for; no code at all.
	"Unmapped \x13 SYMBOL 0xF094 \\f \"Symbol\" \x14\x15, none \x13 SYMBOL \\f \"Symbol\" \x14\x15.",
	// A result that holds text stays as it is.
	"Result \x13 SYMBOL 252 \\f \"Wingdings\" \x14x\x15.",
	// In the code of another field nothing is shown.
	"Nested \x13 IF \x13 SYMBOL 183 \\f \"Symbol\" \x14\x15 = \"x\" \"a\" \"b\" \x14b\x15",
}

var symbolFieldWant = []string{"Tick ✓ done", "No separator • item",
	"Euro €, ansi é, hex é, Shift-JIS あ, ordinary font é",
	"Unmapped �, none .", "Result x.", "Nested b"}

// checkSymbolFields checks the text of the SYMBOL field tests' paragraphs
// and the notes of their fields' codes.
func checkSymbolFields(tt *testing.T, name string, part *gofastcore.Part) {
	tt.Helper()
	var got, notes []string
	for _, b := range part.Blocks {
		if b.Kind == gofastcore.KindNote {
			notes = append(notes, b.Text)
			continue
		}
		got = append(got, b.Text)
	}
	if !slices.Equal(got, symbolFieldWant) {
		tt.Errorf("%s, text:\n %q\nwant:\n %q", name, got, symbolFieldWant)
	}
	if len(notes) != 12 || notes[0] != `SYMBOL 252 \f "Wingdings" \s 11` {
		tt.Errorf("%s: %d notes of field codes, the first %q", name, len(notes), notes)
	}
	var unmapped []string
	for _, w := range part.Warnings {
		if w.Code == gofastcore.WarnTextUnmappedGlyphs {
			unmapped = append(unmapped, w.Message)
		}
	}
	if want := []string{"1 characters of a symbol font that have no character in Unicode appear as U+FFFD"}; !slices.Equal(unmapped, want) {
		tt.Errorf("%s, text.unmapped_glyphs: %q, want %q", name, unmapped, want)
	}
}

// A SYMBOL field whose result holds no text gives its character where
// the field stands, as go-fast-rtf gives it: the font's character with
// \f naming a symbol font, the code point with \u, the code in code
// page 932 with \j, and else (\a or no switch) the byte in the
// document's code page; the code in decimal, or in hexadecimal after 0x.
// The field may have an empty result or no separator. A result that
// holds text stays as it is, and the instruction stays a note. The
// character has the formatting of the run its field ends in. A field is
// known by the type number the file stores for it ([MS-DOC] 2.9.90,
// 0x39) where it stores one, whatever its code's first word.
func TestWordSymbolFieldWithNoResult(tt *testing.T) {
	var main []t.DocPara
	for _, p := range symbolFieldParas {
		main = append(main, t.DocPara{Text: p})
	}
	for _, spans := range []bool{false, true} {
		doc := mustExtract(tt, wordFileOf(t.DocFile{Main: main}), &gofastcore.Options{Spans: spans})
		checkSymbolFields(tt, "Word 97", &doc.Parts[0])
	}
	// In bold, where the field ends; and a field of the type SYMBOL
	// whose code begins with another word, as in a Word of another
	// language.
	bold := "Bold \x13 SYMBOL 183 \\f \"Symbol\" \x14\x15"
	typed := "Typed \x13 SYMBOLE 183 \\f \"Symbol\" \x15, not \x13 SYMBOL 183 \\f \"Symbol\" \x15."
	doc := mustExtract(tt, wordFileOf(t.DocFile{FieldTypes: []byte{0x39, 0x39, 0x21}, Main: []t.DocPara{
		{Text: bold, Runs: []t.DocRun{{Len: len(bold) - 1}, {Len: 1, Chpx: t.Sprm(0x0835, 1)}}},
		{Text: typed},
	}}), &gofastcore.Options{Spans: true})
	b := doc.Parts[0].Blocks
	if len(b) < 2 || b[0].Text != "Bold •" || len(b[0].Spans) != 1 || b[0].Spans[0].Style&gofastcore.StyleBold == 0 || b[0].Text[b[0].Spans[0].Start:b[0].Spans[0].End] != "•" {
		tt.Errorf("the character of the field that ends in a bold run: %+v", b)
	}
	var texts []string
	for i := range b {
		if b[i].Kind != gofastcore.KindNote {
			texts = append(texts, b[i].Text)
		}
	}
	if want := []string{"Bold •", "Typed •, not ."}; !slices.Equal(texts, want) {
		tt.Errorf("by the type number: %q, want %q", texts, want)
	}
}

// Word 6 and 95 write an inserted symbol as a SYMBOL field with no
// result: its character is read as Word 97's is, a byte with no other
// reading in the document's code page (here windows-1251, by the
// document's language).
func TestWord6SymbolFieldWithNoResult(tt *testing.T) {
	text := ""
	for _, p := range symbolFieldParas {
		text += p + "\r"
	}
	for _, spans := range []bool{false, true} {
		doc := mustExtract(tt, cfbtest.Compound(map[string][]byte{"WordDocument": t.Word6Doc{Lid: 0x0409, Text: text}.Stream()}), &gofastcore.Options{Spans: spans})
		checkSymbolFields(tt, "Word 95", &doc.Parts[0])
	}
	// In the document's code page: 0xE9 is й in windows-1251.
	b := word6(tt, t.Word6Doc{Lid: 0x0419, Text: "A \x13 SYMBOL 233 \x15 and \x13 SYMBOL 233 \\a \x15.\r"}, nil)
	if len(b) == 0 || b[0].Text != "A й and й." {
		tt.Errorf("in windows-1251: %+v", b)
	}
	// In bold, where the field ends (sprmCFBold, 85), and hidden with
	// the run of its end mark.
	text = "Bold \x13 SYMBOL 183 \\f \"Symbol\" \x15, hidden \x13 SYMBOL 183 \\f \"Symbol\" \x15.\r"
	first, second := len("Bold \x13 SYMBOL 183 \\f \"Symbol\" "), len(", hidden \x13 SYMBOL 183 \\f \"Symbol\" ")
	b = word6(tt, t.Word6Doc{Lid: 0x0409, Text: text, Runs: []t.Word6Run{
		{Len: first}, {Len: 1, Chpx: []byte{85, 1}}, {Len: second}, {Len: 1, Chpx: hidden6}, {Len: 2}}}, &gofastcore.Options{Spans: true})
	want := []gofastcore.Span{{Start: 5, End: 8, Style: gofastcore.StyleBold}, {Start: 17, End: 20, Display: gofastcore.DisplayHidden}}
	if len(b) == 0 || b[0].Text != "Bold •, hidden •." || !slices.Equal(b[0].Spans, want) {
		tt.Errorf("with the formatting of the end mark's run: %+v", b)
	}
}
