// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"context"
	"encoding/binary"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-msbin"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// formFieldData is a form field's data as the Data stream keeps it: a
// NilPICFAndBinData (its size, a header of 0x44 bytes) around an FFData
// ([MS-DOC] 2.9.158, 2.9.78) of the given kind (0 a text box, 1 a check
// box, 2 a drop-down list) and state (FFDataBits.iRes, 2.9.79), with its
// default state (wDef, for a check box or a list), its name and entries.
func formFieldData(kind, res, def uint16, name string, entries ...string) []byte {
	return formFieldMacros(kind, res, def, name, "", "", entries...)
}

// formFieldMacros is formFieldData with the macros the field runs when
// it is entered and when it is left.
func formFieldMacros(kind, res, def uint16, name, entry, exit string, entries ...string) []byte {
	xstz := func(s string) []byte {
		u := utf16.Encode([]rune(s))
		return t.Cat(t.U16(uint16(len(u))), t.U16(u...), t.U16(0))
	}
	ff := t.Cat(t.U32(0xFFFFFFFF), t.U16(kind|res<<2, 0, 0), xstz(name))
	if kind == 0 {
		ff = append(ff, xstz("")...)
	} else {
		ff = append(ff, t.U16(def)...)
	}
	for _, text := range []string{"", "", "", entry, exit} { // the format, help, status, macros
		ff = append(ff, xstz(text)...)
	}
	if kind == 2 {
		ff = append(ff, t.U16(0xFFFF, uint16(len(entries)), 0)...)
		for _, e := range entries {
			u := utf16.Encode([]rune(e))
			ff = append(ff, t.Cat(t.U16(uint16(len(u))), t.U16(u...))...)
		}
	}
	head := make([]byte, 0x44)
	binary.LittleEndian.PutUint32(head, uint32(0x44+len(ff)))
	binary.LittleEndian.PutUint16(head[4:], 0x44)
	return append(head, ff...)
}

// A drop-down form field of a Word document gives its entries as a
// choices note after its paragraph, with the field's name, as
// go-fast-rtf and go-fast-odf give theirs, following the note of its
// code, which carries the name too, as go-fast-ooxml gives them; what
// was chosen is text, as before. One whose data cannot be read is
// counted, as before.
func TestWordFormFieldChoices(tt *testing.T) {
	colours, sizes := formFieldData(2, 0, 0, "Colour", "Red", "Green", "Blue"), formFieldData(2, 1, 0, "Size", "Small", "Large")
	data := func(n int) []byte {
		return t.Cat(t.Sprm(0x0855, 1), t.Sprm(0x0806, 1), t.Sprm(0x6A03, byte(n), byte(n>>8), byte(n>>16), byte(n>>24)))
	}
	text := "Colour: \x13 FORMDROPDOWN \x01\x14Red\x15, size: \x13 FORMDROPDOWN \x01\x14Large\x15."
	first := strings.IndexByte(text, 0x01)
	second := first + 1 + strings.IndexByte(text[first+1:], 0x01)
	runs := []t.DocRun{{Len: first}, {Len: 1, Chpx: data(0)}, {Len: second - first - 1}, {Len: 1, Chpx: data(len(colours))}, {Len: len(text) - second - 1}}
	streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{{Text: text, Runs: runs}, {Text: "Or \x13 FORMDROPDOWN \x14Blue\x15."}}})
	streams["Data"] = t.Cat(colours, sizes)
	doc := mustExtract(tt, cfbtest.Compound(streams), nil)
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		line := b.Kind.String() + " " + b.Text
		if b.Kind == gofastcore.KindNote {
			line = b.Attrs[gofastcore.AttrNoteType] + " " + b.Attrs[gofastcore.AttrField] + " " + b.Text
		}
		got = append(got, line)
	}
	wantLines(tt, "blocks", got, []string{
		"paragraph Colour: Red, size: Large.", "field Colour FORMDROPDOWN", "choices Colour Red\nGreen\nBlue",
		"field Size FORMDROPDOWN", "choices Size Small\nLarge",
		"paragraph Or Blue.", "field  FORMDROPDOWN",
	})
	if w, ok := warning(doc.Warnings, gofastcore.WarnInputUnreadContent); !ok || w.Message != "1 drop-down list of a form field (its entries)" {
		tt.Errorf("warnings: %+v", doc.Warnings)
	}
}

