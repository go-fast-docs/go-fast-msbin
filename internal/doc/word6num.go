// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package doc

import (
	"bytes"
	"strings"

	"github.com/go-fast-docs/go-fast-core/charset"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/numbering"
	"github.com/go-fast-docs/go-fast-core/symbol"
)

// The numbers of a document of Word 6 or 95: of its headings and
// outline levels (kinds 1 to 9) and of its numbered lists (kind 10).
// The file does not hold them. They are counted here as Word is seen to
// have counted them in documents published with the pages Word 6 and 95
// printed of them, and in pages Word for the web makes of others.
//
// Headings, the paragraphs of the built-in styles 1 to 9 that are in an
// outline level, are counted through the document, whatever stands
// between them. A heading takes the next number of its level, and the
// levels below begin again. A level above that has had no heading is
// counted as begun: it has its first number, and its next heading the
// second. An empty heading takes a number as another does. One whose
// first character a tracked change removed shows the number and does
// not take it: the next heading of the level has it too.
//
// Outline levels of other paragraphs are lists, counted the same way
// inside a run: an ordinary paragraph with text, a heading among them,
// ends the run, and an empty one does not. A section can have the
// labels of all nine levels; they go before what a paragraph or its
// style says.
//
// A numbered list is a run too: its numbered paragraphs count on across
// bullets and paragraphs with no label (kinds 11 and 12), and a
// paragraph with text that is in none of these ends it. One that a
// tracked change removed is not counted. In a table each column has its
// own runs, down its rows, and in a column each format of number counts
// for itself: a) and b) under 4. do not keep the next from being 5.
// There an empty numbered paragraph takes a number and shows it, as in a
// column that numbers a table's rows, and one whose text a tracked
// change removed too.
//
// What Word was not seen to do gives no number, rather than one that
// may be wrong, up to where the counting begins again.

// The states of a count.
const (
	run6None    = iota // not begun: its next number is its first
	run6Known          // the number given last is known
	run6Unknown        // its numbers are not known here
	run6Either         // it may go on, or begin again: both give the next number where that is the first of the next paragraph's descriptor
)

// levels6 is a count of outline levels: of each, its state, its last
// number and the label that made.
type levels6 struct {
	state [10]byte
	n     [10]int
	label [10]string
}

// run6 is a count of a numbered list: its state, its last number and
// its descriptor.
type run6 struct {
	state byte
	n     int
	anld  []byte
}

// count6 counts the numbers of a story's paragraphs.
type count6 struct {
	headings levels6
	list     levels6 // the run of outline levels that are no headings
	inList   bool    // whether that run has begun
	listGone bool    // its numbers are not known here
	ten      run6    // the numbered list of the text outside tables
	inTable  bool
	col      int
	cols     []column6 // the columns of the table
}

// column6 is the numbered lists of a table's column: the run of each
// format of number, and whether none is known here.
type column6 struct {
	runs map[byte]run6
	gone bool
}

// para6 is what the count asks of a paragraph.
type para6 struct {
	g       []byte // its own changes
	istd    int    // its style
	heading bool   // of a built-in style 1 to 9
	text    bool   // it has text to show
	hidden  bool   // the file says some of it is hidden
	start   int64  // its first character
	inTable bool
	endCell bool // its mark ends a cell, or a row
	endRow  bool // its mark ends a row
}

// para counts a paragraph and returns the label of its number: ok is
// false for none.
func (c *count6) para(d *Doc6, p *para6) (marker string, ok bool) {
	if p.inTable != c.inTable {
		// A run that was begun before a table is not seen to go on in
		// it, or after it.
		c.inTable, c.col, c.cols = p.inTable, 0, nil
		if p.inTable {
			c.ten.doubt()
		}
	}
	if p.endRow {
		c.col = 0
		return "", false // it is no paragraph
	}
	kind, anld := d.listOf6(p.g, p.istd)
	switch {
	case kind == lvl6Bullets || kind == lvl6NoLabel:
		// In the run, if there is one.
	case kind >= 1 && kind < lvl6Numbers && p.heading:
		c.endRuns(p)
		marker, ok = c.headings.count(d, p, int(kind), anld)
	case kind >= 1 && kind < lvl6Numbers:
		c.endTen(p)
		if !c.inList {
			c.list, c.inList, c.listGone = levels6{}, true, false
		}
		marker, ok = c.list.count(d, p, int(kind), anld)
		ok = ok && !c.listGone
	case kind == lvl6Numbers:
		c.listGone = c.inList // not seen inside a run of outline levels
		if p.inTable {
			marker, ok = c.cell(d, p, anld)
		} else {
			marker, ok = c.numbered(d, p, anld)
		}
	case p.text:
		c.endRuns(p)
	case p.inTable:
		// An empty paragraph between two of a column's.
		if col := c.column(); col != nil {
			for nfc, r := range col.runs {
				r.doubt()
				col.runs[nfc] = r
			}
		}
	default:
		c.ten.doubt()
	}
	if p.endCell {
		c.col++
	}
	if !ok {
		return "", false
	}
	return marker, true
}

