// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// anld6 is how the label of a numbered paragraph of Word 6 or 95 is
// made: the format of its number (0 digits, 3 A, 4 a, 255 none), the
// text before and after it, its first number, and its flags (0x04: the
// numbers of the higher levels come first).
func anld6(nfc byte, before, after string, start, flags byte) []byte {
	a := make([]byte, 52)
	a[0], a[1], a[2], a[3] = nfc, byte(len(before)), byte(len(after)), flags
	a[6], a[7] = 0xFF, 0xFF // the paragraph's font
	a[10] = start
	copy(a[20:], before+after)
	return a
}

// list6 puts a paragraph in a list: 1 to 9 an outline level, 10 a
// numbered list, 11 bullets, 12 no label.
func list6(kind byte, a []byte) []byte {
	return t.Cat([]byte{13, kind, 12, byte(len(a))}, a)
}

// para6 is a paragraph: its text with the mark that ends it, its
// changes, its style, and how many of its first characters a tracked
// change removed.
type para6 struct {
	text    string
	papx    []byte
	istd    byte
	removed int
}

// doc6 makes the document of the paragraphs.
func doc6(paras []para6) t.Word6Doc {
	d := t.Word6Doc{Lid: 0x0409, Fonts: []string{"Times New Roman"}}
	for _, p := range paras {
		d.Text += p.text
		d.Paras = append(d.Paras, t.Word6Para{Len: len(p.text), Papx: p.papx, Istd: p.istd})
		if p.removed > 0 {
			d.Runs = append(d.Runs, t.Word6Run{Len: p.removed, Chpx: []byte{65, 1}})
		}
		if n := len(p.text) - p.removed; n > 0 {
			d.Runs = append(d.Runs, t.Word6Run{Len: n})
		}
	}
	return d
}

// labels6 reads the document and returns its paragraphs, each after its
// label, and the rows of its tables.
func labels6(tt *testing.T, d t.Word6Doc) []string {
	tt.Helper()
	var got []string
	for _, b := range word6(tt, d, nil) {
		switch {
		case b.Table != nil:
			for _, r := range b.Table.Rows {
				got = append(got, strings.Join(r, "|"))
			}
		case b.Kind == gofastcore.KindHeading || b.Kind == gofastcore.KindListItem || b.Kind == gofastcore.KindParagraph:
			got = append(got, strings.TrimSpace(b.Marker+" "+b.Text))
		}
	}
	return got
}

// headings6 are the styles of four levels of headings, numbered as Word
// numbers them: 1. then 1.1, 1.1.1 and so on, the first level from
// start.
func headings6(start byte) []t.Word6Style {
	return []t.Word6Style{
		{Sti: 1, Base: 0x0FFF, Papx: list6(1, anld6(0, "", ".", start, 0x04))},
		{Sti: 2, Base: 0x0FFF, Papx: list6(2, anld6(0, "", "", 1, 0x04))},
		{Sti: 3, Base: 0x0FFF, Papx: list6(3, anld6(0, ".", "", 1, 0x04))},
		{Sti: 4, Base: 0x0FFF, Papx: list6(4, anld6(0, ".", "", 1, 0x04))},
	}
}

