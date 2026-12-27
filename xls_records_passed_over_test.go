// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// shownTables lists the tables of a document that show something: the
// part, the range and the rows.
func shownTables(doc *gofastcore.Document) string {
	var tables []string
	for i := range doc.Parts {
		for _, b := range doc.Parts[i].Blocks {
			if b.Table == nil {
				continue
			}
			shows := false
			for _, row := range b.Table.Rows {
				for _, cell := range row {
					shows = shows || cell != ""
				}
			}
			if shows {
				tables = append(tables, fmt.Sprintf("%d %s %q", i+1, b.Loc.Range, b.Table.Rows))
			}
		}
	}
	return strings.Join(tables, "; ")
}

// Two malformed forms of a sheet's records are passed over, as before,
// and flagged: a String record where no formula awaits one ([MS-XLS]
// 2.4.268: it gives the result of the formula before it), and a record
// of a cell that is shorter than the part every record of its kind has
// ([MS-XLS] 2.4: the row, the column and the format of the cell, and
// what its kind holds after them). Each kind is counted in an
// input.repaired of the document, the same with or without
// Options.Cells, and the text and the tables are those of the workbook
// without the record.
func TestRecordsPassedOverAreFlagged(tt *testing.T) {
	var (
		str = func(text string) []byte { return t.Rec(0x0207, t.Str(text)...) }
		// short is the first n bytes of the body of a record, as a record.
		short = func(record []byte, n int) []byte {
			return t.Rec(uint16(record[0])|uint16(record[1])<<8, record[4:4+n]...)
		}
		mulBlank = t.Rec(0x00BE, t.U16(11, 0, xfGeneral, 0)...)
		rstring  = t.Rec(0x00D6, t.Cat(t.U16(10, 0, xfGeneral), t.Str("r"), []byte{0})...)
		number   = [8]byte{0, 0, 0, 0, 0, 0, 0x1C, 0x40} // 7
		stray    = "1 String record follows no formula that awaits its result of text: the record gives the result of no cell, and is passed over"
		strays   = func(n int) string {
			return fmt.Sprintf("%d String records follow no formula that awaits its result of text: such a record gives the result of no cell, and is passed over", n)
		}
		one    = "1 record of a cell is shorter than the part every record of its kind has: the record is passed over, and no cell is read from it"
		shorts = func(n int) string {
			return fmt.Sprintf("%d records of cells are shorter than the part every record of their kind has: such a record is passed over, and no cell is read from it", n)
		}
		general = [][]byte{t.Font5("Arial"), t.XF5(0, 0)}
		sst     = [][]byte{t.SST(t.Plain("s")...)}
	)
	book5 := func(records ...[]byte) []byte {
		return cfbtest.Compound(map[string][]byte{"Book": t.Workbook5(general, t.Sheet{Name: "S", Records: records})})
	}
	sheet := func(records ...[]byte) []byte { return book(sst, t.Sheet{Name: "S", Records: records}) }
	a, b := t.Label(0, 0, xfGeneral, "a"), t.Label(1, 0, xfGeneral, "b")
	// A sheet whose last record of a cell is cut by the end of the
	// stream: the sheet's EOF record (4 bytes) and 10 of the 14 bytes of
	// the Number record are not there.
	cut := t.Workbook(append(append([][]byte(nil), styles...), sst...), t.Sheet{Name: "S", Records: [][]byte{a, t.Number(1, 0, xfGeneral, 5)}})
	for _, c := range []struct {
		name    string
		data    []byte
		tables  string
		repairs string
	}{
		{"a String record with no formula before it", sheet(a, str("x"), b), `1 A1:A2 [["a"] ["b"]]`, stray},
		{"a String record after a formula whose result is a number", sheet(a, t.Formula(1, 0, xfGeneral, 7), str("x")), `1 A1:A2 [["a"] ["7"]]`, stray},
		{"a String record after a formula's String record, and after a truth value, an error and the empty string", sheet(
			t.FormulaString(0, 0, xfGeneral, "a"), str("x"), t.FormulaBool(1, 0, xfGeneral, true), str("y"),
			t.FormulaError(2, 0, xfGeneral, 7), str("z"), t.FormulaEmpty(3, 0, xfGeneral), str("w"),
		), `1 A1:A3 [["a"] ["TRUE"] ["#DIV/0!"]]`, strays(4)},
		{"a String record with no formula before it, Excel 5", book5(
			t.Label5(0, 0, 0, "a"), t.Rec(0x0207, t.Cat(t.U16(1), []byte("x"))...),
		), `1 A1:A1 [["a"]]`, stray},
		{"String records on two sheets", book(nil,
			t.Sheet{Name: "S", Records: [][]byte{a, str("x")}}, t.Sheet{Name: "T", Records: [][]byte{str("y"), b}},
		), `1 A1:A1 [["a"]]; 2 A2:A2 [["b"]]`, strays(2)},
		{"a short Number record", sheet(a, short(t.Number(1, 0, xfGeneral, 5), 13), b), `1 A1:A2 [["a"] ["b"]]`, one},
		{"a Number record that holds only its cell", sheet(a, short(t.Number(1, 1, xfGeneral, 5), 6)), `1 A1:A1 [["a"]]`, one},
		{"a short record of each kind", sheet(a,
			short(t.Number(2, 0, xfGeneral, 5), 13), short(t.RKInt(2, 0, xfGeneral, 5, false), 9), short(t.MulRK(2, 0, xfGeneral, 5), 11),
			short(t.LabelSST(2, 0, xfGeneral, 0), 9), short(t.Label(2, 0, xfGeneral, ""), 8), short(t.Bool(2, 0, xfGeneral, true), 7),
			short(t.FormulaTokens(2, 0, xfGeneral, 7, t.PtgInt(7)), 13), short(t.FormulaRecord(0x0206, 2, 0, xfGeneral, number, t.PtgInt(7)), 13),
			short(t.FormulaRecord(0x0406, 2, 0, xfGeneral, number, t.PtgInt(7)), 5), short(t.Blank(2, 0, xfGeneral), 5),
			short(mulBlank, 7), short(rstring, 8), short(t.Number(2, 0, xfGeneral, 5), 0), b,
		), `1 A1:A2 [["a"] ["b"]]`, shorts(13)},
		{"a short record, Excel 5", book5(
			t.Label5(0, 0, 0, "a"), short(t.Label5(1, 0, 0, ""), 7), short(t.Number(1, 0, 0, 5), 13),
		), `1 A1:A1 [["a"]]`, shorts(2)},
		{"both, on two sheets", book(nil,
			t.Sheet{Name: "S", Records: [][]byte{a, str("x"), short(t.Number(1, 0, xfGeneral, 5), 13)}},
			t.Sheet{Name: "T", Records: [][]byte{short(t.Blank(1, 0, xfGeneral), 4), b, short(t.RKInt(2, 0, xfGeneral, 5, false), 9)}},
		), `1 A1:A1 [["a"]]; 2 A2:A2 [["b"]]`, stray + "; " + shorts(3)},
		// A short Formula record that states a result of text would have
		// had a String record: the String record awaits no formula.
		{"a short Formula record and its String record", sheet(a,
			short(t.FormulaString(1, 0, xfGeneral, "x"), 13), str("x"),
		), `1 A1:A1 [["a"]]`, stray + "; " + one},
		// What the format allows is not flagged: the records at their
		// least length, a text that is empty, and in Excel 5 the record of
		// an empty text, which has no byte of flags.
		{"whole records", sheet(a,
			t.Number(1, 0, xfGeneral, 5), t.RKInt(2, 0, xfGeneral, 6, false), t.MulRK(3, 0, xfGeneral, 7), t.LabelSST(4, 0, xfGeneral, 0),
			t.Label(5, 0, xfGeneral, ""), t.Bool(6, 0, xfGeneral, true), t.Blank(7, 0, xfGeneral), mulBlank, rstring,
			short(t.FormulaTokens(8, 0, xfGeneral, 9, nil), 22), t.FormulaString(9, 0, xfGeneral, "t"),
		), `1 A1:A5 [["a"] ["5"] ["6"] ["7"] ["s"]]; 1 A7:A7 [["TRUE"]]; 1 A9:A11 [["9"] ["t"] ["r"]]`, ""},
		{"whole records, Excel 5", book5(
			t.Label5(0, 0, 0, "a"), t.Label5(1, 0, 0, ""), t.Number(2, 0, 0, 5), t.Formula5String(3, 0, 0, "t", t.PtgInt(9)),
		), `1 A1:A1 [["a"]]; 1 A3:A4 [["5"] ["t"]]`, ""},
		// A record that the end of the stream cuts is not said to be
		// short: the sheet is said to be cut off.
		{"the sheet breaks off in a record", t.BookFile(cut[:len(cut)-4-10]), `1 A1:A1 [["a"]]`, ""},
	} {
		for _, cells := range []bool{false, true} {
			doc := mustExtract(tt, c.data, &gofastcore.Options{Cells: cells})
			if got := strings.Join(repairs(doc), "\n"); got != c.repairs {
				tt.Errorf("%s, Cells %v: input.repaired\n%s\nwant\n%s", c.name, cells, got, c.repairs)
			}
			if got := shownTables(doc); got != c.tables {
				tt.Errorf("%s, Cells %v: tables\n%s\nwant\n%s", c.name, cells, got, c.tables)
			}
			_, failed := warning(doc.Parts[0].Warnings, gofastcore.WarnPartFailed)
			if want := strings.HasPrefix(c.name, "the sheet breaks off"); failed != want {
				tt.Errorf("%s, Cells %v: part.failed %v, want %v", c.name, cells, failed, want)
			}
		}
	}
}

