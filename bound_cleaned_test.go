// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-core/clean"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// A field's code is cut at 65,536 bytes, and the code given is no longer
// than that either: a code within the bound as it is read whose code
// points from U+0080 to U+009F are written as characters of three bytes
// is cut where it passes the bound, and said to be.
func TestFieldCodeBoundIsOfTheCodeGiven(tt *testing.T) {
	const bound = 1 << 16
	// 30,000 code points of two bytes: 60,000 bytes read, 90,000 written.
	code := " QUOTE " + strings.Repeat("\u0081", 30000) + " "
	doc := mustExtract(tt, wordFileOf(t.DocFile{Main: []t.DocPara{{Text: "\x13" + code + "\x14shown\x15"}}}), nil)
	var note *gofastcore.Block
	for i, b := range doc.Parts[0].Blocks {
		if b.Kind == gofastcore.KindNote && b.Attrs[gofastcore.AttrStored] == gofastcore.StoredFieldCode {
			note = &doc.Parts[0].Blocks[i]
		}
	}
	if note == nil {
		tt.Fatalf("no field code: %+v", doc.Parts[0].Blocks)
	}
	if len(note.Text) > bound || len(note.Text) < bound-3 || !strings.HasSuffix(note.Text, "�") {
		tt.Errorf("the code given is %d bytes, want the %d of the bound, cut at a character", len(note.Text), bound)
	}
	if _, ok := partWarning(doc.Parts[0], gofastcore.WarnLimitExceeded, "field codes longer than"); !ok {
		tt.Errorf("no warning says the code was cut: %+v", doc.Parts[0].Warnings)
	}
	// A code that is within the bound as given is whole, and nothing is said.
	doc = mustExtract(tt, wordFileOf(t.DocFile{Main: []t.DocPara{{Text: "\x13 QUOTE " + strings.Repeat("\u0081", 20000) + " \x14shown\x15"}}}), nil)
	if _, ok := partWarning(doc.Parts[0], gofastcore.WarnLimitExceeded, "field codes longer than"); ok {
		tt.Errorf("a code of 60,007 bytes is said to be cut")
	}
}

// What is cut off a field's code is not counted: the counts are those of
// the part given, in a Word 97 document and in one of Word 6.
func TestFieldCodeCutIsNotCounted(tt *testing.T) {
	const bound = 1 << 16
	code := " QUOTE " + strings.Repeat("\u0081", 30000) + " "
	word6 := func() []byte {
		return cfbtest.Compound(map[string][]byte{"WordDocument": t.Word6Doc{Lid: 0x0409,
			Text: "\x13 QUOTE " + strings.Repeat("\x81", 30000) + " \x14shown\x15\r"}.Stream()})
	}
	for name, data := range map[string][]byte{
		"word":   wordFileOf(t.DocFile{Main: []t.DocPara{{Text: "\x13" + code + "\x14shown\x15"}}}),
		"word 6": word6(),
	} {
		doc := mustExtract(tt, data, nil)
		given := 0
		for _, b := range doc.Parts[0].Blocks {
			if b.Attrs[gofastcore.AttrStored] == gofastcore.StoredFieldCode {
				if len(b.Text) > bound || len(b.Text) < bound-3 {
					tt.Errorf("%s: the code given is %d bytes, want the %d of the bound, cut at a character", name, len(b.Text), bound)
				}
				given = strings.Count(b.Text, "\ufffd")
			}
		}
		if given == 0 {
			tt.Fatalf("%s: no field code: %+v", name, doc.Parts[0].Blocks)
		}
		c1Warnings(tt, name, doc.Parts[0].Warnings, 0, given, "")
		if _, ok := partWarning(doc.Parts[0], gofastcore.WarnLimitExceeded, "field codes longer than"); !ok {
			tt.Errorf("%s: no warning says the code was cut: %+v", name, doc.Parts[0].Warnings)
		}
	}
}

// A field's code that passes its bound in the middle of a character is
// cut before the character, and is said to be cut: the last character was
// left out and nothing said so.
func TestFieldCodeCutInACharacter(tt *testing.T) {
	const bound = 1 << 16
	code := "QUOTE " + strings.Repeat("x", bound-7) + "\u00e9"
	doc := mustExtract(tt, wordFileOf(t.DocFile{Main: []t.DocPara{{Text: "\x13" + code + "\x14shown\x15"}}}), nil)
	got := ""
	for _, b := range doc.Parts[0].Blocks {
		if b.Attrs[gofastcore.AttrStored] == gofastcore.StoredFieldCode {
			got = b.Text
		}
	}
	if got != strings.TrimSuffix(code, "\u00e9") {
		tt.Errorf("the code given is %d bytes and ends %q, want the %d before the character", len(got), got[max(len(got)-4, 0):], bound-1)
	}
	if _, ok := partWarning(doc.Parts[0], gofastcore.WarnLimitExceeded, "field codes longer than"); !ok {
		tt.Errorf("nothing says the code was cut: %+v", doc.Parts[0].Warnings)
	}
}

// A document property's value, and a custom property's name, are no
// longer as given than their bounds: one within the bound as stored,
// whose characters are written longer than they are read, is cut where it
// passes the bound, said to be, and counted for what is given.
func TestPropertyBoundsAreOfTheTextGiven(tt *testing.T) {
	const bound, nameBound = 64 << 10, clean.MaxLabel
	streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{{Text: "Body."}}})
	streams["\x05SummaryInformation"] = t.PropertyStream(t.Section{Format: t.FmtSummary, CodePage: 1200, Props: []t.Prop{
		{ID: 2, Value: t.Wide(strings.Repeat("\u0092", 40000))}}})
	streams["\x05DocumentSummaryInformation"] = t.PropertyStream(
		t.Section{Format: t.FmtDocSummary, CodePage: 1200, Props: []t.Prop{{ID: 2, Value: t.Wide("cat")}}},
		t.Section{Format: t.FmtUser, CodePage: 1200, Props: []t.Prop{{ID: 2, Name: strings.Repeat("\u0093", 2000), Value: t.Wide("v")}}})
	doc := mustExtract(tt, cfbtest.Compound(streams), nil)
	title := doc.Metadata.Title
	if len(title) != bound-1 || strings.Trim(title, "\u2019") != "" {
		tt.Errorf("the title given is %d bytes, want %d: the characters of three bytes that fit in %d", len(title), bound-1, bound)
	}
	name := ""
	for _, p := range doc.Parts {
		for _, b := range p.Blocks {
			if b.Attrs[gofastcore.AttrStored] == gofastcore.StoredCustomProperty {
				name = b.Attrs[gofastcore.AttrName]
			}
		}
	}
	if len(name) > nameBound || len(name) < nameBound-3 || strings.Trim(name, "\u201c") != "" {
		tt.Errorf("the name given is %d bytes, want those of the characters that fit in %d", len(name), nameBound)
	}
	all := ""
	for _, w := range doc.Warnings {
		all += w.Message + "\n"
	}
	for _, want := range []string{
		fmt.Sprintf("document property values longer than %d bytes were cut there (1 value, %d bytes left out)", bound, 3*40000-len(title)),
		fmt.Sprintf("names of custom document properties longer than %d bytes were cut there (1 name, %d bytes left out)", nameBound, 3*2000-len(name)),
		gofastcore.C1ReadAsWindows1252Message((len(title)+len(name))/3, 0, "the document properties"),
	} {
		if !strings.Contains(all, want) {
			tt.Errorf("no warning says %q:\n%s", want, all)
		}
	}
}