// formParagraph builds a paragraph of form fields: each field's code
// (FORMTEXT, FORMCHECKBOX, FORMDROPDOWN) with a character 0x01 that
// points at its data in the Data stream, then its result. It returns the
// paragraph and the Data stream.
func formParagraph(fields ...formCase) (t.DocPara, []byte) {
	dataAt := func(n int) []byte {
		return t.Cat(t.Sprm(0x0855, 1), t.Sprm(0x0806, 1), t.Sprm(0x6A03, byte(n), byte(n>>8), byte(n>>16), byte(n>>24)))
	}
	var text strings.Builder
	var runs []t.DocRun
	var data []byte
	plain := 0
	for i, f := range fields {
		lead := ""
		if i > 0 {
			lead = ", "
		}
		lead += "\x13 " + f.code + " "
		text.WriteString(lead)
		plain += len(lead)
		runs = append(runs, t.DocRun{Len: plain}, t.DocRun{Len: 1, Chpx: dataAt(len(data))})
		text.WriteByte(0x01)
		data = append(data, f.data...)
		tail := "\x14" + f.result + "\x15"
		text.WriteString(tail)
		plain = len(tail)
	}
	text.WriteString(".")
	runs = append(runs, t.DocRun{Len: plain + 1})
	return t.DocPara{Text: text.String(), Runs: runs}, data
}

// formCase is one form field of formParagraph.
type formCase struct {
	code, result string
	data         []byte
}

// Every form field of a Word document names its field on the note of its
// code (FFData.xstzName), as go-fast-ooxml gives a legacy form field's
// w:name; a ticked check box gives a paragraph "checked" after its code,
// with control checkbox and its name, as go-fast-ooxml and go-fast-odf
// give theirs. A box at its default state (iRes 25) is as its default
// (wDef) says. What a block of a field's data gives is at the field's
// characters, as its code note is.
func TestWordFormFields(tt *testing.T) {
	para, data := formParagraph(
		formCase{"FORMTEXT", "Ada", formFieldData(0, 0, 0, "Name")},
		formCase{"FORMCHECKBOX", "", formFieldData(1, 1, 0, "Ticked")},
		formCase{"FORMCHECKBOX", "", formFieldData(1, 0, 1, "Unticked")},
		formCase{"FORMCHECKBOX", "", formFieldData(1, 25, 1, "DefaultOn")},
		formCase{"FORMCHECKBOX", "", formFieldData(1, 25, 0, "DefaultOff")},
		formCase{"FORMDROPDOWN", "Green", formFieldData(2, 1, 0, "Colour", "Red", "Green")},
	)
	streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{para}})
	streams["Data"] = data
	doc := mustExtract(tt, cfbtest.Compound(streams), nil)
	var got []string
	var codeLocs, formLocs []gofastcore.Location
	for _, b := range doc.Parts[0].Blocks {
		line := b.Kind.String() + " " + b.Text
		switch {
		case b.Kind == gofastcore.KindNote:
			line = b.Attrs[gofastcore.AttrNoteType] + " " + b.Attrs[gofastcore.AttrField] + " " + b.Text
			if b.Attrs[gofastcore.AttrNoteType] == gofastcore.NoteField {
				codeLocs = append(codeLocs, b.Loc)
			} else {
				formLocs = append(formLocs, b.Loc)
			}
		case b.Attrs["control"] != "":
			line += " " + b.Attrs["control"] + " " + b.Attrs[gofastcore.AttrField]
			formLocs = append(formLocs, b.Loc)
		}
		got = append(got, line)
	}
	wantLines(tt, "blocks", got, []string{
		"paragraph Ada, , , , , Green.",
		"field Name FORMTEXT",
		"field Ticked FORMCHECKBOX", "paragraph checked checkbox Ticked",
		"field Unticked FORMCHECKBOX",
		"field DefaultOn FORMCHECKBOX", "paragraph checked checkbox DefaultOn",
		"field DefaultOff FORMCHECKBOX",
		"field Colour FORMDROPDOWN", "choices Colour Red\nGreen",
	})
	// The two ticked boxes are the second and fourth fields, the list the
	// sixth.
	if len(codeLocs) == 6 && len(formLocs) == 3 {
		for i, at := range []int{1, 3, 5} {
			if formLocs[i] != codeLocs[at] || formLocs[i].CharsLength < 2 {
				tt.Errorf("block %d of a field's data at %+v, its field's code at %+v", i, formLocs[i], codeLocs[at])
			}
		}
	}
	if _, ok := warning(doc.Warnings, gofastcore.WarnInputUnreadContent); ok {
		tt.Errorf("warnings: %+v", doc.Warnings)
	}
}