// The headings of a document of Word 6 or 95 have the numbers Word
// counts for them: through the document, each level beginning again
// after one above it; a level that has had no heading as begun, from
// its style's first number; an empty heading as another; and one whose
// first characters a tracked change removed with a number the next has
// too.
func TestWord6HeadingNumbers(tt *testing.T) {
	for _, c := range []struct {
		name  string
		start byte
		paras []para6
		want  []string
	}{{"levels", 1, []para6{
		{"Introduction\r", nil, 1, 0},
		{"Text.\r", nil, 0, 0},
		{"\r", nil, 0, 0},
		{"Operations\r", nil, 1, 0},
		{"HTTP\r", nil, 2, 0},
		{"item\r", list6(10, anld6(0, "", ")", 1, 0)), 0, 0},
		{"Encoding\r", nil, 2, 0},
		{"Header\r", nil, 3, 0},
		{"Request\r", nil, 4, 0},
		{"Status\r", nil, 3, 0},
		{"Job\r", nil, 2, 0},
		{"Object\r", nil, 3, 0},
		{"Security\r", nil, 1, 0},
	}, []string{"1. Introduction", "Text.", "2. Operations", "2.1 HTTP", "1) item", "2.2 Encoding", "2.2.1 Header",
		"2.2.1.1 Request", "2.2.2 Status", "2.3 Job", "2.3.1 Object", "3. Security"}},
		{"no heading above", 14, []para6{
			{"Vector\r", nil, 3, 0},
			{"Field\r", nil, 4, 0},
			{"Medium\r", nil, 2, 0},
			{"Next\r", nil, 1, 0},
		}, []string{"14.1.1 Vector", "14.1.1.1 Field", "14.2 Medium", "15. Next"}},
		{"empty", 1, []para6{
			{"\r", nil, 1, 0},
			{"\r", nil, 1, 0},
			{"\r", nil, 2, 0},
			{"Interface\r", nil, 2, 0},
		}, []string{"2.2 Interface"}},
		{"removed", 1, []para6{
			{"Mapping\r", nil, 1, 0},
			{"Print\r", nil, 2, 0},
			{"02 - Receive\r", nil, 2, 5}, // its first characters are removed
			{"03 - Send\r", nil, 2, 5},
			{"gone\r", nil, 2, 5}, // removed as a whole
			{"Remove\r", nil, 2, 0},
			{"After\r", nil, 2, 0},
		}, []string{"1. Mapping", "1.1 Print", "1.2 Receive", "1.2 Send", "1.2 Remove", "1.3 After"}},
	} {
		d := doc6(c.paras)
		d.Styles = headings6(c.start)
		if got := labels6(tt, d); !reflect.DeepEqual(got, c.want) {
			tt.Errorf("%s: got\n%q\nwant\n%q", c.name, got, c.want)
		}
	}
}

// The outline levels of paragraphs that are no headings are a list,
// with the labels of the section's outline where it has one, whatever
// the paragraph says: an empty paragraph and one with no label do not
// end it, a paragraph with text does.
func TestWord6OutlineLists(tt *testing.T) {
	// 1. then a), as a section states them: sixteen bytes for each
	// level, four, and the texts.
	outline := func(restart byte) []byte {
		var b []byte
		for i := range 9 {
			nfc, after := byte(4), ")"
			if i == 0 {
				nfc, after = 0, "."
			}
			b = append(b, anld6(nfc, "", after, 1, 0)[:16]...)
		}
		b = append(b, restart, 0, 0, 0)
		return append(append(b, ".))))))))"...), make([]byte, 64-9)...)
	}
	own := anld6(0, "", "", 1, 0)
	paras := []para6{
		{"held\r", list6(1, own), 0, 0},
		{"add\r", list6(2, own), 0, 0},
		{"\r", nil, 0, 0},
		{"no label\r", list6(12, own), 0, 0},
		{"leave\r", list6(2, own), 0, 0},
		{"needs\r", list6(1, own), 0, 0},
		{"none\r", list6(2, own), 0, 0},
		{"Text.\r", nil, 0, 0},
		{"anew\r", list6(1, own), 0, 0},
	}
	d := doc6(paras)
	d.Sections = []t.Word6Section{{Outline: outline(0)}}
	if got, want := labels6(tt, d), []string{"1. held", "a) add", "no label", "b) leave", "2. needs", "a) none", "Text.", "1. anew"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("got\n%q\nwant\n%q", got, want)
	}
	// A section whose numbers begin again is not seen: no number. One
	// cut short is none, and the paragraph's own label is taken.
	d.Sections[0].Outline = outline(1)
	if got := labels6(tt, d); got[0] != "held" {
		tt.Errorf("restart: got %q", got)
	}
	d.Sections[0].Outline = outline(0)[:200]
	if got := labels6(tt, d); got[0] != "1 held" {
		tt.Errorf("cut: got %q", got)
	}
	// A numbered list inside the run is not seen: no number after it.
	d = doc6([]para6{paras[0], {"ten\r", list6(10, own), 0, 0}, paras[5], paras[7], paras[8]})
	if got, want := labels6(tt, d), []string{"1 held", "1 ten", "needs", "Text.", "1 anew"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("a list inside: got\n%q\nwant\n%q", got, want)
	}
}

