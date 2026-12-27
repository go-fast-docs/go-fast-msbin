// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-core/vba/vbatest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// placeBytes returns the bytes a location names in the compound file
// data: those of the stream Loc.Path names, from Loc.Offset for
// Loc.Length. It fails where the path names no stream, or the bytes are
// not in it.
func placeBytes(tt *testing.T, data []byte, l gofastcore.Location) []byte {
	tt.Helper()
	f, err := cfb.Open(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		tt.Fatal(err)
	}
	if l.Path == "" {
		tt.Fatalf("no path: %+v", l)
	}
	s, err := f.Open(strings.Split(l.Path, "/")...)
	if err != nil {
		tt.Fatalf("%q: %v", l.Path, err)
	}
	if l.Length <= 0 || l.Offset < 0 || l.Offset+l.Length > s.Size() {
		tt.Fatalf("%+v is not in the stream of %d bytes", l, s.Size())
	}
	b := make([]byte, l.Length)
	if n, _ := s.ReadAt(b, l.Offset); int64(n) != l.Length {
		tt.Fatalf("%+v: %d bytes read", l, n)
	}
	return b
}

// holds reports whether b holds the text s, a byte or two bytes to a
// character.
func holds(b []byte, s string) bool {
	wide := make([]byte, 0, 2*len(s))
	for _, u := range utf16.Encode([]rune(s)) {
		wide = binary.LittleEndian.AppendUint16(wide, u)
	}
	return bytes.Contains(b, []byte(s)) || bytes.Contains(b, wide)
}

