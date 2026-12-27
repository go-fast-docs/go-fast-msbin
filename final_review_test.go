// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// rvStore is the drawing group of the pictures of records that name their
// places in a stream: for each offset in offs, an entry that names a record
// size bytes long there.
func rvStore(offs []uint32, size uint32) []byte {
	var e [][]byte
	for _, o := range offs {
		e = append(e, t.Art(2, 2, 0xF007, t.Cat([]byte{2, 2}, make([]byte, 16), t.U16(0xFF), t.U32(size), t.U32(1), t.U32(o), []byte{0, 0, 0, 0})...))
	}
	return t.ArtContainer(0xF000, t.Art(0, 0, 0xF006, make([]byte, 16)...), t.ArtContainer(0xF001, e...))
}

// rvDeck is a presentation whose store is the given drawing group, and whose
// Pictures stream is stream.
func rvDeck(deck pptDeck, store, stream []byte) []byte {
	deck.doc = append(deck.doc, t.PPTContainer(t.PPTDrawingGroup, 0, store))
	s := deck.file().Streams()
	s["Pictures"] = stream
	return cfbtest.Compound(s)
}

// pictureTexts returns the text of every note of type picture_text in doc, in
// the order they are given.
func pictureTexts(doc *gofastcore.Document) []string {
	var out []string
	for i := range doc.Parts {
		for j := range doc.Parts[i].Blocks {
			b := &doc.Parts[i].Blocks[j]
			if b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText {
				out = append(out, b.Text)
			}
		}
	}
	return out
}

// imageBlocks counts the image blocks of doc.
func imageBlocks(doc *gofastcore.Document) int {
	n := 0
	for i := range doc.Parts {
		for j := range doc.Parts[i].Blocks {
			if doc.Parts[i].Blocks[j].Image != nil {
				n++
			}
		}
	}
	return n
}

// anyWarning returns the first warning of the given code among the document's
// and its parts'.
func anyWarning(doc *gofastcore.Document, code string) (gofastcore.Warning, bool) {
	for _, w := range doc.Warnings {
		if w.Code == code {
			return w, true
		}
	}
	for _, w := range doc.AllWarnings() {
		if w.Code == code {
			return w, true
		}
	}
	return gofastcore.Warning{}, false
}

