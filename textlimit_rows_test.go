// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-core/limittest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// A table of many small rows takes its rows from the text budget, in
// every reader of tables: go-fast-core's limittest.CheckRows reads two
// million rows of one empty cell, of one cell of one byte and of no cell
// under a limit of 4 and of 16 MiB, and fails where the document keeps
// more rows than the limit holds at gofastcore.RowCost a row, or holds
// more memory than the limit allows.
//
// What a format cannot say is written as near as it can be, and the
// memory the reading holds is measured all the same:
//   - A table in which no cell has text gives no block, in every reader.
//     The rows of one empty cell therefore follow one row whose cell is
//     "x": in a Word document they are then rows of the table. A sheet
//     and a slide have no empty cell (a cell with no text is not kept, a
//     shape with no text is not a cell), so their table is that one row.
//   - A row of no cell is a row mark alone in a Word document, which
//     gives no table; a Word 6/95 document, a sheet and a slide have no
//     such row. No row is kept, as CheckRows allows.
//
// It runs apart: what the readers of slides hold is far below the bound, and
// their peak beside a collector that works meanwhile was not (limittest's
// Measure).
func TestTextLimitRows(tt *testing.T) {
	skipLarge(tt)
	if limittest.Apart(tt) {
		return
	}
	for _, c := range []struct {
		name  string
		write func(limittest.Rows) []byte
	}{
		{"doc", wordRows},
		{"doc (Word 6/95)", word6Rows},
		{"ppt", slideRows},
		{"xls", sheetRows},
	} {
		// Each input is written before it is measured.
		inputs := map[string][]byte{}
		for _, r := range limittest.SmallRows {
			inputs[r.Name] = c.write(r)
		}
		limittest.CheckRows(tt, c.name, func(r limittest.Rows, limit int64) (int, error) {
			tables, err := tablesKept(inputs[r.Name], limit)
			kept := 0
			for _, t := range tables {
				kept += len(t.Rows)
			}
			return kept, err
		})
	}
}

// A cell's detail takes gofastcore.DetailCost from the text budget: the
// sheet reader is the one that gives details (Options.Cells; a link of a
// cell with Options.Spans). limittest.CheckDetails reads rows of one and
// of 64 numbers, each with its type as a detail and no string.
func TestTextLimitDetails(tt *testing.T) {
	skipLarge(tt)
	inputs := map[string][]byte{}
	for _, r := range limittest.DetailRows {
		inputs[r.Name] = numberRows(r)
	}
	limittest.CheckDetails(tt, "xls", func(r limittest.Rows, limit int64) ([]*gofastcore.Table, error) {
		return tablesKept(inputs[r.Name], limit)
	})
}

// tablesKept reads data under a text limit, with all that makes a table
// cost most (the details of cells, links), and returns the tables kept.
// It reads with sixteen workers whatever the machine has: what they read
// ahead of the limit is held too.
func tablesKept(data []byte, limit int64) ([]*gofastcore.Table, error) {
	if data == nil {
		return nil, nil // the format has no such rows
	}
	doc, err := extract(data, &gofastcore.Options{Cells: true, Spans: true, Workers: 16, Limits: gofastcore.Limits{MaxTextBytes: limit, MaxDecodedBytes: limit}})
	if err != nil {
		return nil, err
	}
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	var tables []*gofastcore.Table
	for _, p := range doc.Parts {
		for i := range p.Blocks {
			if p.Blocks[i].Table != nil {
				tables = append(tables, p.Blocks[i].Table)
			}
		}
	}
	return tables, nil
}

// firstText is the text of the cell of the first row: "x" where the rows
// have an empty cell, since a table with no text gives no block.
func firstText(r limittest.Rows) string {
	if r.Text == "" {
		return "x"
	}
	return r.Text
}

// wordRows writes the rows as a table of a Word document. The stream
// holds two runs of 1,024 rows, the first of them beginning with the
// first row, and the pieces of the document name the second run for
// every run after the first: the file is small, as a file that is
// compressed is in another format.
func wordRows(r limittest.Rows) []byte {
	const run = 1024
	rows := func(first string) (paras []t.DocPara, chars int) {
		for i := range run {
			text := r.Text
			if i == 0 {
				text = first
			}
			edges := []uint16{0}
			for c := range r.Cells {
				paras = append(paras, t.DocPara{Text: text, Mark: 7, Papx: t.Sprm(0x2416, 1)})
				edges = append(edges, uint16(100*(c+1)))
				chars += len(text) + 1
			}
			paras = append(paras, t.DocPara{Text: "", Mark: 7, Papx: rowDef(nil, edges...)})
			chars++
		}
		return paras, chars
	}
	first, n0 := rows(firstText(r))
	rest, n := rows(r.Text)
	streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: append(first, rest...)})
	var cps, pcds []byte
	cp := uint32(0)
	for i := 0; i < r.Count/run; i++ {
		cps = append(cps, t.U32(cp)...)
		if i == 0 {
			pcds = append(pcds, t.Cat(t.U16(0), t.U32(0x0800), t.U16(0))...)
			cp += uint32(n0)
		} else {
			pcds = append(pcds, t.Cat(t.U16(0), t.U32(0x0800+2*uint32(n0)), t.U16(0))...)
			cp += uint32(n)
		}
	}
	cps = append(cps, t.U32(cp)...)
	plc := t.Cat(cps, pcds)
	clx := t.Cat([]byte{2}, t.U32(uint32(len(plc))), plc)
	at := len(streams["1Table"])
	streams["1Table"] = append(streams["1Table"], clx...)
	word := streams["WordDocument"]
	copy(word[fibCcpText:], t.U32(cp))
	copy(word[fibFcClx:], t.U32(uint32(at), uint32(len(clx))))
	return cfbtest.Compound(streams)
}

