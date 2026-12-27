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

// entriesOf lists the entries of the tables' cells: the table's range,
// the cell's place in it, and what the entry holds.
func entriesOf(doc *gofastcore.Document) []string {
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		if b.Table == nil {
			continue
		}
		for _, d := range b.Table.Cells {
			got = append(got, fmt.Sprintf("%s %d,%d href=%q formula=%q type=%s value=%q", b.Loc.Range, d.Row, d.Col, d.Href, d.Formula, d.Type, d.Value))
		}
	}
	return got
}

// A link on a cell that shows nothing is in the cell's entry, as the
// link of a cell with text is in its own: with Options.Cells, which
// gives the entry, and Options.Spans, which gives links, as in
// go-fast-ooxml. In a table of cells with text (B2), in a table of cells
// that show nothing (A5, A6: a link of each, and of a range too large to
// be spread over its cells, C9), for a formula and for a number its
// format shows as nothing. A cell that shows nothing and has a link and
// nothing else (an empty cell, E1; text that is empty, F1) has no entry,
// with any options, as in go-fast-ooxml.
func TestLinkOfCellThatShowsNothing(tt *testing.T) {
	data := book(nil, t.Sheet{Name: "S", Records: [][]byte{
		t.Label(0, 0, xfGeneral, "a"), t.Label(0, 1, xfGeneral, "b"), t.Blank(0, 4, xfGeneral), t.Label(0, 5, xfGeneral, ""),
		t.Label(1, 0, xfGeneral, "c"), t.FormulaEmpty(1, 1, xfGeneral),
		t.FormulaEmpty(4, 0, xfGeneral), t.Number(5, 0, xfNothing, 0),
		t.FormulaString(8, 2, xfGeneral, ""),
		t.HLinkURL([4]uint16{0, 0, 0, 0}, "https://example.com/a", ""),
		t.HLinkURL([4]uint16{1, 1, 1, 1}, "https://example.com/b", ""),
		t.HLinkURL([4]uint16{0, 0, 4, 5}, "https://example.com/e", ""),
		t.HLinkPlace([4]uint16{4, 4, 0, 0}, "S!A1"),
		t.HLinkURL([4]uint16{5, 5, 0, 0}, "https://example.com/zero", "part"),
		t.HLinkURL([4]uint16{8, 107, 2, 101}, "https://example.com/wide", ""),
	}})
	const (
		a  = `A1:B2 0,0 href="https://example.com/a" formula="" type= value=""`
		b  = `A1:B2 1,1 href=%q formula="1" type=text value=""`
		a5 = `A5:A6 0,0 href=%q formula="1" type=text value=""`
		a6 = `A5:A6 1,0 href=%q formula="" type=number value="0"`
		c9 = `C9:C9 0,0 href=%q formula="1" type=text value=""`
	)
	for _, c := range []struct {
		opts gofastcore.Options
		want []string
	}{
		{gofastcore.Options{}, nil},
		{gofastcore.Options{Spans: true}, []string{a}},
		{gofastcore.Options{Cells: true}, []string{fmt.Sprintf(b, ""), fmt.Sprintf(a5, ""), fmt.Sprintf(a6, ""), fmt.Sprintf(c9, "")}},
		{gofastcore.Options{Cells: true, Spans: true}, []string{a, fmt.Sprintf(b, "https://example.com/b"), fmt.Sprintf(a5, "#S!A1"),
			fmt.Sprintf(a6, "https://example.com/zero#part"), fmt.Sprintf(c9, "https://example.com/wide")}},
	} {
		got := entriesOf(mustExtract(tt, data, &c.opts))
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
			tt.Errorf("Cells %v, Spans %v:\n%s\nwant\n%s", c.opts.Cells, c.opts.Spans, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
		}
	}
}

// The link in the entry of a cell that shows nothing takes from the
// text budget, as the rest of the entry does: the least budget that
// holds a sheet of one such cell is larger by the link's length with
// the link than without.
func TestLinkOfCellThatShowsNothingIsCharged(tt *testing.T) {
	const href = "https://example.com/" + "0123456789012345678901234567890123456789"
	least := func(records [][]byte, opts gofastcore.Options) int {
		data := book(nil, t.Sheet{Name: "S", Records: records})
		for n := 1; n < 4096; n++ {
			opts.Limits = gofastcore.Limits{MaxTextBytes: int64(n)}
			doc := mustExtract(tt, data, &opts)
			if _, cut := warning(doc.Parts[0].Warnings, gofastcore.WarnLimitExceeded); cut {
				continue
			}
			got := entriesOf(doc)
			if len(got) != 1 || strings.Contains(got[0], "example") != opts.Spans {
				tt.Fatalf("Spans %v, budget %d: %q", opts.Spans, n, got)
			}
			return n
		}
		tt.Fatalf("no budget below 4096 holds the sheet")
		return 0
	}
	for name, records := range map[string][][]byte{
		"outside every table": {t.FormulaEmpty(3, 1, xfGeneral), t.HLinkURL([4]uint16{3, 3, 1, 1}, href, "")},
		"in a table":          {t.Label(2, 0, xfGeneral, "a"), t.Label(2, 1, xfGeneral, "b"), t.Label(3, 0, xfGeneral, "c"), t.FormulaEmpty(3, 1, xfGeneral), t.HLinkURL([4]uint16{3, 3, 1, 1}, href, "")},
	} {
		without := least(records, gofastcore.Options{Cells: true})
		with := least(records, gofastcore.Options{Cells: true, Spans: true})
		if with != without+len(href) {
			tt.Errorf("%s: the least budget is %d with the link and %d without, want %d more", name, with, without, len(href))
		}
	}
}
