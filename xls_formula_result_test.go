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

// repairs gives the messages of a document's input.repaired warnings;
// the kinds of one document are in one warning, joined.
func repairs(doc *gofastcore.Document) []string {
	var got []string
	for _, w := range doc.Warnings {
		if w.Code == gofastcore.WarnInputRepaired {
			if w.Severity != gofastcore.SeverityWarning {
				got = append(got, "severity "+string(w.Severity))
			}
			got = append(got, w.Message)
		}
	}
	return got
}

// A Formula record that states no result that can be read is read as
// written and flagged: one whose result is text with no String record
// after it, before the next formula or the end of the sheet, and one
// whose result is of no kind the format has ([MS-XLS] 2.5.133: the byte
// is 0 to 3). The cell shows nothing, with and without Options.Cells;
// with it, the cell keeps its formula in an entry with no type and no
// value, as the file states no result and none is made up. Each kind is
// counted in an input.repaired of the document, the same with or without
// Options.Cells. In the Formula record of Excel 97 and later, in those
// Excel 3 and 4 numbered, and in a workbook of Excel 5.
func TestFormulaWithNoResultThatCanBeRead(tt *testing.T) {
	var (
		text = [8]byte{0, 0, 0, 0, 0, 0, 0xFF, 0xFF}
		bad  = func(kind byte) [8]byte { return [8]byte{kind, 0, 1, 0, 0, 0, 0xFF, 0xFF} }
		f    = func(row, col uint16, result [8]byte, rgce []byte) []byte {
			return t.FormulaRecord(0x0006, row, col, xfGeneral, result, rgce)
		}
		one     = "1 formula states a result of text and no String record follows it: the file gives no result for such a cell, which is read as showing nothing"
		two     = "2 formulas state a result of text and no String record follows them: the file gives no result for such a cell, which is read as showing nothing"
		kind    = "1 formula states a result of no kind the format has (a number, text, a truth value, an error or the empty string): the file gives no result for such a cell, which is read as showing nothing"
		kinds   = "2 formulas state a result of no kind the format has (a number, text, a truth value, an error or the empty string): the file gives no result for such a cell, which is read as showing nothing"
		shared  = t.ShrFmla(0, 1, 0, 0, t.Cat(t.PtgRefN(0, 1, true, true), t.PtgInt(2), t.PtgOp(0x03)))
		general = [][]byte{t.Font5("Arial"), t.XF5(0, 0)}
	)
	book5 := func(records ...[]byte) []byte {
		return cfbtest.Compound(map[string][]byte{"Book": t.Workbook5(general, t.Sheet{Name: "S", Records: records})})
	}
	cut := t.Workbook(styles, t.Sheet{Name: "S", Records: [][]byte{t.Label(0, 0, xfGeneral, "a"), f(0, 1, text, t.PtgInt(7))}})
	for _, c := range []struct {
		name    string
		data    []byte
		tables  string // the tables without Options.Cells: range and rows
		entries string // the entries with it
		repairs string
	}{
		{"text, then another formula", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.Label(0, 0, xfGeneral, "a"), f(0, 1, text, t.PtgInt(7)), t.FormulaTokens(0, 2, xfGeneral, 8, t.PtgInt(8)),
		}}), `A1:A1 [["a"]]; C1:C1 [["8"]]`,
			`B1:B1 0,0 href="" formula="7" type= value=""; C1:C1 0,0 href="" formula="8" type=number value=""`, one},
		{"text, at the end of the sheet", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.Label(0, 0, xfGeneral, "a"), t.Label(1, 0, xfGeneral, "b"), t.Label(0, 1, xfGeneral, "c"), f(1, 1, text, t.PtgInt(7)),
		}}), `A1:B2 [["a" "c"] ["b" ""]]`, `A1:B2 1,1 href="" formula="7" type= value=""`, one},
		{"text twice, the first with a shared formula, and cells between", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			f(0, 0, text, t.PtgExp(0, 0)), shared, t.Number(0, 1, xfGeneral, 5), f(1, 0, text, t.PtgExp(0, 0)), t.Number(1, 1, xfGeneral, 6),
		}}), `B1:B2 [["5"] ["6"]]`,
			`A1:A2 0,0 href="" formula="B1+2" type= value=""; A1:A2 1,0 href="" formula="B2+2" type= value=""; B1:B2 0,0 href="" formula="" type=number value=""; B1:B2 1,0 href="" formula="" type=number value=""`, two},
		{"no kind of result", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			f(0, 0, bad(4), t.PtgInt(7)), f(1, 0, bad(0xFF), t.PtgInt(8)), t.Label(2, 0, xfGeneral, "a"),
		}}), `A3:A3 [["a"]]`, `A1:A2 0,0 href="" formula="7" type= value=""; A1:A2 1,0 href="" formula="8" type= value=""`, kinds},
		{"no kind of result, the formula shared", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			f(0, 0, bad(9), t.PtgExp(0, 0)), shared, t.Number(0, 1, xfGeneral, 5),
		}}), `B1:B1 [["5"]]`, `A1:A1 0,0 href="" formula="B1+2" type= value=""; B1:B1 0,0 href="" formula="" type=number value=""`, kind},
		{"no kind of result, a shared formula that does not come", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			f(0, 0, bad(9), t.PtgExp(0, 0)), t.Number(0, 1, xfGeneral, 5),
		}}), `B1:B1 [["5"]]`, `B1:B1 0,0 href="" formula="" type=number value=""`, kind},
		{"both, on two sheets", book(nil,
			t.Sheet{Name: "S", Records: [][]byte{f(0, 0, text, t.PtgInt(7)), f(1, 0, bad(4), t.PtgInt(8))}},
			t.Sheet{Name: "T", Records: [][]byte{f(0, 0, text, t.PtgInt(7)), t.FormulaString(1, 0, xfGeneral, "x")}},
		), `A2:A2 [["x"]]`, `A1:A2 0,0 href="" formula="7" type= value=""; A1:A2 1,0 href="" formula="8" type= value=""`, two + "; " + kind},
		{"as Excel 3 numbered the record", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.FormulaRecord(0x0206, 0, 0, xfGeneral, text, t.PtgInt(7)), t.FormulaRecord(0x0206, 1, 0, xfGeneral, bad(4), t.PtgInt(8)), t.Label(1, 1, xfGeneral, "a"),
		}}), `B2:B2 [["a"]]`, `A1:A2 0,0 href="" formula="7" type= value=""; A1:A2 1,0 href="" formula="8" type= value=""`, one + "; " + kind},
		{"as Excel 4 numbered the record", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.FormulaRecord(0x0406, 0, 0, xfGeneral, bad(4), t.PtgInt(8)), t.FormulaRecord(0x0406, 1, 0, xfGeneral, text, t.PtgInt(7)),
		}}), ``, `A1:A2 0,0 href="" formula="8" type= value=""; A1:A2 1,0 href="" formula="7" type= value=""`, one + "; " + kind},
		{"Excel 5", book5(t.Label5(0, 0, 0, "a"), t.FormulaRecord(0x0006, 0, 1, 0, text, t.PtgInt(7)), t.FormulaRecord(0x0006, 0, 2, 0, bad(4), t.PtgInt(8)),
			t.Formula5String(0, 3, 0, "d", t.PtgInt(9))),
			`A1:A1 [["a"]]; D1:D1 [["d"]]`, `B1:C1 0,0 href="" formula="7" type= value=""; B1:C1 0,1 href="" formula="8" type= value=""; D1:D1 0,0 href="" formula="9" type=text value=""`, one + "; " + kind},
		// What the format allows is not flagged: each kind of result, the
		// String record after a shared formula.
		{"results the format has", book(nil, t.Sheet{Name: "S", Records: [][]byte{
			t.FormulaString(0, 0, xfGeneral, "s"), t.FormulaBool(0, 1, xfGeneral, true), t.FormulaError(0, 2, xfGeneral, 7), t.FormulaEmpty(0, 3, xfGeneral),
			t.Formula(0, 4, xfGeneral, 2), t.FormulaTokensString(1, 0, xfGeneral, "t", t.PtgExp(1, 0), t.ShrFmla(1, 1, 0, 0, t.PtgInt(3))),
		}}), `A1:C2 [["s" "TRUE" "#DIV/0!"] ["t" "" ""]]; E1:E1 [["2"]]`, "-", ""},
		// A sheet that breaks off after the formula may have lost its
		// String record: it is said to be cut off, not to lack one.
		{"the sheet breaks off", t.BookFile(cut[:len(cut)-4]), `A1:A1 [["a"]]`, "-", ""},
	} {
		for _, cells := range []bool{false, true} {
			doc := mustExtract(tt, c.data, &gofastcore.Options{Cells: cells})
			if got := strings.Join(repairs(doc), "\n"); got != c.repairs {
				tt.Errorf("%s, Cells %v: input.repaired\n%s\nwant\n%s", c.name, cells, got, c.repairs)
			}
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
						tables = append(tables, fmt.Sprintf("%s %q", b.Loc.Range, b.Table.Rows))
					}
				}
			}
			if got := strings.Join(tables, "; "); got != c.tables {
				tt.Errorf("%s, Cells %v: tables\n%s\nwant\n%s", c.name, cells, got, c.tables)
			}
			if got := strings.Join(entriesOf(doc), "; "); cells && c.entries != "-" && got != c.entries {
				tt.Errorf("%s: entries\n%s\nwant\n%s", c.name, got, c.entries)
			} else if !cells && got != "" {
				tt.Errorf("%s: entries without Options.Cells: %s", c.name, got)
			}
		}
	}
}