// TestDrawingOneOffset: one uncompressed drawing is read once however many
// store entries name it, and what is gone over is taken from the decode
// budget.
func TestDrawingOneOffset(tt *testing.T) {
	// (1) k entries at one offset, one drawing, no limit. Each entry is a
	// picture of its own (its own name in the store), shown on a slide of
	// its own, so its text is given once each: docs/pictures.md's "a drawing
	// shown many times has its text once" is of one picture shown at many
	// places, and here each place shows a distinct entry, all of which name
	// the same bytes. The drawing is read once for them all, though.
	const k = 40
	f := emf(nil, false, "drawing text", "more text")
	blip := t.Art(0, 0x3D4, 0xF01A, t.Cat(make([]byte, 16), t.U32(uint32(len(f))), make([]byte, 24), t.U32(uint32(len(f))), []byte{0xFE, 0xFE}, f)...)
	deck := pptDeck{}
	for i := range k {
		deck.slides = append(deck.slides, pptSlide{shapes: [][]byte{slideDrawing(100, uint32(i+1), nil)}})
	}
	data := rvDeck(deck, rvStore(make([]uint32, k), uint32(len(blip))), blip)

	for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesNone, gofastcore.ImagesMeta, gofastcore.ImagesData} {
		var first []byte
		for _, workers := range []int{1, 4} {
			doc := mustExtract(tt, data, &gofastcore.Options{Images: mode, Workers: workers})
			notes := pictureTexts(doc)
			wantImgs := k
			if mode == gofastcore.ImagesNone {
				wantImgs = 0
			}
			if imageBlocks(doc) != wantImgs {
				tt.Errorf("images %v, %d workers: %d images, want %d", mode, workers, imageBlocks(doc), wantImgs)
			}
			if len(notes) != k {
				tt.Fatalf("images %v, %d workers: %d notes, want %d", mode, workers, len(notes), k)
			}
			for _, n := range notes {
				if n != "drawing text\nmore text" {
					tt.Errorf("images %v, %d workers: a note %q", mode, workers, n)
				}
			}
			if len(doc.Warnings) != 0 {
				tt.Errorf("images %v, %d workers: %v", mode, workers, doc.Warnings)
			}
			js, err := json.Marshal(doc.Parts)
			if err != nil {
				tt.Fatal(err)
			}
			if first == nil {
				first = js
			} else if !bytes.Equal(js, first) {
				tt.Errorf("images %v: %d workers give another document", mode, workers)
			}
		}
	}

	// (2) A text drawing of ~200 KiB, a limit a little above its size: no
	// limit.exceeded, which proves the one body is read once, not per entry.
	big := emf(nil, false, strings.Repeat("label ", 20000))
	bigBlip := t.Art(0, 0x3D4, 0xF01A, t.Cat(make([]byte, 16), t.U32(uint32(len(big))), make([]byte, 24), t.U32(uint32(len(big))), []byte{0xFE, 0xFE}, big)...)
	deck = pptDeck{}
	for i := range k {
		deck.slides = append(deck.slides, pptSlide{shapes: [][]byte{slideDrawing(100, uint32(i+1), nil)}})
	}
	data = rvDeck(deck, rvStore(make([]uint32, k), uint32(len(bigBlip))), bigBlip)
	limit := int64(len(bigBlip) + len(bigBlip)/2)
	doc := mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesNone, Limits: gofastcore.Limits{MaxDecodedBytes: limit}})
	if _, limited := anyWarning(doc, gofastcore.WarnLimitExceeded); limited {
		tt.Errorf("one body read once: limit.exceeded under a limit of %d (the drawing is %d bytes)", limit, len(big))
	}
	if limit >= 2*int64(len(big)) {
		tt.Errorf("the limit %d is not less than twice the drawing (%d bytes)", limit, len(big))
	}

	// (3) Records lying over one another, every 16 bytes a head that says it
	// goes to the end: each record gone over is charged against the budget, so
	// 256 records of up to 256 KiB each cannot fit in 1 MiB.
	const n = 256
	stream := make([]byte, n<<10)
	for i := 0; i+16 <= len(stream); i += 16 {
		binary.LittleEndian.PutUint16(stream[i:], 0x3D4<<4)
		binary.LittleEndian.PutUint16(stream[i+2:], 0xF01A)
		binary.LittleEndian.PutUint32(stream[i+4:], 0x7FFFFFFF)
		if i+56 < len(stream) {
			stream[i+56] = 0xFE // the byte that says the EMF is not compressed
		}
	}
	offs := make([]uint32, n)
	for i := range offs {
		offs[i] = uint32(i * 16)
	}
	deck = pptDeck{}
	for i := range n {
		s := i / 50
		for len(deck.slides) <= s {
			deck.slides = append(deck.slides, pptSlide{})
		}
		deck.slides[s].shapes = append(deck.slides[s].shapes, slideDrawing(int16(i%50), uint32(i+1), nil))
	}
	data = rvDeck(deck, rvStore(offs, 100), stream)
	doc = mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesNone, Limits: gofastcore.Limits{MaxDecodedBytes: 1 << 20}})
	w, limited := anyWarning(doc, gofastcore.WarnLimitExceeded)
	if !limited {
		tt.Fatalf("overlapping records: no limit.exceeded, warnings %v", doc.Warnings)
	}
	const want = "the limit on decoded bytes (Limits.MaxDecodedBytes) was reached; pictures from there on are named and not read, and charts and equations are not read"
	if w.Code != gofastcore.WarnLimitExceeded || w.Message != want {
		tt.Errorf("overlapping records: code %q message %q, want code %q message %q", w.Code, w.Message, gofastcore.WarnLimitExceeded, want)
	}
}

