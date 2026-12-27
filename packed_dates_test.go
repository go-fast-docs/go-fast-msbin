// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// packed is a date and time as Word packs one in 32 bits (DTTM, [MS-DOC]
// 2.9.52).
func packed(year, month, day, hour, minute int) uint32 {
	return uint32(minute | hour<<6 | day<<11 | month<<16 | (year-1900)<<20)
}

// repaired gives the messages of the input.repaired warnings of ws.
func repaired(ws []gofastcore.Warning) []string {
	var out []string
	for _, w := range ws {
		if w.Code == gofastcore.WarnInputRepaired {
			if w.Severity != gofastcore.SeverityInfo {
				out = append(out, "severity "+string(w.Severity))
			}
			out = append(out, w.Message)
		}
	}
	return out
}

// TestNoteDates checks the packed dates of comments (the DTTM of an
// ATRDPost10) and of tracked deletions (sprmCDttmRMarkDel) of a Word
// document, as go-fast-rtf's test of the same name checks RTF's. Zero is
// no date, and nothing is said. One that is not a date is not made into
// another, and not dropped: the note carries it as written, the number,
// in Attrs["date"], and input.repaired on the body gives the number of
// such notes.
func TestNoteDates(tt *testing.T) {
	deleted := func(date uint32) t.DocPara {
		chpx := t.Cat(t.Sprm(0x0800, 1), t.Sprm(0x6864, byte(date), byte(date>>8), byte(date>>16), byte(date>>24)))
		return t.DocPara{Text: "Keep removed this.", Runs: []t.DocRun{{Len: 5}, {Len: 8, Chpx: chpx}, {Len: 5}}}
	}
	deletion := func(dates ...uint32) t.DocFile {
		var d t.DocFile
		for _, date := range dates {
			d.Main = append(d.Main, deleted(date))
		}
		return d
	}
	comment := func(dates ...uint32) t.DocFile {
		d := t.DocFile{CommentDates: true}
		text := "Text"
		for _, date := range dates {
			text += "\x05 and"
			d.Comments = append(d.Comments, t.DocComment{Author: "Ada", Date: date, Text: []t.DocPara{{Text: "\x05 A comment."}}})
		}
		d.Main = []t.DocPara{{Text: text + " end."}}
		return d
	}
	notes := func(doc *gofastcore.Document, kind string) (out []gofastcore.Block) {
		for _, b := range doc.Parts[0].Blocks {
			if b.Kind == gofastcore.KindNote && b.Attrs[gofastcore.AttrNoteType] == kind {
				out = append(out, b)
			}
		}
		return out
	}
	one := `1 date of a comment or of a tracked deletion is not a date that can be read; it is kept as written in the note's Attrs["date"]`
	two := `2 dates of comments or of tracked deletions are not dates that can be read; they are kept as written in the notes' Attrs["date"]`
	feb31, month13, month0 := packed(2024, 2, 31, 10, 0), packed(2024, 13, 1, 10, 0), packed(2024, 0, 1, 10, 0)
	hour25, minute60, feb29 := packed(2024, 3, 4, 25, 0), packed(2024, 3, 4, 10, 60), packed(2023, 2, 29, 10, 0)
	written := func(v uint32) string { return strconv.FormatUint(uint64(v), 10) }
	for _, c := range []struct {
		name, kind string
		file       t.DocFile
		date       string
		said       []string
	}{
		{"deletion", gofastcore.NoteDeletion, deletion(packed(2024, 2, 29, 14, 30)), "2024-02-29T14:30:00", nil},
		{"deletion, zero", gofastcore.NoteDeletion, deletion(0), "", nil},
		{"deletion, 31 February", gofastcore.NoteDeletion, deletion(feb31), written(feb31), []string{one}},
		{"deletion, 29 February of 2023", gofastcore.NoteDeletion, deletion(feb29), written(feb29), []string{one}},
		{"deletion, month 13", gofastcore.NoteDeletion, deletion(month13), written(month13), []string{one}},
		{"deletion, month 0", gofastcore.NoteDeletion, deletion(month0), written(month0), []string{one}},
		{"deletion, hour 25", gofastcore.NoteDeletion, deletion(hour25), written(hour25), []string{one}},
		{"deletion, minute 60", gofastcore.NoteDeletion, deletion(minute60), written(minute60), []string{one}},
		{"deletion, the year 2411 and the day of the week", gofastcore.NoteDeletion, deletion(packed(2411, 12, 31, 23, 59) | 7<<29), "2411-12-31T23:59:00", nil},
		{"comment", gofastcore.NoteComment, comment(packed(2025, 12, 31, 23, 59)), "2025-12-31T23:59:00", nil},
		{"comment, zero", gofastcore.NoteComment, comment(0), "", nil},
		{"comment, 31 February", gofastcore.NoteComment, comment(feb31), written(feb31), []string{one}},
		{"comment, month 13", gofastcore.NoteComment, comment(month13), written(month13), []string{one}},
		{"comment, hour 25", gofastcore.NoteComment, comment(hour25), written(hour25), []string{one}},
	} {
		doc := mustExtract(tt, wordFileOf(c.file), nil)
		got := notes(doc, c.kind)
		if len(got) != 1 {
			tt.Errorf("%s: %d notes, want 1", c.name, len(got))
			continue
		}
		if date, has := got[0].Attrs[gofastcore.AttrDate]; date != c.date || has != (c.date != "") {
			tt.Errorf("%s: date %q (%v), want %q", c.name, date, has, c.date)
		}
		if said := repaired(doc.Parts[0].Warnings); len(said) != len(c.said) || len(said) == 1 && said[0] != c.said[0] {
			tt.Errorf("%s: input.repaired %q, want %q", c.name, said, c.said)
		}
		if said := repaired(doc.Warnings); len(said) != 0 {
			tt.Errorf("%s: input.repaired of the document %q, want none", c.name, said)
		}
	}
	// A comment and a deletion in one document: one warning, of the two.
	both := comment(month13, packed(2024, 1, 2, 3, 4))
	both.Main = append(both.Main, deleted(feb31), deleted(packed(2024, 5, 6, 7, 8)), deleted(0))
	doc := mustExtract(tt, wordFileOf(both), nil)
	if said := repaired(doc.Parts[0].Warnings); len(said) != 1 || said[0] != two {
		tt.Errorf("two notes: input.repaired %q, want %q", said, two)
	}
	var dates []string
	for _, b := range append(notes(doc, gofastcore.NoteComment), notes(doc, gofastcore.NoteDeletion)...) {
		dates = append(dates, b.Attrs[gofastcore.AttrDate])
	}
	wantLines(tt, "dates of the notes", dates, []string{written(month13), "2024-01-02T03:04:00", written(feb31), "2024-05-06T07:08:00", ""})
}

