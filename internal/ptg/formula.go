// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package ptg writes the formulas of workbooks, which are stored as
// tokens (Ptg, [MS-XLS] 2.5.198), as the text Excel shows.
package ptg

import (
	"encoding/binary"
	"math"
	"strconv"
	"strings"

	"github.com/go-fast-docs/go-fast-core/charset"
	"github.com/go-fast-docs/go-fast-core/formula"
)

// Package ptg turns the compiled formulas of a workbook in the binary
// format of Excel 97 to 2003, and of Excel 5 and 95, back into text
// ([MS-XLS] 2.5.198).
//
// A formula is compiled: a list of tokens (Rgce) in reverse Polish order,
// operands before the operator that takes them, and after it the data
// some tokens take theirs from (RgbExtra). Formula turns it back into the
// text Excel shows, as an .xlsx file holds it, without the "=".
//
// Package formula of go-fast-core has what the formulas of an .xlsb file,
// which go-fast-ooxml reads, share with these. The tokens are the same
// with other layouts: rows in 16 bits and columns in 8 here, strings with a byte of flags; in a workbook of
// Excel 5 or 95 (Book.BIFF5), the layouts of that format.

// Book is what a formula refers to outside itself: the workbook's defined
// names, its sheets, and the table of sheet references that 3-D
// references index.
type Book struct {
	Names  []string // in the workbook's order; a formula numbers them from 1
	Sheets []string
	Links  []Link
	XTI    []formula.XTI

	// BIFF5 says the formulas are those of Excel 5 and 95: rows in 14
	// bits and columns in 8, strings of bytes in the code page CodePage,
	// and references to other sheets that name them in the token itself.
	BIFF5    bool
	CodePage int

	// NameMarks are the numbers the caller knows the names by, as Names
	// has them (FormulaMarks); nil where none has one.
	NameMarks []int32

	// What Prepare made ready: each of Sheets as a reference names it,
	// with the "!" after it, and the Sheets it was made from.
	sheetRefs, preparedFor []string
}

// Prepare makes ready what the formulas of a workbook name over and over:
// each of its sheets as a reference to it is written, so that it is not
// written again for each reference of each formula. Call it once Sheets
// is set, and again if Sheets changes; formulas read the same without it.
func (b *Book) Prepare() {
	b.sheetRefs = make([]string, len(b.Sheets))
	for i, name := range b.Sheets {
		b.sheetRefs[i] = formula.Quote("", []string{name}) + "!"
	}
	b.preparedFor = b.Sheets
}

// sheetsRef writes sheets of this workbook, one or a range of them, as a
// reference names them, with the "!" after them: ready where Prepare made
// it so.
func (b *Book) sheetsRef(x formula.XTI) string {
	if x.First == x.Last && len(b.sheetRefs) == len(b.Sheets) && len(b.Sheets) > 0 && &b.preparedFor[0] == &b.Sheets[0] {
		return b.sheetRefs[x.First]
	}
	return formula.Quote("", formula.SheetSpan(b.Sheets, x)) + "!"
}

// Link is one entry of the workbook's list of supporting links (SupBook):
// what the 3-D references and the names a formula takes through the links
// are to.
type Link struct {
	Kind formula.LinkKind
	// Book is the number a formula's text gives another workbook, as in
	// [1]Sheet1!A1: the link's place among the workbook's links to other
	// files, from 1.
	Book int
	// Sheets are the sheets of another workbook, and SheetMarks the
	// numbers the caller knows them by (FormulaMarks), nil where none has
	// one.
	Sheets     []string
	SheetMarks []int32
	// Names are the defined names of another workbook; or, for an add-in,
	// the functions of it that formulas call; or, for the sheet the
	// formula is on, the names it uses (BrtPlaceholderName). A formula
	// numbers them from 1.
	Names []ExternName
}

// ExternName is a name a formula takes through a link.
type ExternName struct {
	Name string
	// Sheet is the sheet of another workbook the name is local to, from 1
	// in the link's Sheets; 0 for a name of the whole workbook.
	Sheet int32
	// Mark is the number the caller knows the name by (FormulaMarks), or
	// 0.
	Mark int32
}

