// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-msbin"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// wantAltNotes checks what a file gives without its pictures
// (ImagesNone) against what it gives with them: each image block with
// alternative text is a note of type attribute with that text, named
// wzDescription as the format names it, where the image block stood
// (the same location, the same declaration); an image block with none
// gives nothing; every other block is as it was; and a part of pictures
// alone is still part.image_only. It returns the notes, as their texts,
// and fails where there are not as many as want.
func wantAltNotes(tt *testing.T, name string, data []byte, want int) []string {
	tt.Helper()
	on := mustExtract(tt, data, nil)
	none := mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesNone})
	if len(on.Parts) != len(none.Parts) {
		tt.Fatalf("%s: %d parts with pictures, %d without", name, len(on.Parts), len(none.Parts))
	}
	var notes []string
	for i := range on.Parts {
		var expect []gofastcore.Block
		for _, b := range on.Parts[i].Blocks {
			if b.Kind != gofastcore.KindImage {
				expect = append(expect, b)
				continue
			}
			if b.Text == "" {
				continue
			}
			notes = append(notes, b.Text)
			expect = append(expect, gofastcore.Block{Kind: gofastcore.KindNote, Text: b.Text, Loc: b.Loc, Display: b.Display, Spans: b.Spans,
				Attrs: map[string]string{"type": "attribute", "attribute": "wzDescription"}})
		}
		got := none.Parts[i].Blocks
		if len(got) != len(expect) {
			tt.Errorf("%s, part %d: %d blocks without pictures, want %d:\n%+v", name, i+1, len(got), len(expect), got)
			continue
		}
		for k := range got {
			if !reflect.DeepEqual(got[k], expect[k]) {
				tt.Errorf("%s, part %d, block %d:\n got %+v\nwant %+v", name, i+1, k, got[k], expect[k])
			}
		}
		_, was := warning(on.Parts[i].Warnings, gofastcore.WarnPartImageOnly)
		if _, is := warning(none.Parts[i].Warnings, gofastcore.WarnPartImageOnly); is != was {
			tt.Errorf("%s, part %d: part.image_only %v without pictures, %v with them", name, i+1, is, was)
		}
	}
	if len(notes) != want {
		tt.Errorf("%s: %d notes of alternative text %q, want %d", name, len(notes), notes, want)
	}
	return notes
}

