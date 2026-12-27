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

// numberingWarning returns the message of text.numbering_format_unknown
// on the body, "" for none, and checks its severity.
func numberingWarning(tt *testing.T, doc *gofastcore.Document) string {
	tt.Helper()
	msg := ""
	for _, w := range doc.Parts[0].Warnings {
		if w.Code == gofastcore.WarnTextNumberingFormatUnknown {
			if msg != "" {
				tt.Errorf("the warning is raised twice: %+v", doc.Parts[0].Warnings)
			}
			if w.Severity != gofastcore.SeverityWarning {
				tt.Errorf("severity %v, want warning", w.Severity)
			}
			msg = w.Message
		}
	}
	return msg
}

// TestNumberingFormatUnknown checks that a label number the library
// writes in decimal because go-fast-core's numbering does not know its
// format (the code 45, Hebrew letters: hebrew1) is counted, by the
// format's name, in text.numbering_format_unknown, worded by core, as
// go-fast-rtf and go-fast-ooxml do; that only the numbers of labels
// given are counted (not those of an empty item, which gives no block;
// a label of two numbers counts each; a label that is text of a cell is
// given); that a code [MS-OSHARED] 2.2.1.3 does not name is counted as
// "nfc" and its number; and that a known format, a bullet included,
// says nothing. Before, every such format was decimal and nothing said
// so.
func TestNumberingFormatUnknown(tt *testing.T) {
	level := func(nfc byte, label ...uint16) []byte {
		return t.Cat(t.U32(1), []byte{nfc, 0}, make([]byte, 18), []byte{0, 0, 0, 0}, t.U16(uint16(len(label))), t.U16(label...))
	}
	none := []uint16{0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF}
	// A list of one level, fSimpleList.
	simple := func(l []byte) []byte {
		return t.Cat(t.U16(1), t.U32(7), t.U32(0), t.U16(none...), []byte{1, 0}, l)
	}
	// A list of nine levels: the two given, then seven decimal ones.
	nine := func(first, second []byte) []byte {
		b := t.Cat(t.U16(1), t.U32(7), t.U32(0), t.U16(none...), []byte{0, 0}, first, second)
		for i := 2; i < 9; i++ {
			b = append(b, level(0, uint16(i), '.')...)
		}
		return b
	}
	lfo := t.Cat(t.U32(1), t.U32(7), make([]byte, 12), []byte{0xFF, 0xFF, 0xFF, 0xFF})
	item := func(text string, lvl byte) t.DocPara {
		return t.DocPara{Text: text, Papx: t.Cat(t.Sprm(0x260A, lvl), t.Sprm(0x460B, 1, 0))}
	}
	in := t.Sprm(0x2416, 1)
	cells := make([]byte, 20)
	rowDef := t.Cat(in, t.Sprm(0x2417, 1), t.Sprm(0xD608), t.U16(uint16(1+2*2+len(cells)+1)), []byte{1}, t.U16(0, 100), cells)
	for _, c := range []struct {
		name    string
		lists   []byte
		main    []t.DocPara
		markers []string
		want    string
	}{
		{"known", nine(level(0, 0, '.'), level(4, 0, '.', 1, '.')), []t.DocPara{item("a", 0), item("b", 1)}, []string{"1.", "1.a."}, ""},
		{"bullet", simple(level(23, 0x2022)), []t.DocPara{item("a", 0)}, []string{"•"}, ""},
		{"hebrew1", simple(level(45, 0, '.')), []t.DocPara{item("a", 0), item("b", 0), item("c", 0)}, []string{"1.", "2.", "3."},
			`3 label numbers in the numbering format "hebrew1" were written in decimal, as the format is not known`},
		{"two numbers in a label", nine(level(45, 0, '.'), level(46, 0, '.', 1, '.')), []t.DocPara{item("a", 0), item("b", 1)}, []string{"1.", "1.1."},
			`3 label numbers with a numbering format not known were written in decimal: 2 in "hebrew1", 1 in "arabicAlpha"`},
		{"labels not given", simple(level(45, 0, '.')), []t.DocPara{item("", 0), item("", 0), item("c", 0)}, []string{"3."},
			`1 label number in the numbering format "hebrew1" was written in decimal, as the format is not known`},
		{"a code with no name", simple(level(60, 0, '.')), []t.DocPara{item("a", 0)}, []string{"1."},
			`1 label number in the numbering format "nfc60" was written in decimal, as the format is not known`},
		{"a cell", simple(level(8, 0, '.')), []t.DocPara{
			{Mark: 7, Papx: t.Cat(in, t.Sprm(0x460B, 1, 0))}, {Mark: 7, Papx: rowDef}}, nil,
			`1 label number in the numbering format "hex" was written in decimal, as the format is not known`},
	} {
		doc := mustExtract(tt, wordFileOf(t.DocFile{Lists: c.lists, ListOverrides: lfo, Main: c.main}), nil)
		if err := doc.Validate(); err != nil {
			tt.Fatal(err)
		}
		var markers []string
		for _, b := range doc.Parts[0].Blocks {
			if b.Kind != gofastcore.KindTable {
				markers = append(markers, b.Marker)
			}
		}
		if strings.Join(markers, "|") != strings.Join(c.markers, "|") {
			tt.Errorf("%s: markers %q, want %q", c.name, markers, c.markers)
		}
		if got := numberingWarning(tt, doc); got != c.want {
			tt.Errorf("%s: warning %q, want %q", c.name, got, c.want)
		}
	}
}

// TestNoteNumberFormats checks that the number of a footnote in a format
// the numbering does not write (the Dop's nfcFtnRef 12, aiueo) is
// written in decimal and counted in text.numbering_format_unknown, for
// the notes that are given; and that a format's code is read whole, two
// bytes: 260 is no format ([MS-OSHARED] 2.2.1.3), and was read as its
// low byte, 4, lower-case letters.
func TestNoteNumberFormats(tt *testing.T) {
	notes := [][]t.DocPara{{{Text: "\x02 First."}}, {{Text: "\x02 Second."}}, {{Text: "\x02 Third."}}}
	main := []t.DocPara{{Text: "One\x02 two\x02."}, {Text: "Three\x02."}}
	for _, c := range []struct {
		nfc     uint16
		markers string
		want    string
	}{
		{0, "1 2 3", ""},
		{4, "a b c", ""},
		{9, "* † ‡", ""},
		{12, "1 2 3", `3 label numbers in the numbering format "aiueo" were written in decimal, as the format is not known`},
		{260, "1 2 3", `3 label numbers in the numbering format "nfc260" were written in decimal, as the format is not known`},
	} {
		dop := make([]byte, 500)
		binary.LittleEndian.PutUint16(dop[492:], c.nfc)
		doc := mustExtract(tt, wordFileOf(t.DocFile{Main: main, Footnotes: notes, Dop: dop}), nil)
		var m []string
		for _, b := range doc.Parts[0].Blocks {
			if b.Kind == gofastcore.KindFootnote {
				m = append(m, b.Marker)
			}
		}
		if got := strings.Join(m, " "); got != c.markers {
			tt.Errorf("nfc %d: markers %q, want %q", c.nfc, got, c.markers)
		}
		if got := numberingWarning(tt, doc); got != c.want {
			tt.Errorf("nfc %d: warning %q, want %q", c.nfc, got, c.want)
		}
	}
}
