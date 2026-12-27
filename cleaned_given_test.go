// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// c1Given is how many characters of the document's parts and properties
// were code points from U+0080 to U+009F in the file: the inputs of the
// tests below have them where the document has these characters, and
// nowhere write the characters themselves. The name of a stored value
// (a variable, a defined name) is in its block's text and in its
// attribute, and is one text: the attribute is not looked at; nor is the
// name of a slide, which is the text of its title.
func c1Given(tt *testing.T, doc *gofastcore.Document) int {
	tt.Helper()
	given := *doc
	given.Warnings = nil
	given.Parts = append([]gofastcore.Part(nil), doc.Parts...)
	for i := range given.Parts {
		p := &given.Parts[i]
		p.Warnings = nil
		if p.Kind == gofastcore.PartSlide {
			p.Name = ""
		}
		p.Blocks = append([]gofastcore.Block(nil), p.Blocks...)
		for k := range p.Blocks {
			b := &p.Blocks[k]
			if name := b.Attrs[gofastcore.AttrName]; name != "" && strings.HasPrefix(b.Text, name+":") {
				b.Attrs = nil
			}
		}
	}
	b, err := json.Marshal(given)
	if err != nil {
		tt.Fatal(err)
	}
	return strings.Count(string(b), "\u2019") + strings.Count(string(b), "\ufffd")
}

var c1Numbers = regexp.MustCompile(`(?:^|; )(\d+) (?:characters? in the range|more with)`)

// c1Counted is how many the document's warnings say there were.
func c1Counted(tt *testing.T, doc *gofastcore.Document) int {
	tt.Helper()
	n := 0
	for _, w := range doc.AllWarnings() {
		if w.Code != gofastcore.WarnTextC1ReadAsWindows1252 {
			continue
		}
		for _, m := range c1Numbers.FindAllStringSubmatch(w.Message, -1) {
			v, err := strconv.Atoi(m[1])
			if err != nil {
				tt.Fatal(err)
			}
			n += v
		}
	}
	return n
}

// What cleaning counts is the text that is given, and once: the number
// of characters the warnings say were read as windows-1252 characters is
// the number of them in the document, whatever a limit leaves out of it.
// Each document below has such characters in every text the library
// reads, and is read at limits from nothing to more than it holds.
func TestCleaningCountsTextGiven(tt *testing.T) {
	const c = "\u0092"
	for _, d := range []struct {
		name string
		data []byte
	}{
		{"word", c1Word(c)},
		{"word 6", c1Word6("\x81")},
		{"excel", c1Excel(c)},
		{"powerpoint", c1PowerPoint(c)},
	} {
		tt.Run(d.name, func(tt *testing.T) {
			read := func(limit int64, workers int) *gofastcore.Document {
				return mustExtract(tt, d.data, &gofastcore.Options{Cells: true, Spans: true, Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: limit}})
			}
			whole := read(0, 1)
			total := c1Given(tt, whole)
			if total < 20 {
				tt.Fatalf("the document gives %d such characters", total)
			}
			if got := c1Counted(tt, whole); got != total {
				tt.Errorf("no limit: %d characters counted, %d given", got, total)
			}
			seen, wrong := map[int]bool{}, 0
			for limit := int64(1); wrong < 5; limit += 37 {
				for _, workers := range []int{1, 4} {
					doc := read(limit, workers)
					given := c1Given(tt, doc)
					seen[given] = true
					if got := c1Counted(tt, doc); got != given {
						tt.Errorf("limit %d, %d workers: %d characters counted, %d given", limit, workers, got, given)
						wrong++
					}
				}
				if seen[total] {
					break
				}
			}
			if len(seen) < 8 && wrong == 0 {
				tt.Errorf("the limits left out only %d different parts of the document", len(seen))
			}
		})
	}
}