// The records passed over are counted, not listed: a sheet with a great
// many of them gives one warning of each kind, with the count, and the
// document is no larger for them.
func TestRecordsPassedOverAreCountedNotListed(tt *testing.T) {
	const n = 200000
	records := [][]byte{t.Label(0, 0, xfGeneral, "a")}
	stray, short := t.Rec(0x0207, t.Str("x")...), t.Rec(0x0203, t.U16(1, 0, xfGeneral)...)
	records = append(records, bytes.Repeat(stray, n), bytes.Repeat(short, n))
	few := mustExtract(tt, book(nil, t.Sheet{Name: "S", Records: [][]byte{records[0], stray, stray, short, short}}), &gofastcore.Options{Cells: true})
	doc := mustExtract(tt, book(nil, t.Sheet{Name: "S", Records: records}), &gofastcore.Options{Cells: true})
	want := "200000 String records follow no formula that awaits its result of text: such a record gives the result of no cell, and is passed over; " +
		"200000 records of cells are shorter than the part every record of their kind has: such a record is passed over, and no cell is read from it"
	if got := strings.Join(repairs(doc), "\n"); got != want {
		tt.Errorf("input.repaired\n%s\nwant\n%s", got, want)
	}
	if len(doc.Warnings) != len(few.Warnings) || len(doc.Parts[0].Warnings) != len(few.Parts[0].Warnings) || len(doc.Parts[0].Blocks) != len(few.Parts[0].Blocks) {
		tt.Errorf("%d warnings, %d of the sheet and %d blocks; with two records of each kind %d, %d and %d",
			len(doc.Warnings), len(doc.Parts[0].Warnings), len(doc.Parts[0].Blocks), len(few.Warnings), len(few.Parts[0].Warnings), len(few.Parts[0].Blocks))
	}
	data := book(nil, t.Sheet{Name: "S", Records: records})
	opts := &gofastcore.Options{Cells: true}
	if allocs := testing.AllocsPerRun(3, func() { mustExtract(tt, data, opts) }); allocs > 2000 {
		tt.Errorf("%.0f allocations to read %d records that are passed over: they are to be counted, not kept", allocs, 2*n)
	}
}