// TestSlideCommentDates checks the date of a comment on a slide, eight
// numbers of 16 bits, as TestNoteDates checks a Word document's. All
// zero is no date, and nothing is said. One that is not a date is not
// dropped, and not given as a date: the note carries the eight numbers
// as written in Attrs["date"], and input.repaired on the slide gives the
// number of such notes.
func TestSlideCommentDates(tt *testing.T) {
	slide := func(comments ...[]byte) *gofastcore.Document {
		return mustExtract(tt, pptDeck{slides: []pptSlide{{
			outline: t.PPTText(0, "Shown"),
			shapes:  [][]byte{t.PPTShape{Top: 100, Left: 100, Right: 900, Bottom: 300, Placeholder: 13, OutlineRef: 1}.Bytes()},
			records: comments,
		}}}.bytes(), nil)
	}
	dates := func(doc *gofastcore.Document) (out []string) {
		for _, b := range doc.Parts[0].Blocks {
			if b.Attrs[gofastcore.AttrNoteType] == gofastcore.NoteComment {
				date, has := b.Attrs[gofastcore.AttrDate]
				if has && date == "" {
					date = "(empty)"
				}
				out = append(out, date)
			}
		}
		return out
	}
	on := func(year, month, day, hour, minute uint16) []byte {
		return t.PPTCommentOn("Ada", "Check this figure", year, month, day, hour, minute)
	}
	one := `1 date of a comment is not a date that can be read; it is kept as written in the note's Attrs["date"]`
	two := `2 dates of comments are not dates that can be read; they are kept as written in the notes' Attrs["date"]`
	for _, c := range []struct {
		name    string
		comment []byte
		date    string
		said    []string
	}{
		{"a date", on(2024, 2, 29, 14, 30), "2024-02-29T14:30:00", nil},
		{"zero", on(0, 0, 0, 0, 0), "", nil},
		{"31 February", on(2024, 2, 31, 10, 0), "2024 2 0 31 10 0 0 0", []string{one}},
		{"month 13", on(2024, 13, 1, 10, 0), "2024 13 0 1 10 0 0 0", []string{one}},
		{"month 0", on(2024, 0, 1, 10, 0), "2024 0 0 1 10 0 0 0", []string{one}},
		{"hour 25", on(2024, 3, 4, 25, 0), "2024 3 0 4 25 0 0 0", []string{one}},
		{"the year 1600", on(1600, 3, 4, 10, 0), "1600 3 0 4 10 0 0 0", []string{one}},
	} {
		doc := slide(c.comment)
		wantLines(tt, c.name, dates(doc), []string{c.date})
		if said := repaired(doc.Parts[0].Warnings); len(said) != len(c.said) || len(said) == 1 && said[0] != c.said[0] {
			tt.Errorf("%s: input.repaired %q, want %q", c.name, said, c.said)
		}
		if said := repaired(doc.Warnings); len(said) != 0 {
			tt.Errorf("%s: input.repaired of the document %q, want none", c.name, said)
		}
	}
	doc := slide(on(2024, 2, 31, 10, 0), on(2024, 1, 2, 3, 4), on(2024, 13, 1, 10, 0), on(0, 0, 0, 0, 0))
	wantLines(tt, "four comments", dates(doc), []string{"2024 2 0 31 10 0 0 0", "2024-01-02T03:04:00", "2024 13 0 1 10 0 0 0", ""})
	if said := repaired(doc.Parts[0].Warnings); len(said) != 1 || said[0] != two {
		tt.Errorf("four comments: input.repaired %q, want %q", said, two)
	}
}

