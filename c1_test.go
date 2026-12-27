// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	gofastmsbin "github.com/go-fast-docs/go-fast-msbin"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// c1Read is what each code point from U+0080 to U+009F is read as, by
// the rule of the series (go-fast-core's documentation, Text conventions): the
// windows-1252 character of its value, and U+FFFD for the five
// windows-1252 leaves undefined. Written out here, not taken from core.
var c1Read = [32]rune{
	0x20AC, 0xFFFD, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021, 0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0xFFFD, 0x017D, 0xFFFD,
	0xFFFD, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014, 0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0xFFFD, 0x017E, 0x0178,
}

// c1Warnings checks that ws says mapped code points were read as
// windows-1252 characters and replaced were replaced, in core's words
// with where, and that no control character is said to be removed.
func c1Warnings(tt *testing.T, what string, ws []gofastcore.Warning, mapped, replaced int, where string) {
	tt.Helper()
	want := gofastcore.C1ReadAsWindows1252Message(mapped, replaced, where)
	got := ""
	for _, w := range ws {
		switch w.Code {
		case gofastcore.WarnTextC1ReadAsWindows1252:
			if got != "" {
				tt.Errorf("%s: the warning is raised twice: %+v", what, ws)
			}
			got = w.Message
			if w.Severity != gofastcore.SeverityWarning {
				tt.Errorf("%s: severity %s", what, w.Severity)
			}
		case gofastcore.WarnTextControlCharactersRemoved:
			tt.Errorf("%s: %q: no control character was removed", what, w.Message)
		}
	}
	if got != want {
		tt.Errorf("%s: warning %q, want %q", what, got, want)
	}
}

// Each code point from U+0080 to U+009F in a Word document's text, whose
// characters are of two bytes, is read as the windows-1252 character of
// its value, inside the text and at its ends (U+0085 is the ellipsis,
// not a line end and not white space), or as U+FFFD where windows-1252
// has none; none is removed, and the body says how many.
func TestWordC1ReadAsWindows1252(tt *testing.T) {
	for i, want := range c1Read {
		c := string(rune(0x80 + i))
		doc := mustExtract(tt, wordFileOf(t.DocFile{Main: []t.DocPara{{Text: c + "a" + c + "b" + c}}}), nil)
		if err := doc.Validate(); err != nil {
			tt.Fatal(err)
		}
		w := string(want)
		if got := doc.Parts[0].Blocks[0].Text; got != w+"a"+w+"b"+w {
			tt.Errorf("U+%04X: %q, want %q", 0x80+i, got, w+"a"+w+"b"+w)
		}
		mapped, replaced := 3, 0
		if want == 0xFFFD {
			mapped, replaced = 0, 3
		}
		c1Warnings(tt, c, doc.Parts[0].Warnings, mapped, replaced, "")
	}
}

// A byte from 0x80 to 0x9F of text of one byte to a character is the
// character windows-1252 gives it, and is not counted: it is what the
// file holds. The five bytes windows-1252 gives no character (0x81,
// 0x8D, 0x8F, 0x90, 0x9D) were removed, and are U+FFFD, counted.
func TestWordNarrowBytes(tt *testing.T) {
	for i, want := range c1Read {
		c := string(rune(0x80 + i)) // the writer writes its low byte
		for _, d := range []t.DocFile{
			{Narrow: true, Main: []t.DocPara{{Text: "a" + c + "b"}}},
			// Not the plain run of the fast path: a run with a change.
			{Narrow: true, Main: []t.DocPara{{Text: "a" + c + "b", Runs: []t.DocRun{{Len: 3, Chpx: t.Sprm(0x0835, 1)}}}}},
		} {
			doc := mustExtract(tt, wordFileOf(d), &gofastcore.Options{Spans: true})
			if got := doc.Parts[0].Blocks[0].Text; got != "a"+string(want)+"b" {
				tt.Errorf("byte %#x: %q, want %q", 0x80+i, got, "a"+string(want)+"b")
			}
			replaced := 0
			if want == 0xFFFD {
				replaced = 1
			}
			c1Warnings(tt, c, doc.Parts[0].Warnings, 0, replaced, "")
		}
	}
}