// The size of a sheet of this format, at whose edges a relative
// reference wraps round.
const (
	maxRows  = 1 << 16
	maxRows5 = 1 << 14 // of Excel 5 and 95
	maxCols  = 1 << 8
)

// ExpOf reports whether the formula is only a reference to a shared or
// array formula (PtgExp), and to which: the first cell of the range that
// shares it.
func ExpOf(rgce []byte) (formula.Exp, bool) {
	if len(rgce) < 5 || rgce[0] != 0x01 {
		return formula.Exp{}, false
	}
	return formula.Exp{Row: int32(binary.LittleEndian.Uint16(rgce[1:])), Col: int32(binary.LittleEndian.Uint16(rgce[3:]))}, true
}

// Formula returns the text of a formula, and false if it holds anything
// this package cannot read back: a reference through a DDE or OLE link, a
// table or name the workbook does not have, a what-if table, or a
// function it does not know. Wrong text would be worse than none.
func Formula(rgce, extra []byte, book *Book, at formula.Place) (string, bool) {
	text, _, ok := FormulaMarks(rgce, extra, book, at)
	return text, ok
}

// FormulaMarks is Formula, with the marks of the names the text gives: of
// the defined names (Book.NameMarks), and of the sheets and names of
// other workbooks (Link.SheetMarks, ExternName.Mark). A name the text
// gives twice may be among them twice; one with no mark is not.
func FormulaMarks(rgce, extra []byte, book *Book, at formula.Place) (string, []int32, bool) {
	if book == nil {
		book = &Book{}
	}
	p := parser{Tokens: formula.Tokens{B: rgce, Extra: extra}, book: book, at: at}
	text, ok := p.run()
	return text, p.marks, ok
}

type parser struct {
	formula.Tokens
	book  *Book
	at    formula.Place
	marks []int32 // of the names the text gives (FormulaMarks)
}

// mark adds the mark of a name the text gives.
func (p *parser) mark(m int32) {
	if n := len(p.marks); m != 0 && (n == 0 || p.marks[n-1] != m) {
		p.marks = append(p.marks, m)
	}
}

// markSheets adds the marks of the sheets of another workbook that a
// reference names, first and last.
func (p *parser) markSheets(l *Link, first, last int32) {
	if l.SheetMarks != nil {
		p.mark(l.SheetMarks[first])
		if last != first {
			p.mark(l.SheetMarks[last])
		}
	}
}

func (p *parser) run() (string, bool) {
	for len(p.B) > 0 && !p.Bad {
		t := p.U8()
		if t < 0x20 {
			p.base(t)
		} else if t < 0x80 {
			p.classified(t)
		} else {
			p.Bad = true
		}
	}
	return p.Text()
}

// base reads a token below 0x20.
func (p *parser) base(t byte) {
	if p.Common(t, number) {
		return
	}
	switch t {
	case 0x17: // a string: a count of characters, a byte of flags
		n := int(p.U8())
		var s string
		if p.book.BIFF5 {
			s, _ = charset.DecodeCodePage(p.book.CodePage, p.Take(n))
		} else {
			s = p.chars(n, p.U8(), p.Take)
		}
		p.Push(formula.String(s))
	default:
		// A shared or array formula's reference, which ExpOf reads; a
		// what-if table; a table's column by name.
		p.Bad = true
	}
}

