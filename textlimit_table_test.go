// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-core/limittest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// tableCost returns what a document takes from the text budget by core's
// rule: its text, gofastcore.BlockCost for every block and, for a table,
// gofastcore.RowCost for every row, gofastcore.CellCost for every cell
// and its text, and gofastcore.DetailCost and its strings for every
// cell's detail (limittest.TableCost).
func tableCost(doc *gofastcore.Document) (n int) {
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

// A table the text limit ends in keeps the rows read whole before it. In
// a Word document and on a slide the row being read when the limit is
// reached is left out, the table is given with the rows before it, and
// limit.exceeded says after which row the table is cut off, in
// go-fast-xml's words. A Word table's location is then its characters as
// far as the last row kept. A sheet, whose rows are read before its
// tables are made, says "is cut off after its row N" of a table that
// lost rows it had read, and "has its rows up to row N" of one whose
// rows read are all there: the rows are read while the limit has room
// for them and their cells, and the table's block is taken when it is
// made. The result is the same for any number of
// workers.
func TestTextLimitInATable(tt *testing.T) {
	const rows = 400
	cell := func(r, c int) string { return fmt.Sprintf("row %04d, cell %c, %s", r, 'a'+c, strings.Repeat("x", 30)) }
	in := t.Sprm(0x2416, 1)
	word := []t.DocPara{{Text: "Before the table."}}
	word6 := "Before the table.\r"
	var shapes, records [][]byte
	shapes = append(shapes, t.PPTShape{Top: 100, Left: 100, Right: 900, Bottom: 300, Text: t.PPTText(4, "Before the table.")}.Bytes())
	group := []t.PPTShape{{Group: &[4]int32{0, 0, 300, 50 * rows}, Top: 0, Left: 0, Right: 300, Bottom: 50 * rows,
		Props: []t.ArtProp{{ID: 0x039F, Value: 1}}}}
	for r := 1; r <= rows; r++ {
		for c := range 3 {
			word = append(word, t.DocPara{Text: cell(r, c), Mark: 7, Papx: in})
			word6 += cell(r, c) + "\x07"
			x, y := int32(100*c), int32(50*(r-1))
			group = append(group, t.PPTShape{Child: &[4]int32{x, y, x + 100, y + 50}, Text: t.PPTText(4, cell(r, c))})
			records = append(records, t.Label(uint16(r-1), uint16(c), xfGeneral, cell(r, c)))
		}
		word = append(word, t.DocPara{Text: "", Mark: 7, Papx: rowDef(nil, 0, 100, 200, 300)})
		word6 += "\x07"
	}
	word = append(word, t.DocPara{Text: "After the table."})
	word6 += "After the table.\r"
	shapes = append(shapes, t.PPTGroup(group...),
		t.PPTShape{Top: 3000, Left: 100, Right: 900, Bottom: 3200, Text: t.PPTText(4, "After the table.")}.Bytes())
	const reached = "the limit on text (Limits.MaxTextBytes) was reached; "
	cutOff := func(n int) string { return fmt.Sprintf("the table is cut off after its row %d; ", n) }
	// A row of the sheet takes RowCost, its three cells and their text;
	// the table's block BlockCost more.
	rowCost := gofastcore.RowCost + 3*(gofastcore.CellCost+len(cell(1, 0)))
	upTo := func(n int) string {
		return fmt.Sprintf("reading stopped inside a table, which has its rows up to row %d; rows after it, if the file has any, are not read; ", n)
	}
	for _, c := range []struct {
		name   string
		data   []byte
		tail   string
		limits []int
		// kept is the rows kept at each limit, where the test works
		// them out from the limit (the sheet).
		kept []int
		// open says, for each limit, that the rows read are all there.
		open []bool
	}{
		{name: "Word", data: wordFileOf(t.DocFile{Main: word}), tail: "the document is cut off there", limits: []int{3000, 8000, 20000, 40000}},
		{name: "Word 95", data: cfbtest.Compound(map[string][]byte{"WordDocument": t.Word6Stream(0x0409, word6)}), tail: "the document is cut off there", limits: []int{3000, 8000, 20000, 40000}},
		{name: "PowerPoint", data: pptDeck{slides: []pptSlide{{shapes: shapes, layout: 1}}}.bytes(), tail: "the slide is cut off there", limits: []int{3000, 8000, 20000, 40000}},
		// The rows of a sheet are read while they and their cells have
		// room. At the first limit the table then has no room for its
		// block and all of them: it loses a row it had read. At the
		// second it has room for its block and the 200 rows read, and
		// reading stopped at the 201st.
		{name: "Excel", data: book(nil, t.Sheet{Name: "S", Records: records}), tail: "the sheet is cut off there",
			limits: []int{100*rowCost + 100, 200*rowCost + gofastcore.BlockCost + 10}, kept: []int{99, 200}, open: []bool{false, true}},
	} {
		last := 0
		for i, limit := range c.limits {
			var first string
			for _, workers := range []int{1, 8} {
				doc := mustExtract(tt, c.data, &gofastcore.Options{Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
				if raw, err := json.Marshal(doc); err != nil {
					tt.Fatal(err)
				} else if first == "" {
					first = string(raw)
				} else if string(raw) != first {
					tt.Errorf("%s, limit %d: the document differs with %d workers", c.name, limit, workers)
				}
				if workers != 1 {
					continue
				}
				part := doc.Parts[0]
				var table *gofastcore.Block
				for k := range part.Blocks {
					switch b := &part.Blocks[k]; {
					case b.Table != nil:
						table = b
					case b.Text == "After the table.":
						tt.Errorf("%s, limit %d: the paragraph after the table is read", c.name, limit)
					}
				}
				if table == nil {
					tt.Errorf("%s, limit %d: no table: the rows read before the limit are dropped", c.name, limit)
					continue
				}
				n := len(table.Table.Rows)
				if n == 0 || n >= rows || n < last {
					tt.Errorf("%s, limit %d: %d rows of %d (%d with a lower limit)", c.name, limit, n, rows, last)
				}
				last = n
				for r, row := range table.Table.Rows {
					if len(row) != 3 || row[0] != cell(r+1, 0) || row[1] != cell(r+1, 1) || row[2] != cell(r+1, 2) {
						tt.Errorf("%s, limit %d: row %d is %q", c.name, limit, r+1, row)
						break
					}
				}
				if got := tableCost(doc); got > limit {
					tt.Errorf("%s, limit %d: %d bytes taken", c.name, limit, got)
				}
				want := reached + cutOff(n) + c.tail
				if c.open != nil && c.open[i] {
					want = reached + upTo(n) + c.tail
				}
				if c.kept != nil && n != c.kept[i] {
					tt.Errorf("%s, limit %d: %d rows, want %d", c.name, limit, n, c.kept[i])
				}
				var got []string
				for _, w := range part.Warnings {
					if w.Code == gofastcore.WarnLimitExceeded {
						got = append(got, w.Message)
					}
				}
				if len(got) != 1 || got[0] != want {
					tt.Errorf("%s, limit %d, %d rows: limit.exceeded %q, want %q", c.name, limit, n, got, want)
				}
				if strings.HasPrefix(c.name, "Word") {
					// Its characters: the table's as far as the last row
					// kept, the mark that ends that row included.
					l, rl := table.Loc, table.Table.RowLocs
					if len(rl) != n || l.CharsLength <= 0 || rl[0].Chars != l.Chars || rl[n-1].Chars+rl[n-1].CharsLength != l.Chars+l.CharsLength {
						tt.Errorf("%s, limit %d: the table is at %+v, %d row locations for %d rows, the last not where the table's ends", c.name, limit, l, len(rl), n)
					}
				}
			}
		}
	}
}

// A sheet's rows are read while their text has room. Where the reading
// of the rows stops at the text limit and a table has every row read,
// the last of them the last row read, the reader does not know whether
// the table goes on: the warning says up to which row it has its rows.
// Two such tables, side by side, are named together, in the order of
// their blocks.
func TestTextLimitStopsReadingInATableOfASheet(tt *testing.T) {
	text := strings.Repeat("a thousand bytes of text in each of the cells...  ", 20)
	for _, c := range []struct {
		cols []uint16
		want []string
	}{
		{[]uint16{0, 1, 2, 3, 4}, []string{"table A1:E10 10 rows",
			"limit.exceeded: the limit on text (Limits.MaxTextBytes) was reached; reading stopped inside a table, which has its rows up to row 10; " +
				"rows after it, if the file has any, are not read; the sheet is cut off there"}},
		// Column C is empty: two tables.
		{[]uint16{0, 1, 3, 4, 5}, []string{"table A1:B10 10 rows", "table D1:F10 10 rows",
			"limit.exceeded: the limit on text (Limits.MaxTextBytes) was reached; reading stopped inside 2 tables, which have their rows up to rows 10, 10, " +
				"in the order of their blocks; rows after those, if the file has any, are not read; the sheet is cut off there"}},
	} {
		var records [][]byte
		for r := range 30 {
			for _, col := range c.cols {
				records = append(records, t.Label(uint16(r), col, xfGeneral, text))
			}
		}
		// Room for 10 rows of two tables, their cells and text, and two
		// blocks, not for the 11th row: a row of the sheet is a row of
		// each table.
		limit := 10*(2*gofastcore.RowCost+5*(gofastcore.CellCost+len(text))) + 2*gofastcore.BlockCost + 10
		doc := mustExtract(tt, book(nil, t.Sheet{Name: "S", Records: records}), &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
		var got []string
		for _, b := range doc.Parts[0].Blocks {
			got = append(got, fmt.Sprintf("%s %s %d rows", b.Kind, b.Loc.Range, len(b.Table.Rows)))
		}
		for _, w := range doc.Parts[0].Warnings {
			got = append(got, w.Code+": "+w.Message)
		}
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
			tt.Errorf("got:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(c.want, "\n "))
		}
	}
}

// tablesUpToOneCut says where the tables of got are not those of whole up
// to one cut: each table the same as the table of whole at its place, the
// last one with its first rows, or fewer tables. It returns "" where they
// are.
func tablesUpToOneCut(whole, got *gofastcore.Part) string {
	if len(got.Blocks) > len(whole.Blocks) {
		return fmt.Sprintf("%d blocks, %d without the limit", len(got.Blocks), len(whole.Blocks))
	}
	for i := range got.Blocks {
		w, g := whole.Blocks[i], got.Blocks[i]
		if w.Table == nil || g.Table == nil {
			return fmt.Sprintf("block %d is no table", i)
		}
		if last := i == len(got.Blocks)-1; last && len(g.Table.Rows) < len(w.Table.Rows) {
			// The last table, cut: what it has is compared.
			w.Loc, g.Loc = gofastcore.Location{}, gofastcore.Location{}
			cut := *w.Table
			cut.Rows = cut.Rows[:len(g.Table.Rows)]
			cut.Cells = nil
			for _, c := range w.Table.Cells {
				if c.Row < len(cut.Rows) {
					cut.Cells = append(cut.Cells, c)
				}
			}
			w.Table = &cut
		}
		if a, b := fmt.Sprintf("%+v %+v", w.Loc, *w.Table), fmt.Sprintf("%+v %+v", g.Loc, *g.Table); a != b {
			return fmt.Sprintf("block %d is\n  %s\nand not\n  %s", i, b, a)
		}
	}
	return ""
}

// The tables of a sheet take the text limit in the order of their places,
// so that what is given is everything up to one cut: the tables before it
// whole, the one it falls in with its first rows, and none after it. They
// are found in another order: the declared ones first, then bands of rows
// from the last to the first, then, with Options.Cells, those of cells
// that show nothing. As go-fast-ooxml's test of the same name.
func TestTablesOfASheetTakeTheLimitInOrder(tt *testing.T) {
	var records [][]byte
	for r := uint16(1); r <= 60; r++ {
		label := func(col uint16, text string) {
			records = append(records, t.Label(r-1, col, xfGeneral, fmt.Sprintf("%s %c%d", text, 'A'+col, r)))
		}
		switch band := (r - 1) / 6; {
		case r%6 == 0: // an empty row below each band
		case band%3 == 2:
			// A formula that shows nothing, with Options.Cells in a table
			// of its own.
			records = append(records, t.FormulaRecord(0x0006, r-1, 1, xfGeneral, [8]byte{3, 0, 0, 0, 0, 0, 0xFF, 0xFF}, t.PtgStr("empty")))
		case r%6 == 1 && band%3 == 1:
			// Tables side by side, of one row each.
			label(0, "left")
			label(2, "middle")
			label(4, "right")
		case band%3 == 1:
		default:
			label(0, "text")
			label(1, "more")
		}
	}
	records = append(records, t.SxView([4]uint16{36, 40, 0, 1}, 37, "T"))
	data := book(nil, t.Sheet{Name: "S", Records: records})
	for _, cells := range []bool{false, true} {
		read := func(limit int) *gofastcore.Document {
			return mustExtract(tt, data, &gofastcore.Options{Cells: cells, Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
		}
		whole := read(0)
		tables, cost := len(whole.Parts[0].Blocks), tableCost(whole)
		if want := map[bool]int{false: 4 + 3*3, true: 4 + 3*3 + 3}[cells]; tables != want {
			tt.Fatalf("cells %v: %d tables, want %d", cells, tables, want)
		}
		seen := map[int]bool{}
		for limit := 1; limit < cost; limit += 7 {
			doc := read(limit)
			seen[len(doc.Parts[0].Blocks)] = true
			if wrong := tablesUpToOneCut(&whole.Parts[0], &doc.Parts[0]); wrong != "" {
				tt.Fatalf("cells %v, limit %d of %d: %s", cells, limit, cost, wrong)
			}
			if _, cut := warning(doc.Parts[0].Warnings, gofastcore.WarnLimitExceeded); !cut {
				tt.Errorf("cells %v, limit %d of %d: not said to be cut", cells, limit, cost)
			}
		}
		if len(seen) < tables {
			tt.Errorf("cells %v: the limits gave %d different numbers of tables, of %d", cells, len(seen), tables)
		}
	}
}

// With Options.Cells, a row of cells takes the text limit before the
// cells that show nothing below it, and where there is no room for it,
// those of its own row are left out with it: what is given of the sheet
// is everything up to one cut.
func TestRowTakesTheLimitBeforeTheCellsBelowIt(tt *testing.T) {
	var records [][]byte
	for r := uint16(1); r <= 4; r++ {
		records = append(records, t.Label(r-1, 0, xfGeneral, fmt.Sprintf("A%d %s", r, strings.Repeat("long text ", 20*int(r)))))
	}
	nothing := func(r, col uint16) {
		records = append(records, t.FormulaRecord(0x0006, r-1, col, xfGeneral, [8]byte{3, 0, 0, 0, 0, 0, 0xFF, 0xFF}, t.PtgStr("empty")))
	}
	nothing(4, 3) // beside the last row, in a table of its own
	for r := uint16(6); r <= 40; r++ {
		nothing(r, 0)
	}
	data := book(nil, t.Sheet{Name: "S", Records: records})
	read := func(limit int) *gofastcore.Document {
		return mustExtract(tt, data, &gofastcore.Options{Cells: true, Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
	}
	whole := read(0)
	if n := len(whole.Parts[0].Blocks); n != 3 {
		tt.Fatalf("%d tables, want 3", n)
	}
	cost := tableCost(whole)
	for limit := 1; limit < cost; limit += 7 {
		if wrong := tablesUpToOneCut(&whole.Parts[0], &read(limit).Parts[0]); wrong != "" {
			tt.Fatalf("limit %d of %d: %s", limit, cost, wrong)
		}
	}
}

// Where the reading of a sheet's rows stops at the text limit, less room
// is left than the next row takes, and nothing after it takes that room:
// no later sheet gives a table. As go-fast-ooxml's test of the same name.
func TestNothingFollowsASheetTheLimitCuts(tt *testing.T) {
	var rows [][]byte
	for r := range uint16(4) {
		rows = append(rows, t.Label(r, 0, xfGeneral, strings.Repeat("long text ", 100)))
	}
	data := book(nil, t.Sheet{Name: "Long", Records: rows}, t.Sheet{Name: "Short", Records: [][]byte{t.Number(0, 0, xfGeneral, 1)}})
	read := func(limit int) *gofastcore.Document {
		return mustExtract(tt, data, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
	}
	whole := read(0)
	first, cost := tableCost(&gofastcore.Document{Parts: whole.Parts[:1]}), tableCost(whole)
	for limit := 1; limit < cost; limit += 7 {
		doc := read(limit)
		if wrong := tablesUpToOneCut(&whole.Parts[0], &doc.Parts[0]); wrong != "" {
			tt.Fatalf("limit %d of %d: %s", limit, cost, wrong)
		}
		if n := len(doc.Parts[1].Blocks); n > 0 && limit < first {
			tt.Fatalf("limit %d of %d: the first sheet, which takes %d, is cut off, and the second gives %d tables", limit, cost, first, n)
		}
	}
}