// The same code point gives the same character and is counted wherever
// a Word document holds it: a paragraph, a table cell, a header, a
// footnote, a comment and its author, the code of a field, a tracked
// deletion, a list's label, a document variable, a document property
// and a custom property's name.
func TestWordC1EveryPlace(tt *testing.T) {
	const c, w = "\u0092", "’"
	level := t.Cat(t.U32(1), []byte{0, 0}, make([]byte, 18), []byte{0, 0, 0, 0}, t.U16(3, 0, 0x0092, '.'))
	lst := t.Cat(t.U16(1), t.U32(7), t.U32(0), t.U16(0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF), []byte{1, 0}, level)
	lfo := t.Cat(t.U32(1), t.U32(7), make([]byte, 12), []byte{0xFF, 0xFF, 0xFF, 0xFF})
	inTable := t.Sprm(0x2416, 1)
	streams := t.WordStreams(t.DocFile{
		Styles: docStyles, Lists: lst, ListOverrides: lfo,
		Main: []t.DocPara{
			{Text: "para" + c},
			{Text: "item" + c, Papx: t.Sprm(0x460B, 1, 0)},
			{Text: "cell" + c, Mark: 0x07, Papx: inTable},
			{Text: "", Mark: 0x07, Papx: t.Cat(inTable, t.Sprm(0x2417, 1))},
			{Text: "note\x02 and\x05"},
			{Text: "\x13 QUOTE " + c + " \x14shown\x15"},
			{Text: "gone" + c, Runs: []t.DocRun{{Len: 5, Chpx: t.Sprm(0x0800, 1)}}},
		},
		Header:    []t.DocPara{{Text: "head" + c}},
		Footnotes: [][]t.DocPara{{{Text: "\x02 foot" + c}}},
		Comments:  []t.DocComment{{Author: "A" + c, Text: []t.DocPara{{Text: "\x05 said" + c}}}},
		Variables: [][2]string{{"var" + c, "value" + c}},
	})
	streams["\x05SummaryInformation"] = t.PropertyStream(t.Section{Format: t.FmtSummary, CodePage: 1200, Props: []t.Prop{{ID: 2, Value: t.Wide("title" + c)}}})
	streams["\x05DocumentSummaryInformation"] = t.PropertyStream(
		t.Section{Format: t.FmtDocSummary, CodePage: 1200, Props: []t.Prop{{ID: 2, Value: t.Wide("cat")}}},
		t.Section{Format: t.FmtUser, CodePage: 1200, Props: []t.Prop{{ID: 2, Name: "prop" + c, Value: t.Wide("custom" + c)}}})
	doc := mustExtract(tt, cfbtest.Compound(streams), nil)
	if err := doc.Validate(); err != nil {
		tt.Fatal(err)
	}
	var texts []string
	for _, p := range doc.Parts {
		for _, b := range p.Blocks {
			text := b.Marker + "|" + b.Text + "|" + b.Attrs[gofastcore.AttrAuthor] + "|" + b.Attrs[gofastcore.AttrName]
			if b.Table != nil {
				text += b.Table.Rows[0][0]
			}
			texts = append(texts, text)
		}
	}
	all := strings.Join(texts, "\n") + "\n" + doc.Metadata.Title
	if strings.Contains(all, c) {
		tt.Errorf("U+0092 is in the output: %q", all)
	}
	for _, want := range []string{
		"|head" + w + "||", "|para" + w + "||", "1" + w + ".|item" + w + "||", "cell" + w, "|foot" + w + "||",
		"|said" + w + "|A" + w + "|", "|QUOTE " + w + "||", "|gone" + w + "||",
		"|var" + w + ": value" + w + "||var" + w, "|prop" + w + ": custom" + w + "||prop" + w, "\ntitle" + w,
	} {
		if !strings.Contains(all, want) {
			tt.Errorf("%q is not in the output:\n%s", want, all)
		}
	}
	// The body: the header, the paragraph, the item and its level's
	// label (once for the level), the cell, the footnote, the comment and
	// its author, the field's code and the deletion.
	c1Warnings(tt, "body", doc.Parts[0].Warnings, 10, 0, "")
	// The stored part: the variable's name and its value.
	c1Warnings(tt, "stored", doc.Parts[len(doc.Parts)-1].Warnings, 2, 0, "names and values")
	// The document: the title, the custom property's name and its value.
	c1Warnings(tt, "document", doc.Warnings, 3, 0, "the document properties")
}