func (p *parser) classified(t byte) {
	switch t & 0x1F {
	case 0x00:
		p.array()
	case 0x01: // a function with a fixed number of arguments
		p.Call(false, future)
	case 0x02: // a function with a number of arguments
		p.Call(true, future)
	case 0x03: // a defined name
		if p.book.BIFF5 {
			p.Push(p.name(int64(p.U16())))
			p.Take(12)
			return
		}
		p.Push(p.name(int64(p.U32())))
	case 0x04:
		row, col := p.loc()
		p.Push(p.cell(row, col, false))
	case 0x05:
		r0, r1, c0, c1 := p.area()
		p.Push(p.rangeText(r0, r1, c0, c1, false))
	case 0x06: // what an area refers to, worked out ahead (PtgMemArea)
		p.Take(6)
		n := int(binary.LittleEndian.Uint16(p.TakeExtra(2)))
		if p.book.BIFF5 {
			p.TakeExtra(6 * n)
		} else {
			p.TakeExtra(8 * n)
		}
	case 0x07, 0x08:
		p.Take(6)
	case 0x09, 0x0E, 0x0F:
		p.Take(2)
	case 0x0A:
		p.Take(p.refSize())
		p.Push("#REF!")
	case 0x0B:
		p.Take(p.areaSize())
		p.Push("#REF!")
	case 0x0C:
		row, col := p.loc()
		p.Push(p.cell(row, col, true))
	case 0x0D:
		r0, r1, c0, c1 := p.area()
		p.Push(p.rangeText(r0, r1, c0, c1, true))
	case 0x19: // a name of another book, or of this one through its links
		if p.book.BIFF5 {
			// The link, then the name's number: of this workbook's names
			// where the link says so ([MS-XLS] of that version).
			ixals := int16(p.U16())
			p.Take(8)
			i := int64(p.U16())
			p.Take(12)
			if ixals >= 0 {
				p.Bad = true // a name of another workbook
				return
			}
			p.Push(p.name(i))
			return
		}
		_, l := p.link(int(p.U16()))
		i := int64(p.U32())
		if l == nil {
			return
		}
		if l.Kind == formula.LinkSelf {
			p.Push(p.name(i))
			return
		}
		if l.Kind == formula.LinkOther || i < 1 || i > int64(len(l.Names)) || l.Names[i-1].Name == "" {
			p.Bad = true
			return
		}
		n := l.Names[i-1]
		switch {
		case l.Kind != formula.LinkBook:
			// A name the sheet uses, or an add-in's function: as it is.
			p.mark(n.Mark)
			p.Push(n.Name)
		case n.Sheet == 0:
			p.mark(n.Mark)
			p.Push(formula.BookPrefix(l.Book, nil) + "!" + n.Name)
		case n.Sheet > 0 && int(n.Sheet) <= len(l.Sheets):
			p.markSheets(l, n.Sheet-1, n.Sheet-1)
			p.mark(n.Mark)
			p.Push(formula.BookPrefix(l.Book, l.Sheets[n.Sheet-1:n.Sheet]) + "!" + n.Name)
		default:
			p.Bad = true
		}
	case 0x1A:
		sheets := p.sheets()
		row, col := p.loc()
		var b [24]byte
		p.Push(sheets + string(p.appendCell(b[:0], row, col, false)))
	case 0x1B:
		sheets := p.sheets()
		r0, r1, c0, c1 := p.area()
		var b [24]byte
		p.Push(sheets + string(p.appendRange(b[:0], r0, r1, c0, c1, false)))
	case 0x1C:
		sheets := p.sheets()
		p.Take(p.refSize())
		p.Push(sheets + "#REF!")
	case 0x1D:
		sheets := p.sheets()
		p.Take(p.areaSize())
		p.Push(sheets + "#REF!")
	default:
		p.Bad = true
	}
}

func (p *parser) name(i int64) string {
	if i < 1 || i > int64(len(p.book.Names)) || p.book.Names[i-1] == "" {
		p.Bad = true
		return ""
	}
	if p.book.NameMarks != nil {
		p.mark(p.book.NameMarks[i-1])
	}
	return p.book.Names[i-1]
}

// refSize and areaSize are the bytes of a reference to a cell and to a
// range.
func (p *parser) refSize() int {
	if p.book.BIFF5 {
		return 3
	}
	return 4
}

func (p *parser) areaSize() int {
	if p.book.BIFF5 {
		return 6
	}
	return 8
}

// loc reads a cell's place (RgceLoc): its row, and its column with two
// flags saying whether each is relative.
func (p *parser) loc() (row, col formula.Ref) {
	if p.book.BIFF5 {
		// The row in 14 bits with the two flags above it, the column in
		// a byte.
		r, c := p.U16(), p.U8()
		return formula.NewRef(int32(r&0x3FFF), r&0x8000 != 0), formula.NewRef(int32(c), r&0x4000 != 0)
	}
	r, c := p.U16(), p.U16()
	return formula.NewRef(int32(r), c&0x8000 != 0), formula.NewRef(int32(c&0xFF), c&0x4000 != 0)
}

