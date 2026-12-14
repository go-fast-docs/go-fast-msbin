package gofastmsbin_test

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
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