// A Word 6 document's text is bytes of a code page: a byte the code page
// gives a character is that character and is not counted, and one it
// gives none (0x81 in windows-1252) decodes to the code point of its
// value, which is U+FFFD, counted; it was removed.
func TestWord6C1(tt *testing.T) {
	doc := mustExtract(tt, cfbtest.Compound(map[string][]byte{"WordDocument": t.Word6Stream(0x0409, "it\x92s S\x81d\r")}), nil)
	if got, want := doc.Parts[0].Blocks[0].Text, "it’s S�d"; got != want {
		tt.Errorf("%q, want %q", got, want)
	}
	c1Warnings(tt, "body", doc.Parts[0].Warnings, 0, 1, "")
	// Text after the last paragraph mark is a paragraph too, and what
	// cleaning did to it is counted as any other's: it was given and
	// never counted.
	doc = mustExtract(tt, cfbtest.Compound(map[string][]byte{"WordDocument": t.Word6Stream(0x0409, "One.\rS\x81d")}), nil)
	if b := doc.Parts[0].Blocks; len(b) != 2 || b[1].Text != "S�d" {
		tt.Fatalf("blocks %+v", b)
	}
	c1Warnings(tt, "the text after the last mark", doc.Parts[0].Warnings, 0, 1, "")
}

// A workbook's strings: a string stored one byte to a character holds
// the low bytes of its characters ([MS-XLS] 2.5.293), so a byte from
// 0x80 to 0x9F is the code point of its value, read as its windows-1252
// character and counted: for the shared strings and the sheets' names
// on the document, for a cell's own text and a comment on the sheet.
func TestExcelC1ReadAsWindows1252(tt *testing.T) {
	const c, w = "\u0092", "’"
	data := book([][]byte{t.SST(t.Plain("shared"+c, "wide"+c+"Ł")...)}, t.Sheet{Name: "S" + c, Records: [][]byte{
		t.LabelSST(0, 0, xfGeneral, 0), t.LabelSST(0, 1, xfGeneral, 1), t.Label(1, 0, xfGeneral, "own"+c+"\u0081"),
	}})
	doc := mustExtract(tt, data, nil)
	if err := doc.Validate(); err != nil {
		tt.Fatal(err)
	}
	part := doc.Parts[0]
	if part.Name != "S"+w {
		tt.Errorf("the sheet's name is %q", part.Name)
	}
	rows := part.Blocks[0].Table.Rows
	if rows[0][0] != "shared"+w || rows[0][1] != "wide"+w+"Ł" || rows[1][0] != "own"+w+"�" {
		tt.Errorf("rows %q", rows)
	}
	c1Warnings(tt, "sheet", part.Warnings, 1, 1, "")
	c1Warnings(tt, "document", doc.Warnings, 3, 0, "the shared strings and the sheets' names")
}