func (p *parser) area() (r0, r1, c0, c1 formula.Ref) {
	if p.book.BIFF5 {
		a, b := p.U16(), p.U16()
		c, d := p.U8(), p.U8()
		return formula.NewRef(int32(a&0x3FFF), a&0x8000 != 0), formula.NewRef(int32(b&0x3FFF), b&0x8000 != 0),
			formula.NewRef(int32(c), a&0x4000 != 0), formula.NewRef(int32(d), b&0x4000 != 0)
	}
	a, b := p.U16(), p.U16()
	c, d := p.U16(), p.U16()
	return formula.NewRef(int32(a), c&0x8000 != 0), formula.NewRef(int32(b), d&0x8000 != 0),
		formula.NewRef(int32(c&0xFF), c&0x4000 != 0), formula.NewRef(int32(d&0xFF), d&0x4000 != 0)
}

// resolve turns a reference of a shared formula or a name, whose relative
// parts are offsets from where it is used, into a place on the sheet.
func (p *parser) resolve(row, col formula.Ref) (formula.Ref, formula.Ref) {
	if row.Relative && p.book.BIFF5 {
		// An offset in 14 bits.
		off := row.N
		if off&0x2000 != 0 {
			off -= 0x4000
		}
		row.N = formula.Wrap(p.at.Row+off, maxRows5)
	} else if row.Relative {
		row.N = formula.Wrap(p.at.Row+int32(int16(row.N)), maxRows)
	}
	if col.Relative {
		col.N = formula.Wrap(p.at.Col+int32(int8(col.N)), maxCols)
	}
	return row, col
}

func (p *parser) cell(row, col formula.Ref, offset bool) string {
	var b [24]byte
	return string(p.appendCell(b[:0], row, col, offset))
}

func (p *parser) appendCell(b []byte, row, col formula.Ref, offset bool) []byte {
	if offset {
		row, col = p.resolve(row, col)
	}
	return formula.AppendCell(b, row, col)
}

func (p *parser) rangeText(r0, r1, c0, c1 formula.Ref, offset bool) string {
	var b [24]byte
	return string(p.appendRange(b[:0], r0, r1, c0, c1, offset))
}

func (p *parser) appendRange(b []byte, r0, r1, c0, c1 formula.Ref, offset bool) []byte {
	if offset {
		r0, c0 = p.resolve(r0, c0)
		r1, c1 = p.resolve(r1, c1)
	}
	rows := int32(maxRows)
	if p.book.BIFF5 {
		rows = maxRows5
	}
	return formula.AppendRange(b, r0, r1, c0, c1, rows, maxCols)
}

// sheets reads the sheets a 3-D reference is to, written as its prefix:
// "Sheet1!", "'My sheet'!", "Sheet1:Sheet3!".
func (p *parser) sheets() string {
	if p.book.BIFF5 {
		// The link, eight bytes not used, and the first and last sheet,
		// which are this workbook's where the link says so.
		ixals := int16(p.U16())
		p.Take(8)
		first, last := int32(p.U16()), int32(p.U16())
		if ixals >= 0 {
			p.Bad = true // sheets of another workbook
			return ""
		}
		n := int32(len(p.book.Sheets))
		if first >= n || last >= n {
			return "#REF!"
		}
		return p.book.sheetsRef(formula.XTI{First: first, Last: last})
	}
	x, l := p.link(int(p.U16()))
	if l == nil {
		return ""
	}
	switch l.Kind {
	case formula.LinkSame:
		return ""
	case formula.LinkSelf:
		n := int32(len(p.book.Sheets))
		if x.First < 0 || x.First >= n || x.Last < 0 || x.Last >= n {
			return "#REF!" // a sheet that has been deleted
		}
		return p.book.sheetsRef(x)
	case formula.LinkBook:
		// Another workbook's sheets, by the number of the link: [1]Data!,
		// '[1]My sheet'!, [1]Jan:Mar!.
		n := int32(len(l.Sheets))
		if x.First < 0 || x.First >= n || x.Last < x.First || x.Last >= n {
			p.Bad = true // a sheet it cannot name
			return ""
		}
		p.markSheets(l, x.First, x.Last)
		return formula.BookPrefix(l.Book, formula.SheetSpan(l.Sheets, x)) + "!"
	}
	p.Bad = true
	return ""
}