// The macros a form field of a Word document runs when it is entered and
// when it is left are named on the note of its code (entry_macro,
// exit_macro), and the field is a field that runs a macro, once however
// many it names, said in input.active_content.
func TestWordFormFieldMacros(tt *testing.T) {
	para, data := formParagraph(
		formCase{"FORMTEXT", "Ada", formFieldMacros(0, 0, 0, "Name", "CheckIn", "CheckOut")},
		formCase{"FORMCHECKBOX", "", formFieldMacros(1, 1, 0, "Ticked", "", "Recalc")},
		formCase{"FORMTEXT", "Bo", formFieldData(0, 0, 0, "Plain")},
	)
	streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{para}})
	streams["Data"] = data
	doc := mustExtract(tt, cfbtest.Compound(streams), nil)
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		if b.Attrs[gofastcore.AttrNoteType] == gofastcore.NoteField {
			got = append(got, b.Attrs[gofastcore.AttrField]+" ["+b.Attrs["entry_macro"]+"] ["+b.Attrs["exit_macro"]+"]")
		}
	}
	wantLines(tt, "code notes", got, []string{"Name [CheckIn] [CheckOut]", "Ticked [] [Recalc]", "Plain [] []"})
	w, ok := warning(doc.Warnings, gofastcore.WarnInputActiveContent)
	if !ok || w.Severity != gofastcore.SeverityInfo || w.Message != "2 fields that run a macro; none of it is run" {
		tt.Errorf("warnings: %+v", doc.Warnings)
	}
	if _, ok := warning(doc.Warnings, gofastcore.WarnInputUnreadContent); ok {
		tt.Errorf("warnings: %+v", doc.Warnings)
	}
	// Read a part at a time, as the command reads it, the same.
	f, err := gofastmsbin.OpenBytes(cfbtest.Compound(streams), nil)
	if err != nil {
		tt.Fatal(err)
	}
	defer f.Close()
	for _, err := range f.Parts(context.Background()) {
		if err != nil {
			tt.Fatal(err)
		}
	}
	if w2, ok := warning(f.Warnings(), gofastcore.WarnInputActiveContent); !ok || w2.Message != w.Message {
		tt.Errorf("a part at a time: %+v", f.Warnings())
	}
}

// A check box whose data cannot be read is counted, as a drop-down list
// is: its state is not known.
func TestWordFormCheckBoxUnread(tt *testing.T) {
	doc := mustExtract(tt, wordFileOf(t.DocFile{Main: []t.DocPara{{Text: "Agreed: \x13 FORMCHECKBOX \x14\x15."}}}), nil)
	if w, ok := warning(doc.Warnings, gofastcore.WarnInputUnreadContent); !ok || w.Message != "1 check box of a form field (its state)" {
		tt.Errorf("warnings: %+v", doc.Warnings)
	}
	for _, b := range doc.Parts[0].Blocks {
		if b.Text == "checked" {
			tt.Errorf("a check box whose data is not read gives %+v", b)
		}
	}
}