// TestDrawingBrokenHead: a drawing whose compressed head is broken counts as
// damaged, like one whose compressed end is broken.
func TestDrawingBrokenHead(tt *testing.T) {
	good := emfBlip(emf(nil, false, "label"))
	bad := append([]byte{}, good...)
	bad[8+16+34] = 0xFF // the head of the compressed stream is broken
	cut := append([]byte{}, good...)
	for i := len(cut) - 30; i < len(cut); i++ {
		cut[i] ^= 0x55 // the end of the compressed stream is broken
	}
	for _, c := range []struct {
		name string
		blip []byte
	}{
		{"broken head", bad},
		{"broken end", cut},
	} {
		var stream []byte
		store := emfStore(&stream, c.blip)
		data := rvDeck(pptDeck{slides: []pptSlide{{shapes: [][]byte{slideDrawing(100, 1, nil)}}}}, store, stream)
		for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesNone, gofastcore.ImagesMeta, gofastcore.ImagesData} {
			doc := mustExtract(tt, data, &gofastcore.Options{Images: mode})
			if notes := pictureTexts(doc); len(notes) != 0 {
				tt.Errorf("%s, images %v: notes %q, want none", c.name, mode, notes)
			}
			w, ok := warning(doc.Warnings, gofastcore.WarnInputUnreadContent)
			if !ok {
				tt.Errorf("%s, images %v: warnings %v, want the damaged-drawing one", c.name, mode, doc.Warnings)
				continue
			}
			if w.Message != gofastcore.UnreadContentMessage([]gofastcore.Unread{{N: 1, One: "damaged drawing (WMF or EMF)"}}) {
				tt.Errorf("%s, images %v: message %q", c.name, mode, w.Message)
			}
			if mode == gofastcore.ImagesNone {
				continue
			}
			if imageBlocks(doc) != 1 {
				tt.Errorf("%s, images %v: %d images, want 1", c.name, mode, imageBlocks(doc))
			}
		}
	}
}

// iconExObj lists an embedded object shown as an icon: drawAspect is
// DVASPECT_ICON (4), which the shape names by id, with its storage at persist.
func iconExObj(id, persist uint32) []byte {
	return t.PPTContainer(t.PPTExEmbed, 0, t.PPTAtom(0x0FCD, 0, t.U32(0, 0)...), t.PPTAtom(0x0FC3, 1, t.U32(4, 0, id, 0, persist, 0)...))
}

