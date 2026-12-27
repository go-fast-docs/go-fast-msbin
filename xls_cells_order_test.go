// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// Options.Cells moves nothing: the blocks a sheet has without it stand
// in the same order with it, and the tables of cells that show nothing
// are added among them, each at its place. A note (a comment, a
// drop-down list, the message of a validation) on a cell that no table
// of cells that show something holds stays at its cell, though a table
// of cells that show nothing holds it.
func TestCellsThatShowNothingMoveNothing(tt *testing.T) {
	list := func(doc *gofastcore.Document) (blocks []string, empty []bool) {
		for _, b := range doc.Parts[0].Blocks {
			s := fmt.Sprintf("%s %s %q", b.Kind, b.Loc.Range, b.Text)
			nothing := b.Table != nil && len(b.Table.Cells) > 0
			if b.Table != nil {
				s += fmt.Sprintf(" %q", b.Table.Rows)
				for _, row := range b.Table.Rows {
					for _, cell := range row {
						nothing = nothing && cell == ""
					}
				}
			}
			blocks, empty = append(blocks, s), append(empty, nothing)
		}
		return blocks, empty
	}
	for _, c := range []struct {
		name    string
		records [][]byte
		with    string // the blocks with Options.Cells, where they are stated
	}{
		{"a comment on a cell that shows nothing, text to its right", [][]byte{
			t.FormulaEmpty(4, 0, xfGeneral), t.Label(4, 2, xfGeneral, "c"), t.FormulaEmpty(5, 0, xfGeneral),
			t.Comment(5, 0, 1, "Ada", "a note"),
		}, `table A5:A6 "" [[""] [""]]` + "\n" + `table C5:C5 "" [["c"]]` + "\n" + `note A6 "a note"`},
		{"the message of a validation on the last of three, text beside the second", [][]byte{
			t.FormulaEmpty(0, 0, xfGeneral), t.FormulaEmpty(1, 0, xfGeneral), t.Label(1, 2, xfGeneral, "c"), t.FormulaEmpty(2, 0, xfGeneral),
			t.DV(1, [4]string{"", "", "a message", ""}, [4]uint16{2, 2, 0, 0}),
		}, ""},
		{"a drop-down list on a number its format shows as nothing", [][]byte{
			t.Number(2, 1, xfNothing, 0), t.Label(2, 3, xfGeneral, "d"), t.Label(2, 4, xfGeneral, "e"), t.Number(3, 1, xfNothing, 0),
			t.Number(4, 1, xfNothing, 0), t.Label(4, 5, xfGeneral, "f"),
			t.DVList([][4]uint16{{4, 4, 1, 1}}, []string{"yes", "no"}, nil, false),
		}, ""},
		{"comments on cells that show nothing, in a table of text and outside every table", [][]byte{
			t.Label(0, 0, xfGeneral, "a"), t.Label(0, 1, xfGeneral, "b"), t.Label(1, 0, xfGeneral, "c"), t.FormulaEmpty(1, 1, xfGeneral),
			t.FormulaEmpty(3, 3, xfGeneral), t.FormulaEmpty(4, 3, xfGeneral), t.FormulaEmpty(5, 3, xfGeneral), t.Label(4, 5, xfGeneral, "f"),
			t.Label(5, 0, xfGeneral, "g"),
			t.Comment(1, 1, 1, "Ada", "in the table"), t.Comment(4, 3, 2, "Ada", "outside"), t.Comment(5, 3, 3, "Ada", "outside too"),
			t.DV(1, [4]string{"", "", "a message", ""}, [4]uint16{5, 5, 3, 3}),
		}, ""},
		{"notes on cells that show nothing between two tables of text", [][]byte{
			t.Label(0, 2, xfGeneral, "a"), t.FormulaEmpty(2, 0, xfGeneral), t.FormulaEmpty(2, 1, xfGeneral), t.FormulaString(2, 2, xfGeneral, ""),
			t.Label(2, 4, xfGeneral, "b"), t.Label(4, 0, xfGeneral, "c"),
			t.Comment(2, 1, 1, "Ada", "one"), t.Comment(2, 2, 2, "Ada", "two"),
		}, ""},
	} {
		data := book(nil, t.Sheet{Name: "S", Records: c.records})
		without, _ := list(mustExtract(tt, data, nil))
		with, empty := list(mustExtract(tt, data, &gofastcore.Options{Cells: true}))
		if c.with != "" && strings.Join(with, "\n") != c.with {
			tt.Errorf("%s: with Options.Cells\n%s\nwant\n%s", c.name, strings.Join(with, "\n"), c.with)
		}
		// The blocks without the option are, in order, among those with
		// it, and every other block is a table of cells that show
		// nothing.
		next, added := 0, 0
		for i, b := range with {
			switch {
			case next < len(without) && b == without[next]:
				next++
			case empty[i]:
				added++
			default:
				tt.Errorf("%s: block %d with Options.Cells, %s, is not the next without it and not a table of cells that show nothing", c.name, i, b)
			}
		}
		if next != len(without) || added == 0 {
			tt.Errorf("%s: %d of the %d blocks without Options.Cells stand in their order with it, %d tables added\nwithout\n%s\nwith\n%s",
				c.name, next, len(without), added, strings.Join(without, "\n"), strings.Join(with, "\n"))
		}
	}
}