// Without pictures (ImagesNone), the alternative text of a Word
// document's pictures is kept: of a picture in the line of the text, of
// a shape drawn over the page, of a picture in a header, each a note
// where the picture stood; a hidden picture's note is hidden; a picture
// with no alternative text gives nothing.
func TestWordAltTextWithoutPictures(tt *testing.T) {
	first, plain, third := wordInlinePicture("A chart of sales"), wordInlinePicture(""), wordInlinePicture("in hidden text")
	at := []int{0, len(first), len(first) + len(plain)}
	text := "See \x01 and \x01 and \x01 and \x08\x08\x08."
	pic := func(n int, more ...byte) t.DocRun { return t.DocRun{Len: 1, Chpx: t.Cat(wordPictureAt(n), more)} }
	special := t.Sprm(0x0855, 1)
	runs := []t.DocRun{{Len: 4}, pic(at[0]), {Len: 5}, pic(at[1]), {Len: 5}, pic(at[2], t.Sprm(0x083C, 1)...), {Len: 5}, {Len: 3, Chpx: special}, {Len: 1}}
	png := t.Art(0, 0x6E0, 0xF01E, t.Cat(make([]byte, 16), []byte{0xFF}, t.PNG(4, 3))...)
	entry := t.Art(2, 6, 0xF007, t.Cat([]byte{6, 6}, make([]byte, 16), t.U16(0xFF), t.U32(uint32(len(png))), t.U32(1), t.U32(0), []byte{0, 0, 0, 0}, png)...)
	group := t.ArtContainer(0xF000, t.Art(0, 0, 0xF006, make([]byte, 16)...), t.ArtContainer(0xF001, entry))
	blip := t.ArtProp{ID: 0x0104, Value: 1}
	alt := func(s string) t.ArtProp { return t.ArtProp{ID: 0x0381, Text: s} }
	drawing := func(shapes ...[]byte) []byte {
		return t.ArtContainer(0xF002, t.ArtContainer(0xF003, append([][]byte{wordShape(1, true)}, shapes...)...))
	}
	main := drawing(wordShape(10, false, blip, alt("A floating logo")), wordShape(11, false, blip),
		wordShape(12, false, blip, alt("A hidden shape"), t.ArtProp{ID: 0x03BF, Value: hiddenShape}))
	header := drawing(wordShape(20, false, blip, alt("Header logo")))
	anchor := strings.IndexByte(text, 0x08)
	streams := t.WordStreams(t.DocFile{
		Styles:     docStyles,
		Main:       []t.DocPara{{Text: text, Runs: runs}, {Text: "After."}},
		Header:     []t.DocPara{{Text: "Top \x08", Runs: []t.DocRun{{Len: 4}, {Len: 1, Chpx: special}}}},
		Drawing:    t.Cat(group, []byte{0}, main, []byte{1}, header),
		Anchors:    []t.DocAnchor{{CP: anchor, Shape: 10}, {CP: anchor + 1, Shape: 11}, {CP: anchor + 2, Shape: 12}},
		HdrAnchors: []t.DocAnchor{{CP: 4, Shape: 20}},
	})
	streams["Data"] = t.Cat(first, plain, third)
	data := cfbtest.Compound(streams)
	got := wantAltNotes(tt, "a document", data, 5)
	if want := []string{"Header logo", "A chart of sales", "in hidden text", "A floating logo", "A hidden shape"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("notes %q, want %q", got, want)
	}
	// The notes of the hidden picture and of the hidden shape are
	// hidden, as their image blocks are; the others are not.
	none := mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesNone})
	hidden := map[string]bool{}
	for _, b := range none.Parts[0].Blocks {
		if b.Kind == gofastcore.KindNote && b.Attrs["attribute"] == "wzDescription" {
			hidden[b.Text] = b.Display&gofastcore.DisplayHidden != 0
			if b.Loc.CharsLength == 0 {
				tt.Errorf("%q: no location: %+v", b.Text, b.Loc)
			}
		}
	}
	if want := map[string]bool{"Header logo": false, "A chart of sales": false, "in hidden text": true, "A floating logo": false, "A hidden shape": true}; !reflect.DeepEqual(hidden, want) {
		tt.Errorf("hidden: %v, want %v", hidden, want)
	}

	// A picture between two paragraphs of code parts them, with
	// alternative text or with none, as its image block does: the
	// blocks around a picture are the same without pictures.
	for _, alt := range []string{"Between", ""} {
		streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{
			{Text: "first \x01", Style: 5, Runs: []t.DocRun{{Len: 6}, pic(0)}}, {Text: "second", Style: 5}, {Text: "third", Style: 5}}})
		streams["Data"] = wordInlinePicture(alt)
		data := cfbtest.Compound(streams)
		wantAltNotes(tt, "a picture in code", data, len(alt)/7)
		doc := mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesNone})
		var got []string
		for _, b := range doc.Parts[0].Blocks {
			got = append(got, b.Kind.String()+" "+b.Text)
		}
		want := []string{"code first", "code second\nthird"}
		if alt != "" {
			want = []string{"code first", "note Between", "code second\nthird"}
		}
		if !reflect.DeepEqual(got, want) {
			tt.Errorf("a picture in code, alternative text %q: %q, want %q", alt, got, want)
		}
	}

	// A document of one picture and no text is part.image_only with its
	// picture and without it, with alternative text and with none.
	for _, alt := range []string{"All there is", ""} {
		streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{{Text: "\x01", Runs: []t.DocRun{pic(0)}}}})
		streams["Data"] = wordInlinePicture(alt)
		data := cfbtest.Compound(streams)
		n := 1
		if alt == "" {
			n = 0
		}
		wantAltNotes(tt, "a picture alone", data, n)
		doc := mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesNone})
		if _, ok := warning(doc.Parts[0].Warnings, gofastcore.WarnPartImageOnly); !ok || len(doc.Parts[0].Blocks) != n {
			tt.Errorf("a picture alone, alternative text %q: %+v, %+v", alt, doc.Parts[0].Blocks, doc.Parts[0].Warnings)
		}
	}
}

