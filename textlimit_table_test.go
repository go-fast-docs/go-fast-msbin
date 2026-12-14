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