// word6Rows writes the rows as a table of a Word 6/95 document, in
// which a cell mark straight after a cell's ends the row: it has no row
// without a cell.
func word6Rows(r limittest.Rows) []byte {
	if r.Cells == 0 {
		return nil
	}
	var sb strings.Builder
	sb.WriteString(strings.Repeat(firstText(r)+"\x07", r.Cells) + "\x07")
	row := strings.Repeat(r.Text+"\x07", r.Cells) + "\x07"
	for i := 1; i < r.Count; i++ {
		sb.WriteString(row)
	}
	return cfbtest.Compound(map[string][]byte{"WordDocument": t.Word6Stream(0x0409, sb.String())})
}

// slideRows writes the rows as tables of slides, each a group of shapes
// one below another: a slide's shapes are bounded, so the rows are on as
// many slides as they need. The slides after the first that are full
// are one slide in the file, which the directory of the presentation
// names for each of them: the file is small, as a file that is
// compressed is in another format.
func slideRows(r limittest.Rows) []byte {
	if r.Cells == 0 {
		return nil
	}
	// Two master units to a row: rows nearer than half a unit are one.
	const perSlide = 16000
	slide := func(rows int, first string) [][]byte {
		group := []t.PPTShape{{Group: &[4]int32{0, 0, int32(100 * r.Cells), int32(50 * rows)}, Top: 0, Left: 0, Right: 300, Bottom: int16(2 * rows),
			Props: []t.ArtProp{{ID: 0x039F, Value: 1}}}}
		for i := range rows {
			text := r.Text
			if i == 0 {
				text = first
			}
			for c := range r.Cells {
				x, y := int32(100*c), int32(50*i)
				group = append(group, t.PPTShape{Child: &[4]int32{x, y, x + 100, y + 50}, Text: t.PPTText(4, text)})
			}
		}
		return [][]byte{t.PPTGroup(group...)}
	}
	var slides []pptSlide
	same := map[uint32]uint32{} // by persist number: 10+2i for the slide i
	for left := r.Count; left > 0; left -= perSlide {
		switch i := len(slides); {
		case i == 0:
			slides = append(slides, pptSlide{shapes: slide(min(left, perSlide), firstText(r))})
		case i == 1 || left < perSlide:
			slides = append(slides, pptSlide{shapes: slide(min(left, perSlide), r.Text), layout: 1})
		default:
			slides = append(slides, pptSlide{layout: 1})
			same[uint32(10+2*i)] = 12
		}
	}
	objects := pptDeck{slides: slides}.all()
	for id := range same {
		delete(objects, id)
	}
	var f t.PPTFile
	f.EditSame(pptDoc, objects, same)
	return cfbtest.Compound(f.Streams())
}

// sheetRows writes the rows as cells of the first column of as many
// sheets as they need (a sheet has 65,536 rows): a label, or a blank
// cell where the text is empty.
func sheetRows(r limittest.Rows) []byte {
	if r.Cells == 0 {
		return nil
	}
	const perSheet = 1 << 16
	records := func(rows int, first string) [][]byte {
		var buf bytes.Buffer
		for i := range rows {
			text := r.Text
			if i == 0 {
				text = first
			}
			for c := range r.Cells {
				if text == "" {
					buf.Write(t.Blank(uint16(i), uint16(c), xfGeneral))
				} else {
					buf.Write(t.Label(uint16(i), uint16(c), xfGeneral, text))
				}
			}
		}
		return [][]byte{buf.Bytes()}
	}
	var sheets []t.Sheet
	full := records(perSheet, r.Text)
	for left := r.Count; left > 0; left -= perSheet {
		recs := full
		if len(sheets) == 0 {
			recs = records(min(left, perSheet), firstText(r))
		} else if left < perSheet {
			recs = records(left, r.Text)
		}
		sheets = append(sheets, t.Sheet{Name: "S" + strconv.Itoa(len(sheets)+1), Records: recs})
	}
	return book(nil, sheets...)
}

// numberRows writes the rows as numbers of as many sheets as they need:
// with Options.Cells each has its type as its detail. r.Text is "1".
func numberRows(r limittest.Rows) []byte {
	const perSheet = 1 << 16
	records := func(rows int) [][]byte {
		var buf bytes.Buffer
		for i := range rows {
			if r.Cells == 1 {
				buf.Write(t.Number(uint16(i), 0, xfGeneral, 1))
				continue
			}
			// A run of numbers in a row, as Excel writes one.
			ones := make([]int32, r.Cells)
			for c := range ones {
				ones[c] = 1
			}
			buf.Write(t.MulRK(uint16(i), 0, xfGeneral, ones...))
		}
		return [][]byte{buf.Bytes()}
	}
	var sheets []t.Sheet
	full := records(perSheet)
	for left := r.Count; left > 0; left -= perSheet {
		recs := full
		if left < perSheet {
			recs = records(left)
		}
		sheets = append(sheets, t.Sheet{Name: "S" + strconv.Itoa(len(sheets)+1), Records: recs})
	}
	return book(nil, sheets...)
}