// Without pictures, the alternative text of a sheet's pictures is kept,
// each a note at the picture's cell; a picture with none gives nothing.
func TestWorkbookAltTextWithoutPictures(tt *testing.T) {
	globals := [][]byte{t.DrawingGroup(t.PNG(3, 2))}
	blip := t.ArtProp{ID: 0x0104, Value: 1}
	alt := func(s string) t.ArtProp { return t.ArtProp{ID: 0x0381, Text: s} }
	sheet := [][]byte{
		t.Label(0, 0, xfGeneral, "x"),
		t.MsoDrawing(t.ArtShape(1, 2, 2, blip, alt("A red dot"))), t.Obj(8, 1),
		t.MsoDrawing(t.ArtShape(2, 4, 3, blip)), t.Obj(8, 2),
		t.MsoDrawing(t.ArtShape(3, 6, 5, blip, alt("A hidden picture"), t.ArtProp{ID: 0x03BF, Value: hiddenShape})), t.Obj(8, 3),
	}
	alone := [][]byte{t.MsoDrawing(t.ArtShape(1, 1, 1, blip, alt("All there is"))), t.Obj(8, 1)}
	data := book(globals, t.Sheet{Name: "Data", Records: sheet}, t.Sheet{Name: "Picture", Records: alone})
	got := wantAltNotes(tt, "a workbook", data, 3)
	if want := []string{"A red dot", "A hidden picture", "All there is"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("notes %q, want %q", got, want)
	}
	none := mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesNone})
	var at []string
	for _, b := range none.Parts[0].Blocks {
		if b.Kind == gofastcore.KindNote {
			at = append(at, b.Loc.Range)
			if hidden := b.Display&gofastcore.DisplayHidden != 0; hidden != (b.Text == "A hidden picture") {
				tt.Errorf("%q: hidden %v", b.Text, hidden)
			}
		}
	}
	if want := []string{"C3", "G6"}; !reflect.DeepEqual(at, want) {
		tt.Errorf("the notes are at %q, want %q", at, want)
	}
	// The sheet of a picture alone is part.image_only, with its note.
	if _, ok := warning(none.Parts[1].Warnings, gofastcore.WarnPartImageOnly); !ok || len(none.Parts[1].Blocks) != 1 {
		tt.Errorf("a picture alone: %+v, %+v", none.Parts[1].Blocks, none.Parts[1].Warnings)
	}
}