// SheetRef writes a sheet's name as a formula names it before "!", in
// quotes where it needs them: Data, 'My sheet'.
func SheetRef(name string) string { return formula.Quote("", []string{name}) }

// link reads the reference to the table of sheet references that a 3-D
// reference or a name through the links starts with: the entry, and the
// link it is through. The link is nil if there is none.
func (p *parser) link(i int) (formula.XTI, *Link) {
	x, n, ok := formula.Through(p.book.XTI, len(p.book.Links), i)
	if !ok {
		p.Bad = true
		return x, nil
	}
	return x, &p.book.Links[n]
}

// array reads an array constant: seven bytes in the tokens, and in the
// data after them the number of columns and of rows, each less one, and
// the values ([MS-XLS] 2.5.198.8).
func (p *parser) array() {
	p.Take(7)
	cols := int(p.TakeExtra(1)[0]) + 1
	rows := int(binary.LittleEndian.Uint16(p.TakeExtra(2))) + 1
	if rows*cols > 1<<16 {
		p.Bad = true
		return
	}
	var b strings.Builder
	b.WriteByte('{')
	for r := 0; r < rows && !p.Bad; r++ {
		if r > 0 {
			b.WriteByte(';')
		}
		for c := 0; c < cols && !p.Bad; c++ {
			if c > 0 {
				b.WriteByte(',')
			}
			switch p.TakeExtra(1)[0] {
			case 0x00: // nothing
				p.TakeExtra(8)
			case 0x01:
				b.WriteString(number(math.Float64frombits(binary.LittleEndian.Uint64(p.TakeExtra(8)))))
			case 0x02:
				var s string
				if p.book.BIFF5 {
					s, _ = charset.DecodeCodePage(p.book.CodePage, p.TakeExtra(int(p.TakeExtra(1)[0])))
				} else {
					n := int(binary.LittleEndian.Uint16(p.TakeExtra(2)))
					s = p.chars(n, p.TakeExtra(1)[0], p.TakeExtra)
				}
				b.WriteString(formula.String(s))
			case 0x04:
				if p.TakeExtra(8)[0] != 0 {
					b.WriteString("TRUE")
				} else {
					b.WriteString("FALSE")
				}
			case 0x10:
				b.WriteString(formula.ErrorText(p.TakeExtra(8)[0]))
			default:
				p.Bad = true
			}
			if b.Len() > formula.MaxLen {
				p.Bad = true
			}
		}
	}
	b.WriteByte('}')
	p.Push(b.String())
}

// chars reads n characters of a string whose byte of flags says whether
// they are 16 bits each or 8, through take.
func (p *parser) chars(n int, flags byte, take func(int) []byte) string {
	if flags&1 != 0 {
		return string(formula.AppendUTF16(nil, take(2*n)))
	}
	raw := take(n)
	out := make([]rune, len(raw))
	for i, c := range raw {
		out[i] = rune(c)
	}
	return string(out)
}

// number writes a number of a formula as Excel does: to fifteen
// significant digits, which is all it shows of a number, as few of them
// as it takes.
func number(v float64) string {
	if r, err := strconv.ParseFloat(strconv.FormatFloat(v, 'e', 14, 64), 64); err == nil {
		v = r
	}
	return formula.Number(v)
}

// futurePrefix begins the name of a function Excel 97 did not have.
const futurePrefix = "_xlfn."

// future gives the name a formula shows for a function called by name. A
// function Excel 97 did not have is kept in a file of this format as a
// call of a function named by its first argument, "_xlfn." and the name.
// A newer Excel shows such a formula as a call of the function, and an
// .xlsx file writes those of Excel 2007 without the prefix: the ones its
// own table of functions has.
func future(name string) string {
	if rest, ok := strings.CutPrefix(name, futurePrefix); ok && formula.IsFunction(rest) {
		return rest
	}
	return name
}