// endRuns ends the runs a paragraph with text ends.
func (c *count6) endRuns(p *para6) {
	c.inList = false
	c.endTen(p)
}

// endTen ends the numbered lists a paragraph ends: outside tables, or
// in its column.
func (c *count6) endTen(p *para6) {
	if p.inTable {
		if col := c.column(); col != nil {
			*col = column6{}
		}
	} else {
		c.ten = run6{}
	}
}

// maxCols6 bounds the columns counted: a row of Word 6 has no more than
// 31 cells.
const maxCols6 = 64

// column returns the column the next paragraph of the table is in, or
// nil past the columns that are counted.
func (c *count6) column() *column6 {
	if c.col >= maxCols6 {
		return nil
	}
	for len(c.cols) <= c.col {
		var col column6
		switch c.ten.state {
		case run6Unknown:
			col.gone = true
		case run6Either:
			col.runs = map[byte]run6{c.ten.anld[anldNfc]: c.ten}
		}
		c.cols = append(c.cols, col)
	}
	return &c.cols[c.col]
}

// doubt says that a run is not seen to go on past what was read, nor to
// begin again.
func (r *run6) doubt() {
	if r.state == run6Known {
		r.state = run6Either
	}
}

// numbered counts a paragraph of a numbered list outside tables.
func (c *count6) numbered(d *Doc6, p *para6, anld []byte) (marker string, ok bool) {
	r := &c.ten
	if !p.text && d.removedAt(p.start) {
		return "", false // removed as a whole
	}
	if !p.text || p.hidden || len(anld) < anldSize {
		r.state = run6Unknown
		return "", false
	}
	first := int(le.Uint16(anld[anldStart:]))
	if r.state == run6Known && !bytes.Equal(anld, r.anld) {
		r.state = run6Either
	}
	switch {
	case r.state == run6None:
		r.n = first
	case r.state == run6Unknown, r.state == run6Either && first != r.n+1:
		r.state = run6Unknown
		return "", false
	default:
		r.n++
	}
	r.state, r.anld = run6Known, anld
	if marker, ok = d.listLabel6(anld, r.n); !ok {
		r.state = run6Unknown
	}
	return marker, ok
}

// cell counts a paragraph of a numbered list in a table.
func (c *count6) cell(d *Doc6, p *para6, anld []byte) (marker string, ok bool) {
	col := c.column()
	if col == nil || len(anld) < anldSize {
		return "", false
	}
	if p.hidden {
		col.gone = true
	}
	if col.gone {
		return "", false
	}
	r := col.runs[anld[anldNfc]]
	first := int(le.Uint16(anld[anldStart:]))
	switch {
	case r.state == run6None:
		r.n = first
	case r.state == run6Unknown, r.state == run6Either && first != r.n+1:
		r.state = run6Unknown
		col.runs[anld[anldNfc]] = r
		return "", false
	default:
		r.n++
	}
	r.state = run6Known
	if col.runs == nil {
		col.runs = map[byte]run6{}
	}
	col.runs[anld[anldNfc]] = r
	return d.listLabel6(anld, r.n)
}

// listLabel6 returns the label of the number n of a numbered list, made
// as the descriptor anld says: ok is false for a descriptor whose
// numbering is not known here.
func (d *Doc6) listLabel6(anld []byte, n int) (marker string, ok bool) {
	if anld[anldFlags]&anldPrev != 0 || anld[anldTable] != 0 || anld[anldTable+1] != 0 || anld[anldTable+2] != 0 {
		return "", false
	}
	marker, ok = d.number6(anld, anld[anldText:anldSize], n)
	marker = clean.TrimSpace(marker)
	return marker, ok && marker != ""
}