// Blocks that stand at no cell, in no box on the slide and in no part of
// the document's own record where they are in the file: the bytes of
// their record in the stream Loc.Path names. A sheet's page headers and
// footers, a slide's speaker notes, and what the stored part holds:
// defined names, macro sheets, document variables and WordBasic macros
// (the record's bytes), VBA modules and pivot caches (the storage or
// the stream). A custom property has its stream's path alone: the name
// of the stream (\005DocumentSummaryInformation) holds a control
// character, and is written as gofastcore.PathEscape writes it; it had
// no location before.
func TestPlacesOfHeadersNotesAndStoredContent(tt *testing.T) {
	le := binary.LittleEndian
	// A workbook's record: its type, and its length in its header.
	record := func(name string, b []byte, typ uint16) {
		tt.Helper()
		if len(b) < 4 || le.Uint16(b) != typ || int(le.Uint16(b[2:])) != len(b)-4 {
			tt.Errorf("%s: not one record of type %#x: % x", name, typ, b[:min(len(b), 12)])
		}
	}
	stored := func(doc *gofastcore.Document) []gofastcore.Block {
		tt.Helper()
		last := doc.Parts[len(doc.Parts)-1]
		if last.Kind != gofastcore.PartStored {
			tt.Fatalf("no stored part: %d parts", len(doc.Parts))
		}
		return last.Blocks
	}

	// A workbook.
	macro := t.FormulaTokens(0, 0, xfGeneral, 1, t.PtgFuncVar(0, 54)) // HALT()
	globals := append(append([][]byte(nil), styles...),
		t.SupBookSelf(2), t.ExternSheet([3]uint16{0, 0, 0}), t.Name("Total", 0, -1, t.PtgArea3d(0, 0, 9, 0, 0)), t.Name("Other", 0, -1, t.PtgArea3d(0, 1, 2, 0, 0)),
		t.Rec(0x00D5, t.U16(1)...), t.Rec(0x00E3, t.U16(1)...), dconRef("\x02Gone"))
	sheet := [][]byte{
		t.HeaderRec("&CTop of the page"),
		t.FooterRec("&CBottom of the page"),
		t.Label(0, 0, xfGeneral, "cell"),
		t.HeaderFooter(false, true, 0, "", "&CEven footer", "&CFirst page", ""),
	}
	cache := t.Cat(sxDB(1, 0, 1, 1), sxFDB(0x0001, 0, 1, "Name"), sxString("a"), t.EOF())
	streams := with(map[string][]byte{
		"Workbook":        t.Workbook(globals, t.Sheet{Name: "S", Records: sheet}, t.Sheet{Name: "Macro1", Kind: 1, Records: [][]byte{macro}}),
		"_SX_DB_CUR/0001": cache,
		"\x05DocumentSummaryInformation": t.PropertyStream(
			t.Section{Format: t.FmtDocSummary, CodePage: 1252, Props: []t.Prop{{ID: 2, Value: "Reports"}}},
			t.Section{Format: t.FmtUser, CodePage: 1252, Props: []t.Prop{{ID: 2, Name: "Checked By", Value: "Someone"}}}),
	}, vbatest.VBAStreams("_VBA_PROJECT_CUR/", 1252, vbatest.VBAModule{Name: "Module1", Code: "Sub Hello()\r\nEnd Sub\r\n"}))
	data := cfbtest.Compound(streams)
	doc := mustExtract(tt, data, nil)
	pages := map[string]uint16{"Top of the page": 0x0014, "First page": 0x089C, "Bottom of the page": 0x0015, "Even footer": 0x089C}
	seen := 0
	for _, b := range doc.Parts[0].Blocks {
		typ, ok := pages[b.Text]
		if !ok {
			if b.Loc.Path != "" || b.Loc.Length != 0 || b.Loc.Range == "" {
				tt.Errorf("a block of the cells: %+v", b.Loc)
			}
			continue
		}
		seen++
		if b.Loc.Path != "Workbook" || b.Loc.Range != "" {
			tt.Errorf("%q: %+v", b.Text, b.Loc)
			continue
		}
		got := placeBytes(tt, data, b.Loc)
		record(b.Text, got, typ)
		if !holds(got, b.Text) {
			tt.Errorf("%q is not in its record: %q", b.Text, got)
		}
	}
	if seen != len(pages) {
		tt.Errorf("%d headers and footers, want %d", seen, len(pages))
	}
	kinds := map[string]int{}
	for _, b := range stored(doc) {
		what := b.Attrs[gofastcore.AttrStored]
		kinds[what]++
		switch what {
		case gofastcore.StoredDefinedName:
			got := placeBytes(tt, data, b.Loc)
			record(b.Text, got, 0x0018)
			if name := b.Attrs[gofastcore.AttrName]; b.Loc.Path != "Workbook" || !holds(got, name) {
				tt.Errorf("the name %q: %+v, %q", name, b.Loc, got)
			}
		case gofastcore.StoredMacro:
			if b.Language == "vba" {
				// The storage of the project's modules, and no bytes.
				if b.Loc != (gofastcore.Location{Path: "_VBA_PROJECT_CUR/VBA"}) {
					tt.Errorf("a VBA module: %+v", b.Loc)
				}
				continue
			}
			// The macro sheet's records, from its BOF to its EOF.
			got := placeBytes(tt, data, b.Loc)
			if b.Loc.Path != "Workbook" || le.Uint16(got) != 0x0809 || !bytes.HasSuffix(got, t.EOF()) || !bytes.Contains(got, macro) ||
				bytes.Count(got, t.EOF()) != 1 {
				tt.Errorf("the macro sheet: %+v, % x", b.Loc, got)
			}
		case gofastcore.StoredPivotCache:
			if b.Loc != (gofastcore.Location{Path: "_SX_DB_CUR/0001"}) {
				tt.Errorf("a pivot cache: %+v", b.Loc)
			}
		case gofastcore.StoredCustomProperty:
			if b.Loc != (gofastcore.Location{Path: "%05DocumentSummaryInformation"}) {
				tt.Errorf("a custom property: %+v", b.Loc)
			}
			if name := gofastcore.PathUnescape(b.Loc.Path); name != "\x05DocumentSummaryInformation" {
				tt.Errorf("a custom property's path reads back as %q", name)
			}
		}
	}
	if kinds[gofastcore.StoredDefinedName] != 2 || kinds[gofastcore.StoredMacro] != 2 || kinds[gofastcore.StoredPivotCache] != 1 ||
		kinds[gofastcore.StoredCustomProperty] != 1 {
		tt.Errorf("the stored part: %v", kinds)
	}

	// A workbook of Excel 5 or 95: its stream is Book.
	data = cfbtest.Compound(map[string][]byte{"Book": t.Workbook5([][]byte{t.CodePage(1252), t.Font5("Arial"), t.XF5(0, 0)},
		t.Sheet{Name: "S", Records: [][]byte{t.Rec(0x0014, t.Cat([]byte{5}, []byte("&CTop"))...), t.Label5(0, 0, 0, "x")}})})
	doc = mustExtract(tt, data, nil)
	if b := doc.Parts[0].Blocks[0]; b.Kind != gofastcore.KindHeader || b.Loc.Path != "Book" {
		tt.Errorf("Excel 95: %+v", b)
	} else {
		record("Excel 95", placeBytes(tt, data, b.Loc), 0x0014)
	}

	// A presentation: the blocks of a notes page have no box, and record
	// their shape's record (a table's group's) in the stream.
	cell := func(x, y int32, text string) t.PPTShape {
		return t.PPTShape{Child: &[4]int32{x, y, x + 100, y + 50}, Text: t.PPTText(4, text)}
	}
	deck := pptDeck{slides: []pptSlide{{
		outline: t.PPTText(0, "One"),
		shapes:  [][]byte{t.PPTShape{Top: 100, Left: 100, Right: 900, Bottom: 300, Placeholder: 13, OutlineRef: 1}.Bytes()},
		notes: t.PPTShapes(
			t.PPTShape{Top: 400, Left: 100, Right: 900, Bottom: 900, Placeholder: 12, Text: t.PPTText(2, "Say this.\rThen that.")}.Bytes(),
			t.PPTShape{Top: 1000, Left: 100, Right: 900, Bottom: 1100, Text: t.PPTText(4, "An aside")}.Bytes(),
			t.PPTGroup(
				t.PPTShape{Group: &[4]int32{0, 0, 200, 100}, Top: 1200, Left: 800, Right: 2400, Bottom: 1600, Props: []t.ArtProp{{ID: 0x039F, Value: 1}}},
				cell(0, 0, "a"), cell(100, 0, "b"),
			),
		),
		layout: 1,
	}}}
	data = deck.bytes()
	doc = mustExtract(tt, data, nil)
	var notes []gofastcore.Location
	for _, b := range doc.Parts[0].Blocks {
		if b.Kind == gofastcore.KindHeading {
			if b.Loc.Path != "" || b.Loc.BBox == (gofastcore.Rect{}) {
				tt.Errorf("a block of the slide: %+v", b.Loc)
			}
			continue
		}
		if b.Loc.Path != "PowerPoint Document" || b.Loc.BBox != (gofastcore.Rect{}) {
			tt.Errorf("%s %q: %+v", b.Kind, b.Text, b.Loc)
			continue
		}
		got := placeBytes(tt, data, b.Loc)
		// An OfficeArt record: its type, and its length in its header.
		typ, text := uint16(0xF004), b.Text // a shape
		if b.Kind == gofastcore.KindTable {
			typ, text = 0xF003, "b" // the table's group
		}
		if le.Uint16(got[2:]) != typ || int64(le.Uint32(got[4:])) != b.Loc.Length-8 || !holds(got, text) {
			tt.Errorf("%s %q: not its record: % x", b.Kind, b.Text, got[:8])
		}
		notes = append(notes, b.Loc)
	}
	// Two paragraphs of one shape, another shape, and the table.
	if len(notes) != 4 || notes[0] != notes[1] || notes[1] == notes[2] || notes[2] == notes[3] {
		tt.Errorf("the notes: %+v", notes)
	}

	// A Word document's variables: the bytes of the value, with its
	// count, in the table stream.
	wd := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{{Text: "A paragraph."}},
		Variables: [][2]string{{"Client", "Dupont"}, {"Empty", ""}, {"Reference", "A-17"}}})
	data = cfbtest.Compound(wd)
	doc = mustExtract(tt, data, nil)
	vars := stored(doc)
	if len(vars) != 3 {
		tt.Fatalf("%d variables", len(vars))
	}
	for i, value := range []string{"Dupont", "", "A-17"} {
		b := vars[i]
		got := placeBytes(tt, data, b.Loc)
		if !strings.HasSuffix(b.Loc.Path, "Table") || int(le.Uint16(got)) != len(value) || len(got) != 2+2*len(value) || !holds(got, value) {
			tt.Errorf("the variable %q: %+v, % x", b.Text, b.Loc, got)
		}
	}

	// A Word 6/95 template's WordBasic macros: the bytes of the macro's
	// code, which is not read, in the document's stream.
	code := []byte{1, 0, 0x64, 0x1B, 0x69, 4, 0x7E}
	data = cfbtest.Compound(map[string][]byte{"WordDocument": t.Word6Doc{Lid: 0x0409, Text: "Body.\r", Macros: []t.Word6Macro{
		{Name: "AutoOpen", Desc: "Runs when the document opens.", Code: code}, {Name: "Tidy", Code: code[:5]}}}.Stream()})
	doc = mustExtract(tt, data, nil)
	macros := stored(doc)
	if len(macros) != 2 {
		tt.Fatalf("%d macros", len(macros))
	}
	for i, want := range [][]byte{code, code[:5]} {
		if got := placeBytes(tt, data, macros[i].Loc); macros[i].Loc.Path != "WordDocument" || !bytes.Equal(got, want) {
			tt.Errorf("the macro %q: %+v, % x", macros[i].Text, macros[i].Loc, got)
		}
	}
	if macros[0].Loc == macros[1].Loc {
		tt.Errorf("two macros in one place: %+v", macros[0].Loc)
	}
}