// A legacy drop-down form field has no result text: the entry chosen is
// in its data, and is text where the field stands: the entry its state
// names (FFDataBits.iRes, counted from 0, an entry with no text counted
// too), or where the state says none of its own (25), the one the list
// starts with (wDef). The choices note stays. A field with result text
// keeps it; an entry the list does not have, or one with no text, gives
// nothing. The field may have no separator, as Word writes it.
func TestWordLegacyDropDownChosenEntry(tt *testing.T) {
	entries := []string{"Red", "", "Green", "Blue"}
	var paras []t.DocPara
	var data []byte
	add := func(lead string, f formCase) {
		p, d := formParagraph(f)
		// The paragraph's data follows that of the ones before it.
		for i := range p.Runs {
			if len(p.Runs[i].Chpx) > 0 {
				n := len(data)
				p.Runs[i].Chpx = t.Cat(t.Sprm(0x0855, 1), t.Sprm(0x0806, 1), t.Sprm(0x6A03, byte(n), byte(n>>8), byte(n>>16), byte(n>>24)))
			}
		}
		p.Text = lead + p.Text
		p.Runs = append([]t.DocRun{{Len: len(lead)}}, p.Runs...)
		paras = append(paras, p)
		data = append(data, d...)
	}
	add("Result: ", formCase{code: "FORMDROPDOWN", data: formFieldData(2, 2, 3, "R", entries...)})
	add("Default: ", formCase{code: "FORMDROPDOWN", data: formFieldData(2, 25, 3, "D", entries...)})
	add("First: ", formCase{code: "FORMDROPDOWN", data: formFieldData(2, 0, 3, "F", entries...)})
	add("Shown: ", formCase{code: "FORMDROPDOWN", result: "Shown text", data: formFieldData(2, 2, 0, "S", entries...)})
	add("Past the list: ", formCase{code: "FORMDROPDOWN", data: formFieldData(2, 9, 0, "P", entries...)})
	add("No text: ", formCase{code: "FORMDROPDOWN", data: formFieldData(2, 1, 0, "N", entries...)})
	// With no separator, as Word writes the field.
	bare := "Bare: \x13 FORMDROPDOWN \x01\x15."
	at, n := strings.IndexByte(bare, 0x01), len(data)
	paras = append(paras, t.DocPara{Text: bare, Runs: []t.DocRun{{Len: at},
		{Len: 1, Chpx: t.Cat(t.Sprm(0x0855, 1), t.Sprm(0x0806, 1), t.Sprm(0x6A03, byte(n), byte(n>>8), byte(n>>16), byte(n>>24)))}, {Len: len(bare) - at - 1}}})
	data = append(data, formFieldData(2, 3, 0, "Bare", entries...)...)
	streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: paras})
	streams["Data"] = data
	for _, spans := range []bool{false, true} {
		doc := mustExtract(tt, cfbtest.Compound(streams), &gofastcore.Options{Spans: spans})
		var got []string
		for _, b := range doc.Parts[0].Blocks {
			line := b.Kind.String() + " " + b.Text
			if b.Kind == gofastcore.KindNote {
				line = b.Attrs[gofastcore.AttrNoteType] + " " + b.Attrs[gofastcore.AttrField] + " " + b.Text
			}
			got = append(got, line)
		}
		wantLines(tt, "blocks", got, []string{
			"paragraph Result: Green.", "field R FORMDROPDOWN", "choices R Red\nGreen\nBlue",
			"paragraph Default: Blue.", "field D FORMDROPDOWN", "choices D Red\nGreen\nBlue",
			"paragraph First: Red.", "field F FORMDROPDOWN", "choices F Red\nGreen\nBlue",
			"paragraph Shown: Shown text.", "field S FORMDROPDOWN", "choices S Red\nGreen\nBlue",
			"paragraph Past the list: .", "field P FORMDROPDOWN", "choices P Red\nGreen\nBlue",
			"paragraph No text: .", "field N FORMDROPDOWN", "choices N Red\nGreen\nBlue",
			"paragraph Bare: Blue.", "field Bare FORMDROPDOWN", "choices Bare Red\nGreen\nBlue",
		})
	}
}

// The state 25 of a drop-down list says it has no result of its own, and
// the list shows the entry it starts with, only in a list that has no
// entry 25 (Word's lists hold 25 entries at most): in one that does, 25
// names that entry, as go-fast-rtf reads \ffres25. It gave the entry the
// list starts with there too.
func TestWordLegacyDropDownEntry25(tt *testing.T) {
	entries := func(n int) []string {
		var out []string
		for i := range n {
			out = append(out, "E"+strconv.Itoa(i))
		}
		return out
	}
	for _, c := range []struct {
		n    int
		want string
	}{
		{25, "E3"}, // no entry 25: the default, wDef 3
		{26, "E25"},
		{30, "E25"},
	} {
		p, data := formParagraph(formCase{code: "FORMDROPDOWN", data: formFieldData(2, 25, 3, "D", entries(c.n)...)})
		streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{p}})
		streams["Data"] = data
		doc := mustExtract(tt, cfbtest.Compound(streams), nil)
		if got := doc.Parts[0].Blocks[0].Text; !strings.Contains(got, c.want) || strings.Contains(got, c.want+"0") {
			tt.Errorf("a list of %d entries: %q, want the entry %s", c.n, got, c.want)
		}
	}
}