// TestPropertyDates checks the dates of the summary information. A
// FILETIME of zero is no date, and nothing is said. One that is not a
// date that can be read (a count past the year 9999, a VT_DATE outside
// the years 100 to 9999) fills no field and is not dropped: it is kept
// as written, the number in decimal, in Metadata.Extra under the key
// go-fast-ooxml keeps the same date under, and said in input.repaired in
// the words of go-fast-ooxml, go-fast-pdf and go-fast-rtf (the
// document's warnings of one code are one warning, as for every code of
// this library: two such dates are said in one, joined). A custom
// property's is kept as written in its block, and counted.
func TestPropertyDates(tt *testing.T) {
	filetime := func(v uint64) t.Raw {
		return t.Raw(t.Cat(t.U32(0x40), t.U32(uint32(v), uint32(v>>32))))
	}
	vtDate := func(days float64) t.Raw {
		bits := math.Float64bits(days)
		return t.Raw(t.Cat(t.U32(0x07), t.U32(uint32(bits), uint32(bits>>32))))
	}
	read := func(created, saved any, custom ...t.Prop) *gofastcore.Document {
		streams := map[string][]byte{"\x05SummaryInformation": t.PropertyStream(t.Section{Format: t.FmtSummary, CodePage: 1252, Props: []t.Prop{
			{ID: 2, Value: "A title"}, {ID: 12, Value: created}, {ID: 13, Value: saved},
		}})}
		if len(custom) > 0 {
			streams["\x05DocumentSummaryInformation"] = t.PropertyStream(
				t.Section{Format: t.FmtDocSummary, CodePage: 1252, Props: []t.Prop{{ID: 2, Value: "Reports"}}},
				t.Section{Format: t.FmtUser, CodePage: 1252, Props: custom})
		}
		return mustExtract(tt, cfbtest.Compound(with(wordFile(), streams)), nil)
	}
	const year10000 = 2650467744000000000 // 1 January 10000, in the intervals of a FILETIME
	day := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	createdSaid := `the PIDSI_CREATE_DTM of the summary information is not a date that can be read; it is kept as written in Metadata.Extra["created"]`
	savedSaid := `the PIDSI_LASTSAVE_DTM of the summary information is not a date that can be read; it is kept as written in Metadata.Extra["modified"]`
	for _, c := range []struct {
		name             string
		created, saved   any
		wantCreated      time.Time
		wantSaved        time.Time
		created0, saved0 string // Metadata.Extra["created"], ["modified"]
		said             []string
	}{
		{name: "dates", created: day, saved: filetime(year10000 - 1), wantCreated: day, wantSaved: time.Date(9999, 12, 31, 23, 59, 59, 999999900, time.UTC)},
		{name: "zero", created: filetime(0), saved: day, wantSaved: day},
		{name: "past the year 9999", created: filetime(year10000), saved: filetime(math.MaxUint64),
			created0: "2650467744000000000", saved0: "18446744073709551615", said: []string{createdSaid + "; " + savedSaid}},
		{name: "one of the two", created: day, saved: filetime(1 << 63), wantCreated: day, saved0: "9223372036854775808", said: []string{savedSaid}},
		{name: "days", created: vtDate(36925.5), saved: vtDate(3e6), wantCreated: time.Date(2001, 2, 3, 12, 0, 0, 0, time.UTC),
			saved0: "3000000", said: []string{savedSaid}},
		{name: "days that are not a number", created: vtDate(math.NaN()), saved: vtDate(-1e300), created0: "NaN", saved0: "-1e+300",
			said: []string{createdSaid + "; " + savedSaid}},
	} {
		doc := read(c.created, c.saved)
		m := doc.Metadata
		if !m.Created.Equal(c.wantCreated) || !m.Modified.Equal(c.wantSaved) {
			tt.Errorf("%s: created %v, modified %v, want %v and %v", c.name, m.Created, m.Modified, c.wantCreated, c.wantSaved)
		}
		for key, want := range map[string]string{"created": c.created0, "modified": c.saved0} {
			if got, has := m.Extra[key]; got != want || has != (want != "") {
				tt.Errorf("%s: Extra[%q] %q (%v), want %q", c.name, key, got, has, want)
			}
		}
		wantLines(tt, c.name+": input.repaired", repaired(doc.Warnings), c.said)
		if m.Title != "A title" {
			tt.Errorf("%s: title %q", c.name, m.Title)
		}
	}
	// Custom properties: the date as written in the block, and counted.
	customs := func(doc *gofastcore.Document) (out []string) {
		for _, p := range doc.Parts {
			for _, b := range p.Blocks {
				if b.Attrs[gofastcore.AttrStored] == gofastcore.StoredCustomProperty {
					out = append(out, b.Text)
				}
			}
		}
		return out
	}
	one := "1 date of a custom property is not a date that can be read; it is kept as written in the property's block"
	two := "2 dates of custom properties are not dates that can be read; they are kept as written in the properties' blocks"
	doc := read(day, day, t.Prop{ID: 2, Name: "Due", Value: day}, t.Prop{ID: 3, Name: "Never", Value: filetime(0)},
		t.Prop{ID: 4, Name: "Late", Value: filetime(year10000)})
	wantLines(tt, "one custom date", customs(doc), []string{"Due: 2001-02-03T04:05:06Z", "Never:", "Late: 2650467744000000000"})
	wantLines(tt, "one custom date: input.repaired", repaired(doc.Warnings), []string{one})
	doc = read(day, day, t.Prop{ID: 2, Name: "Late", Value: filetime(year10000)}, t.Prop{ID: 3, Name: "Later", Value: vtDate(3e6)})
	wantLines(tt, "two custom dates", customs(doc), []string{"Late: 2650467744000000000", "Later: 3000000"})
	wantLines(tt, "two custom dates: input.repaired", repaired(doc.Warnings), []string{two})
}