// c1Word is a Word document with c in each of its texts.
func c1Word(c string) []byte {
	level := t.Cat(t.U32(1), []byte{0, 0}, make([]byte, 18), []byte{0, 0, 0, 0}, t.U16(3, 0, uint16([]rune(c)[0]), '.'))
	lst := t.Cat(t.U16(1), t.U32(7), t.U32(0), t.U16(0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF), []byte{1, 0}, level)
	lfo := t.Cat(t.U32(1), t.U32(7), make([]byte, 12), []byte{0xFF, 0xFF, 0xFF, 0xFF})
	inTable := t.Sprm(0x2416, 1)
	main := []t.DocPara{
		{Text: "para" + c},
		{Text: "item" + c, Papx: t.Sprm(0x460B, 1, 0)},
		{Text: "note\x02 and\x05 one" + c},
		{Text: "note\x02 and\x05 two" + c},
		{Text: "\x13 QUOTE " + c + " \x14shown" + c + "\x15"},
		{Text: "gone" + c, Runs: []t.DocRun{{Len: 5, Chpx: t.Sprm(0x0800, 1)}}},
	}
	for i := range 4 {
		main = append(main,
			t.DocPara{Text: fmt.Sprintf("cell%d%s", i, c), Mark: 0x07, Papx: inTable},
			t.DocPara{Text: fmt.Sprintf("more%d%s", i, c), Mark: 0x07, Papx: inTable},
			t.DocPara{Text: "", Mark: 0x07, Papx: rowDef(nil, 0, 100, 200)})
	}
	main = append(main, t.DocPara{Text: "last" + c})
	streams := t.WordStreams(t.DocFile{
		Styles: docStyles, Lists: lst, ListOverrides: lfo, Main: main,
		Header:    []t.DocPara{{Text: "head" + c}},
		Footnotes: [][]t.DocPara{{{Text: "\x02 foot" + c}}, {{Text: "\x02 second" + c}}},
		Comments: []t.DocComment{{Author: "A" + c, Text: []t.DocPara{{Text: "\x05 said" + c}}},
			{Author: "B" + c, Text: []t.DocPara{{Text: "\x05 answered" + c}}}},
		Variables: [][2]string{{"var" + c, "value" + c}, {"other" + c, "value" + c}},
	})
	addC1Properties(streams, c)
	return cfbtest.Compound(streams)
}

// addC1Properties adds two of the document's properties. A property of
// the user's is counted with them when the file is opened, as
// go-fast-ooxml counts it, whether or not a limit leaves its block out of
// the stored part (TestWordC1EveryPlace has one).
func addC1Properties(streams map[string][]byte, c string) {
	streams["\x05SummaryInformation"] = t.PropertyStream(t.Section{Format: t.FmtSummary, CodePage: 1200, Props: []t.Prop{{ID: 2, Value: t.Wide("title" + c)}}})
	streams["\x05DocumentSummaryInformation"] = t.PropertyStream(t.Section{Format: t.FmtDocSummary, CodePage: 1200, Props: []t.Prop{{ID: 2, Value: t.Wide("cat" + c)}}})
}

// c1Word6 is a document of Word 6 with c, a byte its code page gives no
// character, in each of its texts.
func c1Word6(c string) []byte {
	text := "para" + c + "\rnote\x02 one" + c + "\rnote\x02 two\x05" + c + "\r\x13 QUOTE " + c + " \x14shown" + c + "\x15\r"
	for i := range 4 {
		text += fmt.Sprintf("cell%d%s\x07more%d%s\x07\x07", i, c, i, c)
	}
	text += "last" + c + "\rno mark" + c
	return cfbtest.Compound(map[string][]byte{"WordDocument": t.Word6Doc{Lid: 0x0409, Text: text,
		Footnotes: []string{" foot" + c, " second" + c},
		Headers:   []string{"head" + c, "foot" + c}, Sections: []t.Word6Section{{Ihdt: 0x02 | 0x08}},
		Comments: []t.Word6Comment{{At: strings.Index(text, "\x05"), Text: " said" + c}}, Authors: []string{"A" + c},
		Macros: []t.Word6Macro{{Name: "Run" + c, Desc: "Runs" + c, Code: []byte{1, 0, 0x64}}},
	}.Stream()})
}