// A presentation's text: characters of two bytes (TextCharsAtom) and of
// one, the low bytes of the characters (TextBytesAtom, [MS-PPT]
// 2.9.42), alike. A code point from U+0080 to U+009F was left out and
// not counted; it is read as its windows-1252 character and counted on
// the slide.
func TestPowerPointC1ReadAsWindows1252(tt *testing.T) {
	const c, w = "\u0092", "’"
	deck := pptDeck{slides: []pptSlide{
		{outline: t.PPTText(0, "Wide"+c+"\u0085"), layout: 1, shapes: [][]byte{
			t.PPTShape{Top: 200, Left: 400, Right: 5000, Bottom: 800, Placeholder: 13, OutlineRef: 1}.Bytes(),
			t.PPTShape{Top: 3200, Left: 400, Right: 2000, Bottom: 3600, Text: t.PPTTextBytes(4, "bytes\x92\x81\rnext")}.Bytes(),
		}},
	}}
	doc := mustExtract(tt, deck.bytes(), nil)
	if err := doc.Validate(); err != nil {
		tt.Fatal(err)
	}
	wantLines(tt, "slide", slideLines(&doc.Parts[0]), []string{"heading1 Wide" + w + "…", "paragraph bytes" + w + "�", "paragraph next"})
	c1Warnings(tt, "slide", doc.Parts[0].Warnings, 3, 1, "")
}

// U+0085 is the ellipsis, not white space: it is kept at the ends of a
// paragraph, of the code of a field and of a cell, where trimming as
// Unicode does would take it.
func TestU0085IsNotWhiteSpace(tt *testing.T) {
	const c, w = "\u0085", "…"
	doc := mustExtract(tt, wordFileOf(t.DocFile{Main: []t.DocPara{
		{Text: c + "a" + c},
		{Text: "\x13" + c + "QUOTE x" + c + "\x14shown\x15"},
	}}), nil)
	got := lines(&doc.Parts[0])
	want := []string{"paragraph " + w + "a" + w, "paragraph shown", "note:field " + w + "QUOTE x" + w}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		tt.Errorf("blocks %q, want %q", got, want)
	}
	c1Warnings(tt, "body", doc.Parts[0].Warnings, 4, 0, "")

	book := mustExtract(tt, book(nil, t.Sheet{Name: "S", Records: [][]byte{t.Label(0, 0, xfGeneral, c+"a"+c)}}), nil)
	if got := book.Parts[0].Blocks[0].Table.Rows[0][0]; got != w+"a"+w {
		tt.Errorf("cell %q", got)
	}
}

// The name of a comment's author is counted where it is given, with its
// comment: an author the file lists who wrote no comment is given
// nowhere, and what cleaning would do to the name says nothing of the
// document's text (go-fast-rtf's rule for a string that is stored).
func TestWord6AuthorCountedWhereGiven(tt *testing.T) {
	read := func(authors ...string) *gofastcore.Document {
		d := t.Word6Doc{Lid: 0x0409, Text: "Body.\r", Comments: []t.Word6Comment{{At: 4, Author: 0, Text: "remark"}}, Authors: authors}
		return mustExtract(tt, cfbtest.Compound(map[string][]byte{"WordDocument": d.Stream()}), nil)
	}
	// The second author wrote nothing: no count.
	doc := read("Ann", "S\x81d")
	for _, w := range doc.AllWarnings() {
		if w.Code == gofastcore.WarnTextC1ReadAsWindows1252 {
			tt.Errorf("an author with no comment: %s: %s", w.Code, w.Message)
		}
	}
	// The first wrote the comment: her name is given, and counted.
	doc = read("S\x81d", "Ann")
	author := ""
	for _, b := range doc.Parts[0].Blocks {
		if b.Kind == gofastcore.KindNote {
			author = b.Attrs[gofastcore.AttrAuthor]
		}
	}
	if author != "S�d" {
		tt.Errorf("author %q, want S�d", author)
	}
	c1Warnings(tt, "the author of a comment", doc.Parts[0].Warnings, 0, 1, "")
}

