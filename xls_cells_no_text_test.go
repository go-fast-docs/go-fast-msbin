// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// part.no_text states a fact about what a sheet shows, and does not
// depend on Options.Cells: a sheet that holds only cells that show
// nothing (a formula whose result is the empty string, a number its
// format shows as nothing) has the warning with and without the option,
// and with it also the table of those cells; a sheet with one cell that
// shows something, or a comment, has it neither way. In a workbook of
// Excel 97 and later and in one of Excel 5.
func TestNoTextDoesNotDependOnCells(tt *testing.T) {
	empty := [8]byte{3, 0, 0, 0, 0, 0, 0xFF, 0xFF}
	book5 := func(records ...[]byte) []byte {
		return cfbtest.Compound(map[string][]byte{"Book": t.Workbook5([][]byte{t.Font5("Arial"), t.XF5(0, 0)}, t.Sheet{Name: "S", Records: records})})
	}
	for _, c := range []struct {
		name   string
		data   []byte
		noText bool
		tables string // with Options.Cells: each table's range and rows
	}{
		{"only cells that show nothing", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.FormulaEmpty(0, 0, xfGeneral), t.Number(1, 0, xfNothing, 0),
		}}), true, `A1:A2 [[""] [""]] 2 entries`},
		{"only cells that show nothing, in two tables", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.FormulaEmpty(0, 0, xfGeneral), t.Number(5, 3, xfNothing, 0),
		}}), true, `A1:A1 [[""]] 1 entries; D6:D6 [[""]] 1 entries`},
		{"only cells that show nothing, Excel 5", book5(
			t.FormulaRecord(0x0006, 0, 0, 0, empty, t.PtgInt(7)),
		), true, `A1:A1 [[""]] 1 entries`},
		{"no cells", book(nil, t.Sheet{Name: "S"}), true, ``},
		{"one cell that shows something", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.FormulaEmpty(0, 0, xfGeneral), t.Number(1, 0, xfNothing, 0), t.Label(5, 3, xfGeneral, "a"),
		}}), false, `A1:A2 [[""] [""]] 2 entries; D6:D6 [["a"]] 0 entries`},
		{"one cell that shows something, in the table of the others", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.Label(0, 0, xfGeneral, "a"), t.FormulaEmpty(0, 1, xfGeneral), t.Label(1, 0, xfGeneral, "b"), t.Label(1, 1, xfGeneral, "c"),
		}}), false, `A1:B2 [["a" ""] ["b" "c"]] 1 entries`},
		{"a comment and cells that show nothing", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.FormulaEmpty(0, 0, xfGeneral), t.Comment(0, 0, 1, "An", "note"),
		}}), false, `A1:A1 [[""]] 1 entries`},
	} {
		for _, cells := range []bool{false, true} {
			doc := mustExtract(tt, c.data, &gofastcore.Options{Cells: cells})
			part := &doc.Parts[0]
			w, is := warning(part.Warnings, gofastcore.WarnPartNoText)
			if is != c.noText {
				tt.Errorf("%s, Cells %v: part.no_text %v, want %v (%+v)", c.name, cells, is, c.noText, part.Warnings)
			}
			if is && (w.Severity != gofastcore.SeverityInfo || w.Message != "") {
				tt.Errorf("%s, Cells %v: part.no_text is %+v", c.name, cells, w)
			}
			var tables []string
			for _, b := range part.Blocks {
				if b.Table != nil {
					tables = append(tables, fmt.Sprintf("%s %q %d entries", b.Loc.Range, b.Table.Rows, len(b.Table.Cells)))
				}
			}
			got := strings.Join(tables, "; ")
			if cells && got != c.tables {
				tt.Errorf("%s, with Options.Cells: tables\n%s\nwant\n%s", c.name, got, c.tables)
			}
			if !cells && c.noText && len(part.Blocks) != 0 {
				tt.Errorf("%s, without Options.Cells: %d blocks", c.name, len(part.Blocks))
			}
		}
	}
}
