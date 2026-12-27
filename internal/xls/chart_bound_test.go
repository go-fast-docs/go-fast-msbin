// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package xls

import (
	"context"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// The cells kept for one chart are bounded (maxChartCells): those of a
// Microsoft Graph datasheet, and those a series names, looked up in their
// sheet. A chart that some were left out of says so, once, and one at the
// bound says nothing; a cell written again is no further cell.
func TestChartCellsBound(tt *testing.T) {
	old := maxChartCells
	maxChartCells = 32
	defer func() { maxChartCells = old }()

	bars := t.ChartType(0x1017, t.U16(0, 150, 0), false)
	graph := func(rows, cols uint16) []byte { // a datasheet, its names in the first row and column
		var records [][]byte
		for r := range rows {
			for c := range cols {
				records = append(records, t.Rec(0x0003, t.Cat(t.U16(r, c), []byte{0, 0, 0}, t.F64(7))...))
			}
		}
		records = append(records, records[0], t.Rec(0x1002, make([]byte, 16)...), t.Rec(0x1033), bars, t.Rec(0x1034))
		return t.Workbook(nil, t.Sheet{Name: "Graph", Kind: 2, Records: records})
	}
	ranges := func(rows uint16) []byte { // a series whose values are the last of four columns
		var records [][]byte
		for r := range rows {
			records = append(records, t.MulRK(r, 0, 0, 7, 7, 7, 7))
		}
		records = append(records, t.RKInt(0, 0, 0, 7, false), t.MsoDrawing(t.ArtShape(1, 20, 0)), t.Obj(5, 1),
			t.Chart([][]byte{t.ChartSeries("S", t.PtgArea3d(0, 0, rows-1, 0, 3), nil), bars}))
		return t.Workbook([][]byte{t.SupBookSelf(1), t.ExternSheet([3]uint16{0, 0, 0}), t.DrawingGroup()}, t.Sheet{Name: "Data", Records: records})
	}
	for _, c := range []struct {
		name string
		data []byte
		kept int // cells of the chart's table that show the value
		cut  bool
	}{
		{"datasheet at the bound", graph(8, 4), 31, false},
		{"datasheet over it", graph(9, 4), 31, true},
		{"cells looked up, at the bound", ranges(8), 8, false},
		{"cells looked up, over it", ranges(12), 8, true},
	} {
		part := Open(c.data, &gofastcore.Options{}, Config{MaxCells: 1 << 20}).Read(context.Background(), 0).Part
		kept := 0
		for _, b := range part.Blocks {
			if b.Attrs[gofastcore.AttrRole] == gofastcore.RoleChart && b.Table != nil {
				for _, row := range b.Table.Rows {
					for _, cell := range row {
						if cell == "7" {
							kept++
						}
					}
				}
			}
		}
		said := 0
		for _, w := range part.Warnings {
			if w.Code == gofastcore.WarnLimitExceeded && strings.Contains(w.Message, "charts holding more than") && strings.Contains(w.Message, "(1 chart)") {
				said++
			}
		}
		if kept != c.kept || said != map[bool]int{true: 1}[c.cut] {
			tt.Errorf("%s: %d cells, want %d; said %d times: %+v", c.name, kept, c.kept, said, part.Warnings)
		}
	}
}