// A numbered list goes on past what Word was not seen to do where that
// cannot change the number: the paragraph's first number is the next
// one, so that the list has it whether it goes on or begins again. An
// item a tracked change removed as a whole is not counted. A style's
// list is counted as a paragraph's own, whatever stands before it in
// the style.
func TestWord6NumberCertain(tt *testing.T) {
	d := doc6([]para6{
		{"one\r", list6(10, anld6(0, "3.", " ", 1, 0)), 0, 0},
		{"\r", nil, 0, 0},
		{"two\r", list6(10, anld6(0, "3.", " ", 2, 0)), 0, 0},
		{"three\r", list6(10, anld6(0, "3.", " ", 3, 0)), 0, 0},
		{"gone\r", list6(10, anld6(0, "3.", " ", 3, 0)), 0, 5},
		{"four\r", list6(10, anld6(0, "3.", " ", 3, 0)), 0, 0},
		{"Text.\r", nil, 0, 0},
		{"by style\r", nil, 1, 0},
		{"again\r", nil, 1, 0},
	})
	// The space between the lines (20), four bytes, before the list.
	d.Styles = []t.Word6Style{{Sti: 0x0FFE, Base: 0x0FFF,
		Papx: t.Cat([]byte{13, 10, 20, 0x10, 0xFF, 0, 0, 21, 0x78, 0, 12, 52}, anld6(0, "", ".", 1, 0))}}
	want := []string{"3.1 one", "3.2 two", "3.3 three", "3.4 four", "Text.", "1. by style", "2. again"}
	if got := labels6(tt, d); !reflect.DeepEqual(got, want) {
		tt.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// The rows of a table of Word 6 or 95 end where the file says a mark
// ends a row, not at an empty cell; a paragraph the file says is in a
// table is its cell's, the first of the first cell too.
func TestWord6TableRows(tt *testing.T) {
	in, end := []byte{24, 1}, []byte{24, 1, 25, 1}
	d := doc6([]para6{
		{"Before.\r", nil, 0, 0},
		{"Job\r", in, 0, 0}, {"id\x07", in, 0, 0}, {"x\x07", in, 0, 0}, {"\x07", in, 0, 0}, {"y\x07", in, 0, 0}, {"\x07", end, 0, 0},
		{"\x07", in, 0, 0}, {"\x07", in, 0, 0}, {"z\x07", in, 0, 0}, {"\x07", in, 0, 0}, {"\x07", end, 0, 0},
		{"After.\r", nil, 0, 0},
	})
	if got, want := labels6(tt, d), []string{"Before.", "Job\nid|x||y", "||z|", "After."}; !reflect.DeepEqual(got, want) {
		tt.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// The numbered paragraphs of a table count down its columns, each
// format of number for itself; a paragraph with text that is in no list
// ends its column's; an item with no text shows its number alone and
// takes it, one whose text a tracked change removed too; and an empty
// cell between two is passed over only where the number is sure.
func TestWord6CellNumbers(tt *testing.T) {
	in, end := []byte{24, 1}, []byte{24, 1, 25, 1}
	num := func(nfc byte, after string, start byte) []byte {
		return t.Cat(in, list6(10, anld6(nfc, "", after, start, 0)))
	}
	row := func(first, second para6) []para6 {
		return []para6{first, second, {"\x07", end, 0, 0}}
	}
	d := doc6(append(append(append(append(append(append(append(append(append(append(
		[]para6{{"one\r", list6(10, anld6(0, "", ".", 1, 0)), 0, 0}, {"Text.\r", nil, 0, 0}},
		row(para6{"Name\x07", in, 0, 0}, para6{"i\x07", num(3, "", 1), 0, 0})...),
		row(para6{"index\x07", num(0, ".", 1), 0, 0}, para6{"j\x07", num(3, "", 1), 0, 0})...),
		row(para6{"type\x07", num(0, ".", 1), 0, 0}, para6{"note\x07", in, 0, 0})...),
		row(para6{"file\x07", num(4, ")", 1), 0, 0}, para6{"k\x07", num(3, "", 1), 0, 0})...),
		row(para6{"copies\x07", num(4, ")", 1), 0, 0}, para6{"\x07", in, 0, 0})...),
		row(para6{"value\x07", num(0, ".", 1), 0, 0}, para6{"l\x07", num(3, "", 1), 0, 0})...),
		row(para6{"\x07", num(0, ".", 1), 0, 0}, para6{"m\x07", num(3, "", 1), 0, 0})...),
		row(para6{"old\x07", num(0, ".", 1), 0, 3}, para6{"\x07", in, 0, 0})...),
		row(para6{"\x07", in, 0, 0}, para6{"\x07", in, 0, 0})...),
		row(para6{"last\x07", num(0, ".", 6), 0, 0}, para6{"\x07", in, 0, 0})...))
	want := []string{"1. one", "Text.", "Name|A i", "1. index|B j", "2. type|note", "a) file|A k", "b) copies|", "3. value|l",
		"4.|m", "5.|", "|", "6. last|"}
	if got := labels6(tt, d); !reflect.DeepEqual(got, want) {
		tt.Errorf("got\n%q\nwant\n%q", got, want)
	}
}