// A sheet that is a chart has no cells: the blocks of its chart, the
// caption and the table, record the sheet's records in the workbook's
// stream, from its BOF record to its EOF record, as go-fast-ooxml gives
// the blocks of a chart sheet the part that holds the chart's frame.
// They had no location.
func TestPlaceOfAChartSheet(tt *testing.T) {
	le := binary.LittleEndian
	links := [][]byte{t.SupBookSelf(1), t.ExternSheet([3]uint16{0, 0, 0}), t.DrawingGroup()}
	chart := t.Chart([][]byte{
		t.ChartSeries("Sales", t.PtgArea3d(0, 1, 2, 1, 1), t.PtgArea3d(0, 1, 2, 0, 0)),
		t.ChartType(0x1017, t.U16(0, 150, 0), false),
		t.ChartTitle("Money", 1),
	})
	inside := chart[len(t.BOF(0x20)) : len(chart)-len(t.EOF())]
	data := book(links, t.Sheet{Name: "Data", Records: [][]byte{
		t.Label(0, 0, xfGeneral, "Year"), t.Label(0, 1, xfGeneral, "Sales"),
		t.RKInt(1, 0, xfGeneral, 2001, false), t.Number(1, 1, xfTwo, 10),
		t.RKInt(2, 0, xfGeneral, 2002, false), t.Number(2, 1, xfTwo, 12.5),
	}}, t.Sheet{Name: "A chart", Kind: 2, Records: [][]byte{inside}}, t.Sheet{Name: "After", Records: [][]byte{t.Label(0, 0, xfGeneral, "x")}})
	doc := mustExtract(tt, data, nil)
	if err := doc.Validate(); err != nil {
		tt.Fatal(err)
	}
	blocks := doc.Parts[1].Blocks
	if len(blocks) != 2 || blocks[0].Kind != gofastcore.KindCaption || blocks[1].Table == nil {
		tt.Fatalf("the chart sheet: %+v", blocks)
	}
	for _, b := range blocks {
		got := placeBytes(tt, data, b.Loc)
		if b.Loc.Path != "Workbook" || b.Loc.Range != "" || le.Uint16(got) != 0x0809 || le.Uint16(got[6:]) != 0x0020 ||
			!bytes.HasSuffix(got, t.EOF()) || !bytes.Contains(got, inside) || len(got) != len(t.BOF(0x20))+len(inside)+len(t.EOF()) {
			tt.Errorf("%s: %+v, %d bytes", b.Kind, b.Loc, len(got))
		}
	}
}