// Without pictures, the alternative text of a slide's pictures and of
// its master's is kept, each a note where the picture stood on the
// slide; a picture with none gives nothing.
func TestPresentationAltTextWithoutPictures(tt *testing.T) {
	group, pictures := t.PPTPictures(t.PNG(4, 3))
	picture := func(left int16, props ...t.ArtProp) []byte {
		props = append(props, t.ArtProp{ID: 0x0104, Value: 1})
		return t.PPTShape{Top: 1000, Left: left, Right: left + 500, Bottom: 1400, Props: props}.Bytes()
	}
	alt := func(s string) t.ArtProp { return t.ArtProp{ID: 0x0381, Text: s} }
	deck := pptDeck{
		doc:    [][]byte{group},
		master: [][]byte{t.PPTShapes(picture(5000, alt("The company's logo")))},
		slides: []pptSlide{
			{outline: t.PPTText(0, "One"), shapes: [][]byte{
				t.PPTShape{Top: 100, Left: 100, Right: 900, Bottom: 300, Placeholder: 13, OutlineRef: 1}.Bytes(),
				picture(100, alt("A chart of sales")),
				picture(700),
				picture(1300, alt("A hidden picture"), t.ArtProp{ID: 0x03BF, Value: hiddenShape}),
			}},
			{alone: true, shapes: [][]byte{picture(100, alt("All there is"))}},
		},
	}
	streams := deck.file().Streams()
	streams["Pictures"] = pictures
	data := cfbtest.Compound(streams)
	got := wantAltNotes(tt, "a presentation", data, 5)
	if want := []string{"A chart of sales", "A hidden picture", "The company's logo", "All there is", "The company's logo"}; !reflect.DeepEqual(got, want) {
		tt.Errorf("notes %q, want %q", got, want)
	}
	none := mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesNone})
	for _, b := range none.Parts[0].Blocks {
		if b.Kind != gofastcore.KindNote {
			continue
		}
		if b.Loc.BBox == (gofastcore.Rect{}) {
			tt.Errorf("%q: no box: %+v", b.Text, b.Loc)
		}
		if hidden := b.Display&gofastcore.DisplayHidden != 0; hidden != (b.Text == "A hidden picture") {
			tt.Errorf("%q: hidden %v", b.Text, hidden)
		}
	}
	// The slide of a picture alone is part.image_only, with its note.
	if _, ok := warning(none.Parts[1].Warnings, gofastcore.WarnPartImageOnly); !ok {
		tt.Errorf("a picture alone: %+v, %+v", none.Parts[1].Blocks, none.Parts[1].Warnings)
	}
}

// A master no slide follows, given in the stored part (UnusedMasters),
// that holds a picture and nothing else: the stored part is
// part.image_only with the picture and without it, and without it the
// picture's alternative text is a note, marked as the master's blocks
// are; a picture with none gives nothing.
func TestStoredMasterAltTextWithoutPictures(tt *testing.T) {
	group, pictures := t.PPTPictures(t.PNG(4, 3))
	for _, alt := range []string{"A spare logo", ""} {
		props := []t.ArtProp{{ID: 0x0104, Value: 1}}
		if alt != "" {
			props = append(props, t.ArtProp{ID: 0x0381, Text: alt})
		}
		deck := pptDeck{
			doc:    [][]byte{group},
			slides: []pptSlide{{outline: t.PPTText(0, "One"), shapes: [][]byte{t.PPTShape{Top: 100, Left: 100, Right: 900, Bottom: 300, Placeholder: 13, OutlineRef: 1}.Bytes()}, layout: 1}},
		}
		objects := deck.all()
		objects[5] = t.PPTContainer(t.PPTMainMaster, 0, t.PPTSlideAtom(1, 0, 0, false),
			t.PPTShapes(t.PPTShape{Top: 1000, Left: 100, Right: 600, Bottom: 1400, Props: props}.Bytes()), t.PPTCString(2, "Spare Design"))
		objects[pptDoc] = t.PPTContainer(t.PPTDocument, 0, t.PPTDocumentAtom(5760, 4320, 1, false), group,
			t.PPTContainer(t.PPTSlideList, 1, t.PPTSlidePersist(pptMaster, masterID), t.PPTSlidePersist(5, masterID+1)),
			t.PPTContainer(t.PPTSlideList, 0, t.PPTSlidePersist(10, 256), t.PPTText(0, "One")))
		var f t.PPTFile
		f.Edit(pptDoc, objects)
		streams := f.Streams()
		streams["Pictures"] = pictures
		data := cfbtest.Compound(streams)
		with := mustExtract(tt, data, &gofastcore.Options{UnusedMasters: true})
		none := mustExtract(tt, data, &gofastcore.Options{UnusedMasters: true, Images: gofastcore.ImagesNone})
		if len(with.Parts) != 2 || len(none.Parts) != 2 {
			tt.Fatalf("alternative text %q: %d parts with pictures, %d without", alt, len(with.Parts), len(none.Parts))
		}
		if b := with.Parts[1].Blocks; len(b) != 1 || b[0].Kind != gofastcore.KindImage || b[0].Text != alt {
			tt.Fatalf("alternative text %q, with pictures: %+v", alt, b)
		}
		for _, doc := range []*gofastcore.Document{with, none} {
			if _, ok := warning(doc.Parts[1].Warnings, gofastcore.WarnPartImageOnly); !ok {
				tt.Errorf("alternative text %q: the stored part is not part.image_only: %+v", alt, doc.Parts[1].Warnings)
			}
		}
		b := none.Parts[1].Blocks
		if alt == "" {
			if len(b) != 0 {
				tt.Errorf("no alternative text: %+v", b)
			}
			continue
		}
		want := map[string]string{"type": "attribute", "attribute": "wzDescription", "stored": "master", "name": "Spare Design"}
		if len(b) != 1 || b[0].Kind != gofastcore.KindNote || b[0].Text != alt || !reflect.DeepEqual(b[0].Attrs, want) || b[0].Loc != with.Parts[1].Blocks[0].Loc {
			tt.Errorf("without pictures: %+v, want a note %q with %v at %+v", b, alt, want, with.Parts[1].Blocks[0].Loc)
		}
	}
}

