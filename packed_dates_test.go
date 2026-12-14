package gofastmsbin_test

import (
	"strconv"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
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