// c1Excel is a workbook with c in each of its texts, each given once.
func c1Excel(c string) []byte {
	globals := [][]byte{
		t.SupBookSelf(2), t.SupBookFile("\x01C:\\other.xls", "Data"+c, "Unused"+c), t.ExternName("Rate"+c, 0), t.ExternName("Never"+c, 0),
		t.ExternSheet([3]uint16{0, 0, 0}, [3]uint16{1, 0, 0}, [3]uint16{1, 0xFFFE, 0xFFFE}),
		t.Name("Total"+c, 0, -1, t.Cat(t.PtgStr("in"+c))),
		t.Name("Unread"+c, 0, -1, t.PtgFunc(9999)),
		t.DrawingGroup(t.PNG(3, 2)),
		t.SST(t.Plain("shared"+c, "never given"+c, "both"+c, "last"+c)...),
		t.Rec(0x00D5, t.U16(1)...), t.Rec(0x00E3, t.U16(1)...), dconRef("\x01[Other.xls]Data"),
	}
	f := func(row, col uint16, tokens ...[]byte) []byte {
		return t.FormulaTokens(row, col, xfGeneral, float64(row*10+col), t.Cat(tokens...))
	}
	first := [][]byte{
		t.HeaderRec("&Cpage" + c), t.FooterRec("&Cend" + c),
		t.LabelSST(0, 0, xfGeneral, 0), t.Label(0, 1, xfGeneral, "own"+c), f(0, 2, t.PtgStr("text"+c)),
		// The same cell again: the record is left out, and its text.
		t.Label(0, 1, xfGeneral, "again"+c),
		f(1, 0, t.PtgRef3d(1, 0, 0)), f(1, 1, t.PtgNameX(2, 1)), t.LabelSST(1, 2, xfGeneral, 2),
		// A shared formula; and one whose result is text, that shows
		// nothing.
		f(2, 0, t.PtgExp(2, 0)), t.ShrFmla(2, 3, 0, 0, t.PtgStr("shared formula"+c)), f(3, 0, t.PtgExp(2, 0)),
		t.FormulaTokensString(3, 1, xfGeneral, "result"+c, t.PtgStr("and"+c)),
		t.FormulaRecord(0x0006, 3, 2, xfGeneral, [8]byte{3, 0, 0, 0, 0, 0, 0xFF, 0xFF}, t.PtgStr("empty"+c)),
		t.Label(5, 0, xfGeneral, "apart"+c), t.Label(6, 0, xfGeneral, "under"+c),
		t.Comment(0, 0, 1, "A"+c, "said"+c), t.Comment(6, 0, 2, "B"+c, "answered"+c),
		t.DVList([][4]uint16{{5, 5, 0, 0}}, []string{"one" + c, "two" + c}, nil, false),
		t.DV(1, [4]string{"title" + c, "prompt" + c, "error title" + c, "error" + c}, [4]uint16{6, 6, 0, 0}),
		t.SxView([4]uint16{5, 6, 0, 0}, 6, "pivot"+c),
		t.MsoDrawing(t.ArtShape(1, 5, 20)), t.Obj(6, 11), t.TextObject("a box" + c + "\nsecond" + c + "\nthird" + c),
		t.MsoDrawing(t.ArtShape(2, 5, 25, t.ArtProp{ID: 0x0104, Value: 1}, t.ArtProp{ID: 0x0381, Text: "a picture" + c})), t.Obj(8, 12),
		t.MsoDrawing(t.ArtShape(3, 0, 29, t.ArtProp{ID: 0x00C0, Text: "curved" + c + "\nwords" + c})), t.Obj(30, 13),
	}
	second := [][]byte{t.LabelSST(0, 0, xfGeneral, 3), t.Label(1, 0, xfGeneral, "end"+c)}
	cache := t.Cat(sxDB(1, 3, 2, 2),
		sxFDB(0x0001, 0, 2, "Region"+c), sxString("North"+c), sxString("South"), sxFDB(0x0020, 0, 0, "Note"+c),
		t.Rec(0x00C8, 0), sxString("in place"+c), t.Rec(0x00C8, 1), sxString("more"+c), t.Rec(0x00C8, 1), sxString("last"+c), t.EOF())
	streams := map[string][]byte{
		"Workbook": t.Workbook(append(append([][]byte(nil), styles...), globals...),
			t.Sheet{Name: "S" + c, Records: first}, t.Sheet{Name: "T" + c, Records: second}),
		"_SX_DB_CUR/0001": cache,
	}
	addC1Properties(streams, c)
	return cfbtest.Compound(streams)
}

// c1PowerPoint is a presentation with c in each of its texts.
func c1PowerPoint(c string) []byte {
	box := func(top int16, text string) []byte {
		return t.PPTShape{Top: top, Left: 400, Right: 2000, Bottom: top + 100, Text: t.PPTText(4, text)}.Bytes()
	}
	var cells []t.PPTShape
	for row := range int16(3) {
		for col := range int16(2) {
			cells = append(cells, t.PPTShape{Top: 2000 + 100*row, Left: 400 + 1000*col, Right: 1400 + 1000*col, Bottom: 2100 + 100*row,
				Text: t.PPTText(4, fmt.Sprintf("cell%d%d%s", row, col, c))})
		}
	}
	slide := pptSlide{outline: t.PPTText(0, "Title"+c), layout: 1,
		records: [][]byte{t.PPTCommentOn("A"+c, "said"+c, 2001, 2, 3, 4, 5), t.PPTCommentOn("B"+c, "answered"+c, 2001, 2, 3, 4, 5)},
		shapes: [][]byte{
			t.PPTShape{Top: 200, Left: 400, Right: 5000, Bottom: 800, Placeholder: 13, OutlineRef: 1}.Bytes(),
			box(1000, "first"+c+"\rsecond"+c+"\rthird"+c),
			t.PPTShape{Top: 1400, Left: 400, Right: 2000, Bottom: 1500, Props: []t.ArtProp{{ID: 0x00C0, Text: "curved" + c}}}.Bytes(),
			t.PPTGroup(cells...),
		},
		notes: t.PPTShapes(t.PPTShape{Top: 200, Left: 400, Right: 5000, Bottom: 800, Placeholder: 12, Text: t.PPTText(2, "spoken"+c)}.Bytes()),
	}
	streams := pptDeck{
		master: [][]byte{t.PPTShapes(box(3000, "on every slide"+c))},
		slides: []pptSlide{slide, {shapes: [][]byte{box(1000, "other"+c)}}},
	}.file().Streams()
	addC1Properties(streams, c)
	return cfbtest.Compound(streams)
}
