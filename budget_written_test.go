// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/limittest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// TestTextBudgetCountsTextAsWritten checks that the text budget is
// charged with the text a document holds as it is written, not as it was
// read, as go-fast-rtf's test of the same name does: a code point from
// U+0080 to U+009F is two bytes read (one, in a string of one byte to a
// character), and the euro sign or U+FFFD written for it is three. Under
// every budget, what the blocks of the document cost (BlockCost and the
// bytes of a block's text; RowCost for a row, CellCost and the bytes of
// a cell) is within
// the budget: the paragraphs, list items and cells of a Word document,
// the cells of a workbook and the paragraphs of a slide, all of them
// such code points.
func TestTextBudgetCountsTextAsWritten(tt *testing.T) {
	c := strings.Repeat("\u0080\u0081", 40) // 160 bytes read at most, 240 written
	level := t.Cat(t.U32(1), []byte{0, 0}, make([]byte, 18), []byte{0, 0, 0, 0}, t.U16(2, 0, '.'))
	lst := t.Cat(t.U16(1), t.U32(7), t.U32(0), t.U16(0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF), []byte{1, 0}, level)
	lfo := t.Cat(t.U32(1), t.U32(7), make([]byte, 12), []byte{0xFF, 0xFF, 0xFF, 0xFF})
	in := t.Sprm(0x2416, 1)
	cells := make([]byte, 40)
	def := t.Cat(in, t.Sprm(0x2417, 1), t.Sprm(0xD608), t.U16(uint16(1+3*2+len(cells)+1)), []byte{2}, t.U16(0, 100, 200), cells)
	var main []t.DocPara
	for range 4 {
		main = append(main, t.DocPara{Text: c}, t.DocPara{Text: c, Papx: t.Sprm(0x460B, 1, 0)},
			t.DocPara{Text: c, Mark: 7, Papx: in}, t.DocPara{Text: c, Mark: 7, Papx: in}, t.DocPara{Mark: 7, Papx: def})
	}
	main = append(main, t.DocPara{Text: "end"})
	var records [][]byte
	for row := range 8 {
		records = append(records, t.Label(uint16(row), 0, xfGeneral, c), t.Label(uint16(row), 1, xfGeneral, c))
	}
	var bytes strings.Builder
	for range 40 {
		bytes.WriteString("\x80\x81")
	}
	for _, f := range []struct {
		name  string
		data  []byte
		texts int // of 240 bytes as written
	}{
		{"word", wordFileOf(t.DocFile{Lists: lst, ListOverrides: lfo, Main: main}), 16},
		{"excel", book(nil, t.Sheet{Name: "S", Records: records}), 16},
		{"powerpoint", pptDeck{slides: []pptSlide{{shapes: [][]byte{
			t.PPTShape{Top: 200, Left: 400, Right: 5000, Bottom: 800, Text: t.PPTText(4, c+"\r"+c+"\r"+c)}.Bytes(),
			t.PPTShape{Top: 3200, Left: 400, Right: 2000, Bottom: 3600, Text: t.PPTTextBytes(4, bytes.String()+"\r"+bytes.String())}.Bytes(),
		}}}}.bytes(), 5},
	} {
		cost := func(doc *gofastcore.Document) (n int) {
			for _, p := range doc.Parts {
				for _, b := range p.Blocks {
					n += gofastcore.BlockCost + len(b.Text)
					if b.Table != nil {
						n += int(limittest.TableCost(b.Table)) - gofastcore.BlockCost
					}
				}
			}
			return n
		}
		whole := cost(mustExtract(tt, f.data, nil))
		if whole < f.texts*240 {
			tt.Fatalf("%s: the whole document costs %d, less than its %d texts of 240 bytes", f.name, whole, f.texts)
		}
		for limit := 1; limit <= whole+10; limit++ {
			doc := mustExtract(tt, f.data, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
			got := cost(doc)
			if got > limit {
				tt.Fatalf("%s: under a text budget of %d bytes the document holds %d", f.name, limit, got)
			}
			_, cut := warning(doc.Warnings, gofastcore.WarnLimitExceeded)
			for _, p := range doc.Parts {
				cut = cut || p.Has(gofastcore.WarnLimitExceeded)
			}
			if cut != (got < whole) {
				tt.Fatalf("%s: under a text budget of %d bytes: %d of %d held, limit.exceeded %v", f.name, limit, got, whole, cut)
			}
		}
	}
}
