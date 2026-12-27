// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"fmt"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// The messages of a data validation, of any kind, are attribute notes at
// the cells it is for, as go-fast-ooxml gives a .xlsx file's: one for
// each of the input message's title and text and the error message's
// title and text, the attribute's name (promptTitle, prompt, errorTitle,
// error) in "attribute", the ranges in Loc.Range. A message on a cell of
// a table follows that table.
func TestValidationMessages(tt *testing.T) {
	recs := [][]byte{
		t.MulRK(0, 0, xfGeneral, 1, 2, 3), t.MulRK(1, 0, xfGeneral, 4, 5, 6),
		// Whole numbers, with all four texts, for B2 and A1:A2.
		t.DV(1, [4]string{"Count", "Not a count", "Type a whole number.", "Whole numbers only."}, [4]uint16{1, 1, 1, 1}, [4]uint16{0, 1, 0, 0}),
		// A list with a prompt only; and a rule with no text.
		t.DVList([][4]uint16{{0, 0, 2, 2}}, []string{"yes", "no"}, nil, false),
		t.DV(3, [4]string{"", "", "Pick one.", ""}, [4]uint16{0, 0, 2, 2}),
		t.DV(1, [4]string{}, [4]uint16{0, 0, 1, 1}),
	}
	doc := mustExtract(tt, book(nil, t.Sheet{Name: "S", Records: recs}), nil)
	var got []string
	for i, b := range doc.Parts[0].Blocks {
		switch {
		case b.Kind == gofastcore.KindTable:
			got = append(got, fmt.Sprintf("%d table", i))
		case b.Kind == gofastcore.KindNote:
			got = append(got, fmt.Sprintf("%d %s %s %s %q", i, b.Attrs[gofastcore.AttrNoteType], b.Attrs["attribute"], b.Loc.Range, b.Text))
		}
	}
	want := []string{
		"0 table",
		`1 attribute promptTitle B2 A1:A2 "Count"`,
		`2 attribute prompt B2 A1:A2 "Type a whole number."`,
		`3 attribute errorTitle B2 A1:A2 "Not a count"`,
		`4 attribute error B2 A1:A2 "Whole numbers only."`,
		`5 choices  C1 "yes\nno"`,
		`6 attribute prompt C1 "Pick one."`,
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		tt.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// A message of a validation is an attribute of the cells it is for, and
// its note carries what the file declares of them, as the cells' content
// does: hidden on a hidden sheet (as every block of the sheet), and
// hidden where every cell it is for is in a hidden row or a hidden
// column (as the table's region over those cells, and as the note of a
// list's choices). A message for cells of which some are shown is given
// as shown; the note sets no reason of its own.
func TestValidationMessagesOfHiddenCells(tt *testing.T) {
	recs := [][]byte{
		t.Row(1, true), t.ColInfo(3, 3, true),
		t.MulRK(0, 0, xfGeneral, 1, 2, 3, 4), t.MulRK(1, 0, xfGeneral, 5, 6, 7, 8), t.MulRK(2, 0, xfGeneral, 9, 10, 11, 12),
		t.DV(1, [4]string{"", "", "shown cell", ""}, [4]uint16{0, 0, 0, 0}),
		t.DV(1, [4]string{"", "", "hidden row", "refused"}, [4]uint16{1, 1, 0, 1}),
		t.DV(1, [4]string{"", "", "hidden column", ""}, [4]uint16{0, 2, 3, 3}),
		t.DV(1, [4]string{"", "", "hidden row and column", ""}, [4]uint16{1, 1, 2, 2}, [4]uint16{2, 2, 3, 3}),
		t.DV(1, [4]string{"", "", "partly hidden", ""}, [4]uint16{0, 1, 1, 1}),
		t.DV(1, [4]string{"", "", "one range hidden, one shown", ""}, [4]uint16{1, 1, 0, 0}, [4]uint16{2, 2, 2, 2}),
	}
	hidden := func(doc *gofastcore.Document) map[string]bool {
		got := map[string]bool{}
		for _, b := range doc.Parts[0].Blocks {
			if b.Kind == gofastcore.KindNote && b.Attrs[gofastcore.AttrNoteType] == gofastcore.NoteAttribute {
				got[b.Text] = b.Display&gofastcore.DisplayHidden != 0
				if b.Display&^gofastcore.DisplayHidden != 0 {
					tt.Errorf("%q: another reason: %v", b.Text, b.Display)
				}
			}
		}
		return got
	}
	doc := mustExtract(tt, book(nil, t.Sheet{Name: "S", Records: recs}), nil)
	want := map[string]bool{"shown cell": false, "hidden row": true, "refused": true, "hidden column": true,
		"hidden row and column": true, "partly hidden": false, "one range hidden, one shown": false}
	if got := hidden(doc); fmt.Sprint(got) != fmt.Sprint(want) {
		tt.Errorf("hidden: got\n%v\nwant\n%v", got, want)
	}
	// The content of the cells carries the same: the table's regions
	// over the hidden row and the hidden column.
	table := doc.Parts[0].Blocks[0].Table
	if table == nil || len(table.Display) != 2 {
		tt.Fatalf("the table's regions: %+v", doc.Parts[0].Blocks[0])
	}

	// On a hidden sheet every note is hidden, as every block is.
	doc = mustExtract(tt, book(nil, t.Sheet{Name: "S", State: 1, Records: recs}), nil)
	for text, is := range hidden(doc) {
		if !is {
			tt.Errorf("on a hidden sheet: %q is given as shown", text)
		}
	}
	if len(hidden(doc)) != len(want) {
		tt.Errorf("on a hidden sheet: %d notes, want %d", len(hidden(doc)), len(want))
	}
}