// Over the corpus, a file read without its pictures gives what it gives
// with them, but for the pictures: each with alternative text a note of
// it where it stood, each with none nothing (withoutPictures). Held-out
// files are run like the others and only counted.
func TestAltTextWithoutPicturesOverTheCorpus(tt *testing.T) {
	if testing.Short() {
		tt.Skip("reads the corpus twice")
	}
	entries, err := t.Corpus("testdata")
	if err != nil {
		tt.Fatal(err)
	}
	if len(entries) == 0 {
		tt.Skip("the corpus is not downloaded: python3 testdata/fetch.py")
	}
	var read, files, notes int
	heldOut := map[string]int{}
	var bySet [2][2]int // development and held-out: the notes, and those with a reason
	for _, e := range entries {
		with, err := gofastmsbin.ExtractFile(context.Background(), e.Path, nil)
		none, err0 := gofastmsbin.ExtractFile(context.Background(), e.Path, &gofastcore.Options{Images: gofastcore.ImagesNone})
		diff := ""
		switch {
		case (err == nil) != (err0 == nil):
			diff = fmt.Sprintf("an error one way only: with pictures %v, without %v", err, err0)
		case err == nil:
			read++
			var n int
			if n, diff = withoutPictures(with, none); n > 0 {
				files++
				notes += n
			}
			if diff == "" {
				set := 0
				if e.HeldOut() {
					set = 1
				}
				for i := range none.Parts {
					for k := range none.Parts[i].Blocks {
						if b := &none.Parts[i].Blocks[k]; b.Kind == gofastcore.KindNote && b.Attrs["attribute"] == "wzDescription" {
							bySet[set][0]++
							if b.Display != 0 {
								bySet[set][1]++
							}
						}
					}
				}
			}
		}
		switch {
		case diff == "":
		case e.HeldOut():
			// Counted by the kind of difference, and not shown.
			kind, _, _ := strings.Cut(diff, ":")
			heldOut[e.Format+": "+kind]++
		default:
			tt.Errorf("%s: %s", name(e), diff)
		}
	}
	for kind, n := range heldOut {
		tt.Errorf("%d held-out files differ without their pictures: %s", n, kind)
	}
	tt.Logf("%d files, %d read; %d of them have pictures with alternative text, %d notes of it without pictures", len(entries), read, files, notes)
	tt.Logf("notes that carry what the file declares of the picture (hidden): %d of %d in the development files, %d of %d in the held-out files", bySet[0][1], bySet[0][0], bySet[1][1], bySet[1][0])
}
