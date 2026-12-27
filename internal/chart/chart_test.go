// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package chart

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/limittest"
)

// A chart's table the text limit falls in keeps as many rows as there is
// room for: a row that is not given takes nothing from what the rows
// before it may hold, neither its text nor its cells. The rows past the
// cut took the room of their cells before, and left less for the text of
// the rows that were given. What is taken is the cost of what is given.
func TestBlocksKeepTheRowsThatFit(t *testing.T) {
	var labels, values []string
	for i := range 60 {
		labels = append(labels, fmt.Sprintf("%d %s", i, strings.Repeat("a long label ", 8)))
		values = append(values, fmt.Sprint(i))
	}
	c := &Chart{Series: []Series{{Name: "Sales", Cats: [][]string{labels}, Vals: [][]string{values}, CatRef: "Data!$A$2:$A$61", ValRefs: []string{"Data!$B$2:$B$61"}}}}
	whole, taken, cut := c.Blocks(nil, "")
	if len(whole) != 1 || cut {
		t.Fatalf("%d blocks, cut %v", len(whole), cut)
	}
	head := int64(0)
	for _, v := range whole[0].Attrs {
		head += int64(len(v))
	}
	for _, l := range whole[0].Table.ColLocs {
		head += int64(len(l.Range))
	}
	all := whole[0].Table.Rows
	cost := func(rows int) int64 {
		return head + limittest.TableCost(&gofastcore.Table{Rows: all[:rows]})
	}
	if want := cost(len(all)); taken != want {
		t.Errorf("%d bytes taken with no limit, want %d", taken, want)
	}
	for limit := int64(1); limit < taken; limit += 13 {
		_, budget := gofastcore.WithTextBudgetFor(context.Background(), gofastcore.Limits{MaxTextBytes: limit}, 0)
		blocks, part, cut := c.Blocks(budget, "")
		rows, places := 0, 0
		if len(blocks) > 0 {
			rows, places = len(blocks[0].Table.Rows), len(blocks[0].Table.ColLocs)
		}
		if !cut || !budget.Spent() {
			t.Fatalf("limit %d of %d: cut %v, the budget spent %v", limit, taken, cut, budget.Spent())
		}
		if rows > 0 && (part != cost(rows) || places != 2) || rows == 0 && part != 0 {
			t.Fatalf("limit %d: %d rows given, %d bytes taken, %d columns with their cells", limit, rows, part, places)
		}
		if rows > 0 && cost(rows) > limit || rows < len(all) && cost(rows+1) <= limit {
			t.Fatalf("limit %d: %d rows given, which take %d; one more takes %d", limit, rows, cost(rows), cost(min(rows+1, len(all))))
		}
	}
}