// TestObjectShownAsIcon: an embedded object that the file declares as shown as
// an icon keeps the text of its picture (the label of the icon) although the
// embedded file is read.
func TestObjectShownAsIcon(tt *testing.T) {
	look := emf(nil, false, "label")
	inner := t.Workbook(styles, t.Sheet{Name: "Inner", Records: [][]byte{t.Label(0, 0, xfGeneral, "label")}})
	compound := cfbtest.Compound(map[string][]byte{"Workbook": inner})
	child := extractChild
	reads := func(name, mime string, r io.ReaderAt, size int64) bool { return true }
	wantNotes := func(icon bool) []string {
		if icon {
			return []string{"label"}
		}
		return nil
	}

	// .ppt: drawAspect DVASPECT_ICON in the object's ExOleObjAtom.
	for _, c := range []struct {
		name string
		doc  []byte // the record of the object in the list of objects
	}{
		{"not an icon", t.PPTExObj(1, 0, 41)},
		{"an icon", iconExObj(1, 41)},
	} {
		deck := drawnDeck(pptDeck{
			doc:     [][]byte{t.PPTContainer(t.PPTExObjList, 0, c.doc)},
			objects: map[uint32][]byte{41: t.PPTStorage(compound, true)},
			slides:  []pptSlide{{shapes: [][]byte{slideDrawing(100, 1, t.PPTExObjRef(1))}}},
		}, look)
		doc := mustExtract(tt, deck, &gofastcore.Options{Child: child, ChildReads: reads})
		if got, want := pictureTexts(doc), wantNotes(c.name == "an icon"); !equalStrings(got, want) {
			tt.Errorf("ppt %s: notes %q, want %q", c.name, got, want)
		}
	}

	// .xls: the pioIcon flag of the Obj record's FtPioGrbit.
	for _, c := range []struct {
		name  string
		flags uint16
	}{
		{"not an icon", 0},
		{"an icon", 0x0008},
	} {
		stream := t.Workbook(append(append([][]byte(nil), styles...), t.Rec(0x00EB, emfStore(nil, emfBlip(look))...)), t.Sheet{Name: "S", Records: [][]byte{
			t.Label(0, 0, xfGeneral, "x"),
			t.MsoDrawing(t.ArtShape(7, 3, 4, showing(1))), controlObj(7, c.flags, 0xABCD, 0),
		}})
		workbook := cfbtest.Compound(map[string][]byte{"Workbook": stream, "MBD0000ABCD/Workbook": inner})
		doc := mustExtract(tt, workbook, &gofastcore.Options{Child: child, ChildReads: reads})
		if got, want := pictureTexts(doc), wantNotes(c.name == "an icon"); !equalStrings(got, want) {
			tt.Errorf("xls %s: notes %q, want %q", c.name, got, want)
		}
	}

	// .doc: the fIcon bit of the object's ObjInfo stream.
	for _, c := range []struct {
		name string
		obj  []byte // the ObjInfo stream, nil for none
	}{
		{"not an icon", nil},
		{"an icon", []byte{0x40, 0x00}},
	} {
		shape := t.ArtContainer(0xF004, t.ArtProps(), emfBlip(look))
		pict := t.Cat(t.U32(uint32(68+len(shape))), t.U16(68), make([]byte, 62), shape)
		code := "\x13 EMBED Excel.Sheet.8 "
		streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{{Text: code + "\x14\x01\x15.", Runs: []t.DocRun{{Len: len(code)},
			{Len: 1, Chpx: t.Cat(t.Sprm(0x6A03, 0xEB, 3, 0, 0), t.Sprm(0x080A, 1))}, {Len: 1, Chpx: wordPictureAt(0)}, {Len: 2}}}}})
		streams["Data"], streams["ObjectPool/_1003/Workbook"] = pict, inner
		if c.obj != nil {
			streams["ObjectPool/_1003/\x03ObjInfo"] = c.obj
		}
		doc := mustExtract(tt, cfbtest.Compound(streams), &gofastcore.Options{Child: child, ChildReads: reads})
		if got, want := pictureTexts(doc), wantNotes(c.name == "an icon"); !equalStrings(got, want) {
			tt.Errorf("doc %s: notes %q, want %q", c.name, got, want)
		}
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestDrawingTextHeld: the text of drawings held until it is known where it
// goes is bounded by Limits.MaxTextBytes. Each slide shows an embedded object
// that is read, whose picture is a drawing of the same text; the last slide,
// when it shows its drawing as a plain picture instead, is the one whose text
// is let go, and that is said.
func TestDrawingTextHeld(tt *testing.T) {
	const n = 30
	inner := t.Workbook(styles, t.Sheet{Name: "Inner", Records: [][]byte{t.Label(0, 0, xfGeneral, "label")}})
	compound := cfbtest.Compound(map[string][]byte{"Workbook": inner})
	child := extractChild
	reads := func(name, mime string, r io.ReaderAt, size int64) bool { return true }
	build := func(plainLast bool) []byte {
		deck := pptDeck{objects: map[uint32][]byte{}}
		var exobs [][]byte
		var files [][]byte
		for i := range n {
			id := uint32(i + 1)
			exobs = append(exobs, t.PPTExObj(id, 0, 100+id))
			deck.objects[100+id] = t.PPTStorage(compound, true)
			files = append(files, emf(nil, false, strings.Repeat("label ", 1000)))
			data := t.PPTExObjRef(id)
			if plainLast && i == n-1 {
				data = nil
			}
			deck.slides = append(deck.slides, pptSlide{shapes: [][]byte{slideDrawing(100, id, data)}})
		}
		deck.doc = [][]byte{t.PPTContainer(t.PPTExObjList, 0, exobs...)}
		return drawnDeck(deck, files...)
	}
	const want = "the limit on text (Limits.MaxTextBytes) was reached; the text of 1 drawing (WMF or EMF) is left out"
	for _, plainLast := range []bool{false, true} {
		var first []byte
		for _, workers := range []int{1, 2, 8, 8} {
			opts := &gofastcore.Options{Images: gofastcore.ImagesNone, Workers: workers, Child: child, ChildReads: reads,
				Limits: gofastcore.Limits{MaxTextBytes: 60 << 10}}
			doc := mustExtract(tt, build(plainLast), opts)
			js, err := json.Marshal(doc.Parts)
			if err != nil {
				tt.Fatal(err)
			}
			if bytes.Contains(js, []byte("label")) {
				tt.Errorf("plainLast %v, %d workers: %q in the document", plainLast, workers, "label")
			}
			if first == nil {
				first = js
			} else if !bytes.Equal(js, first) {
				tt.Errorf("plainLast %v: %d workers give another document", plainLast, workers)
			}
			w, limited := anyWarning(doc, gofastcore.WarnLimitExceeded)
			if limited != plainLast {
				tt.Errorf("plainLast %v, %d workers: limit.exceeded %v, warnings %v", plainLast, workers, limited, doc.Warnings)
			} else if limited && (w.Code != gofastcore.WarnLimitExceeded || w.Message != want) {
				tt.Errorf("plainLast %v, %d workers: code %q message %q, want %q", plainLast, workers, w.Code, w.Message, want)
			}
		}
	}
}