// TestPivotCacheDates checks the dates of a pivot cache (SXDtr: a year,
// a month, a day, an hour, a minute and a second). One that is not a
// date that can be read is not rolled over into another date: the cell
// holds its six numbers as written, and input.repaired on the stored
// part gives the number of such dates. A time alone (day 0 of January
// 1900) is read as before.
func TestPivotCacheDates(tt *testing.T) {
	read := func(dates ...[]byte) (rows []string, said []string) {
		cache := t.Cat(sxDB(1, 0, 1, uint16(len(dates))), sxFDB(0x0001, 0, uint16(len(dates)), "When"), t.Cat(dates...), t.EOF())
		globals := [][]byte{t.Rec(0x00D5, t.U16(1)...), t.Rec(0x00E3, t.U16(1)...), dconRef("\x01[Other.xls]Data")}
		doc := mustExtract(tt, cfbtest.Compound(map[string][]byte{
			"Workbook":        t.Workbook(append(append([][]byte(nil), styles...), globals...), t.Sheet{Name: "S", Records: [][]byte{t.Label(0, 0, xfGeneral, "x")}}),
			"_SX_DB_CUR/0001": cache,
		}), nil)
		last := doc.Parts[len(doc.Parts)-1]
		for _, b := range last.Blocks {
			if b.Table != nil && b.Attrs[gofastcore.AttrStored] == gofastcore.StoredPivotCache {
				for _, r := range b.Table.Rows[1:] {
					rows = append(rows, r[0])
				}
			}
		}
		if got := repaired(doc.Warnings); len(got) != 0 {
			tt.Errorf("input.repaired of the document %q, want none", got)
		}
		return rows, repaired(last.Warnings)
	}
	one := "1 date of a pivot cache is not a date that can be read; it is kept as written in the cache's table"
	four := "4 dates of pivot caches are not dates that can be read; they are kept as written in the caches' tables"
	rows, said := read(sxDtr(2024, 2, 29, 0, 0, 0), sxDtr(2024, 2, 29, 14, 30, 1), sxDtr(1900, 1, 0, 14, 29, 1))
	wantLines(tt, "dates", rows, []string{"2024-02-29", "2024-02-29T14:30:01", "1899-12-31T14:29:01"})
	wantLines(tt, "dates: input.repaired", said, nil)
	rows, said = read(sxDtr(2024, 2, 31, 10, 0, 0), sxDtr(2024, 3, 4, 0, 0, 0))
	wantLines(tt, "31 February", rows, []string{"2024 2 31 10 0 0", "2024-03-04"})
	wantLines(tt, "31 February: input.repaired", said, []string{one})
	rows, said = read(sxDtr(2024, 13, 1, 0, 0, 0), sxDtr(2024, 3, 4, 25, 0, 0), sxDtr(0, 0, 0, 0, 0, 0), sxDtr(1900, 1, 0, 24, 0, 0), sxDtr(9999, 12, 31, 23, 59, 59))
	wantLines(tt, "four", rows, []string{"2024 13 1 0 0 0", "2024 3 4 25 0 0", "0 0 0 0 0 0", "1900 1 0 24 0 0", "9999-12-31T23:59:59"})
	wantLines(tt, "four: input.repaired", said, []string{four})
}