// count counts a paragraph of the outline level k, and returns its
// label.
func (l *levels6) count(d *Doc6, p *para6, k int, anld []byte) (marker string, ok bool) {
	if p.inTable || p.hidden {
		// Not seen: the level's numbers, and those below, are not known
		// until one above goes on.
		for j := k; j < len(l.state); j++ {
			l.state[j] = run6Unknown
		}
		return "", false
	}
	was, section := *l, d.sectionAt(p.start)
	for j := 1; j <= k; j++ {
		if j < k && l.state[j] != run6None {
			continue
		}
		own := anld
		if j < k {
			own = nil
			if p.heading {
				own = d.headingAnld6(j)
			}
		}
		own, text := d.levelAnld6(section, j, own)
		switch {
		case l.state[j] == run6Unknown:
			continue
		case own == nil:
			l.state[j] = run6Unknown
			continue
		case l.state[j] == run6None:
			l.state[j], l.n[j] = run6Known, int(le.Uint16(own[anldStart:]))
		default:
			l.n[j]++
		}
		label, ok := d.number6(own, text, l.n[j])
		if own[anldFlags]&anldPrev != 0 && j > 1 {
			ok = ok && l.state[j-1] == run6Known
			label = l.label[j-1] + label
		}
		if !ok {
			l.state[j] = run6Unknown
			continue
		}
		l.label[j] = label
	}
	marker, ok = clean.TrimSpace(l.label[k]), l.state[k] == run6Known
	if d.removedAt(p.start) {
		*l = was
	} else {
		for j := k + 1; j < len(l.state); j++ {
			l.state[j] = run6None
		}
	}
	return marker, ok && p.text && marker != ""
}

// headingAnld6 returns the descriptor of the numbers of the headings of
// the level k, by the built-in style of those headings, or nil.
func (d *Doc6) headingAnld6(k int) []byte {
	for i, sti := range d.sti {
		if int(sti) == k {
			if kind, anld := d.listOf6(nil, i); int(kind) == k {
				return anld
			}
			return nil
		}
	}
	return nil
}

// The labels of the levels of a section's outline (sprmSOlstAnm, in the
// form [MS-DOC] describes as OLST80): the descriptor of each of the nine
// levels without its text, 16 bytes each; a byte that is not zero where
// the numbers of headings begin again in the section; and the texts of
// the levels, one after another.
const (
	olstLevel   = 16
	olstRestart = 9 * olstLevel
	olstText    = olstRestart + 4
	olstSize    = olstText + 64
)

// levelAnld6 returns the descriptor of the labels of the outline level k
// in a section, and their text: those of the section's outline, or where
// it has none own, the paragraph's or its style's. It returns nil for one
// whose numbering is not known here.
func (d *Doc6) levelAnld6(section, k int, own []byte) (anld, text []byte) {
	if section < len(d.sections) && d.sections[section].levels != nil {
		o := d.sections[section].levels
		if o[olstRestart] != 0 {
			return nil, nil
		}
		text = o[olstText:]
		for j := 0; ; j++ {
			anld = o[j*olstLevel : (j+1)*olstLevel]
			n := int(anld[anldBefore]) + int(anld[anldAfter])
			if n > len(text) {
				return nil, nil
			}
			if j == k-1 {
				return anld, text
			}
			text = text[n:]
		}
	}
	if len(own) < anldSize || own[anldTable] != 0 || own[anldTable+1] != 0 || own[anldTable+2] != 0 {
		return nil, nil
	}
	return own, own[anldText:anldSize]
}

// number6 returns the number n as the descriptor anld writes it, between
// its text, which is the first of text: ok is false for one that is not
// written here.
func (d *Doc6) number6(anld, text []byte, n int) (marker string, ok bool) {
	// The formats Word 6 numbers with: 1, I, i, A and a. None is a
	// language's words, so the language of the paragraph is not asked
	// (as labelLanguage asks it for a Word 97 list).
	code := anld[anldNfc]
	if code > 4 || symbol.ByName(d.anldFont(anld)) != symbol.None {
		return "", false
	}
	before, after := int(anld[anldBefore]), int(anld[anldAfter])
	if before+after > len(text) {
		return "", false
	}
	num := numbering.FormatNumber(n, numbering.FormatOfCode(int(code)))
	if num == "" {
		return "", false
	}
	pre, _ := charset.DecodeCodePage(d.cp, text[:before])
	post, _ := charset.DecodeCodePage(d.cp, text[before:before+after])
	marker = pre + num + post
	if strings.ContainsFunc(marker, isControl6) {
		return "", false
	}
	return marker, true
}
