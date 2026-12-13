package gofastmsbin_test

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// A numbered level whose label holds control characters: they are no
// text, in a label as in a paragraph, so they are left out of the
// marker and counted in text.control_characters_removed. The document
// was not valid before: its markers held them (found by FuzzWord).
func TestWordListLabelControlCharacters(tt *testing.T) {
	// One list of one decimal level, whose label is: a vertical tab, the
	// number, U+0080, a full stop.
	level := t.Cat(t.U32(1), []byte{0, 0}, make([]byte, 18), []byte{0, 0, 0, 0}, t.U16(4, 0x000B, 0, 0x0080, '.'))
	lst := t.Cat(t.U16(1), t.U32(7), t.U32(0), t.U16(0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF, 0x0FFF), []byte{1, 0}, level)
	lfo := t.Cat(t.U32(1), t.U32(7), make([]byte, 12), []byte{0xFF, 0xFF, 0xFF, 0xFF})
	item := func(text string) t.DocPara { return t.DocPara{Text: text, Papx: t.Sprm(0x460B, 1, 0)} }
	doc := mustExtract(tt, wordFileOf(t.DocFile{Lists: lst, ListOverrides: lfo, Main: []t.DocPara{item("a"), item("b")}}), nil)
	if err := doc.Validate(); err != nil {
		tt.Fatal(err)
	}
	blocks := doc.Parts[0].Blocks
	if len(blocks) != 2 || blocks[0].Marker != "1." || blocks[1].Marker != "2." {
		tt.Errorf("blocks %+v, want the markers 1. and 2.", blocks)
	}
	if w, ok := warning(doc.Parts[0].Warnings, gofastcore.WarnTextControlCharactersRemoved); !ok || w.Message != "2" {
		tt.Errorf("warnings %+v, want 2 control characters removed", doc.Parts[0].Warnings)
	}
}