// A label of text in a table cell of a document of Word 6 or 95 is cleaned
// as the cell's text is, and as a label in the body is: a byte its code
// page gives no character was given as the control character of its value.
func TestWord6CellLabelCleaned(tt *testing.T) {
	anld := make([]byte, 52)
	anld[0], anld[1], anld[6], anld[7], anld[20] = 255, 1, 0xFF, 0xFF, 0x81
	label := t.Cat([]byte{13, 10, 12, byte(len(anld))}, anld)
	doc := mustExtract(tt, cfbtest.Compound(map[string][]byte{"WordDocument": t.Word6Doc{Lid: 0x0409, Text: "Kiwi\x07Apples\x07\x07End.\r",
		Paras: []t.Word6Para{{Len: 5, Papx: label}, {Len: 7}, {Len: 1}, {Len: 5}}}.Stream()}), nil)
	if b := doc.Parts[0].Blocks; b[0].Table == nil || b[0].Table.Rows[0][0] != "\ufffd Kiwi" {
		tt.Errorf("blocks %+v", b)
	}
	c1Warnings(tt, "body", doc.Parts[0].Warnings, 0, 1, "")
}

// A shared string is counted once for the document, however many cells
// give it, and one no cell gives is not counted; so is a name of another
// workbook that formulas give. Read a sheet at a time, the warnings are
// of the sheets read.
func TestExcelSharedTextCountedOnceWhereGiven(tt *testing.T) {
	const c = "\u0092"
	named := func(row uint16, index uint32) []byte {
		return t.FormulaTokens(row, 1, xfGeneral, 1, t.PtgNameX(0, index))
	}
	data := book([][]byte{
		t.SupBookFile("\x01C:\\other.xls", "Data"), t.ExternName("Rate"+c, 0), t.ExternName("Never"+c+c+c, 0),
		t.ExternSheet([3]uint16{0, 0xFFFE, 0xFFFE}),
		t.SST(t.Plain("first"+c, "never"+c+c+c, "second"+c+c)...),
	},
		t.Sheet{Name: "A", Records: [][]byte{t.LabelSST(0, 0, xfGeneral, 0), named(0, 1), t.LabelSST(1, 0, xfGeneral, 0), named(1, 1)}},
		t.Sheet{Name: "B", Records: [][]byte{t.LabelSST(0, 0, xfGeneral, 0), named(0, 1), t.LabelSST(1, 0, xfGeneral, 2)}})
	strs, names := "the shared strings and the sheets' names", "names and values"
	check := func(what string, ws []gofastcore.Warning, mappedStrings, mappedNames int) {
		tt.Helper()
		all := ""
		for _, w := range ws {
			all += w.Message + "\n"
		}
		got := strings.Count(all, " in the range ")
		want := 0
		for where, n := range map[string]int{strs: mappedStrings, names: mappedNames} {
			if n > 0 {
				want++
			}
			if m := gofastcore.C1ReadAsWindows1252Message(n, 0, where); !strings.Contains(all, m) {
				tt.Errorf("%s: no warning says %q:\n%s", what, m, all)
			}
		}
		if got != want {
			tt.Errorf("%s: %d counts, want %d:\n%s", what, got, want, all)
		}
	}
	check("the document", mustExtract(tt, data, &gofastcore.Options{Cells: true}).Warnings, 3, 1)
	check("without the formulas", mustExtract(tt, data, nil).Warnings, 3, 0)

	f, err := gofastmsbin.OpenBytes(data, &gofastcore.Options{Cells: true})
	if err != nil {
		tt.Fatal(err)
	}
	defer f.Close()
	check("no sheet read", f.Warnings(), 0, 0)
	for i, want := range [][2]int{{1, 1}, {3, 1}} {
		if _, err := f.Part(context.Background(), i+1); err != nil {
			tt.Fatal(err)
		}
		check(fmt.Sprintf("%d sheets read", i+1), f.Warnings(), want[0], want[1])
	}
}
