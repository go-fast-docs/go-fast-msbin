// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"runtime"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	gofastmsbin "github.com/go-fast-docs/go-fast-msbin"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// emf is an EMF file of 100 by 80 pixels that draws lines of text, one
// under the other, or where there are none paints m over all of it. One
// that is cut ends before its records do.
func emf(m image.Image, cut bool, lines ...string) []byte {
	long := func(b []byte, v ...int) []byte {
		for _, v := range v {
			b = binary.LittleEndian.AppendUint32(b, uint32(v))
		}
		return b
	}
	var recs []byte
	n := 2
	rec := func(kind int, fields []int, tail []byte) {
		recs = append(long(long(recs, kind, 8+4*len(fields)+len(tail)), fields...), tail...)
		n++
	}
	for i, s := range lines {
		u := utf16.Encode([]rune(s))
		b := make([]byte, (2*len(u)+3)&^3)
		for k, c := range u {
			binary.LittleEndian.PutUint16(b[2*k:], c)
		}
		one := int(math.Float32bits(1))
		rec(84, []int{0, 0, 100, 80, 1, one, one, 2, 20 * i, len(u), 76, 0, 0, 0, -1, -1, 0}, b) // EMR_EXTTEXTOUTW
	}
	if m != nil {
		w, h := m.Bounds().Dx(), m.Bounds().Dy()
		head := long(binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(long(nil, 40, w, h), 1), 24), 0, 0, 0, 0, 0, 0)
		var pix []byte
		for y := h - 1; y >= 0; y-- {
			row := make([]byte, (3*w+3)&^3)
			for x := range w {
				c := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
				row[3*x], row[3*x+1], row[3*x+2] = c.B, c.G, c.R
			}
			pix = append(pix, row...)
		}
		rec(81, []int{0, 0, 99, 79, 0, 0, 0, 0, w, h, 80, len(head), 80 + len(head), len(pix), 0, 0x00CC0020, 100, 80}, append(head, pix...)) // EMR_STRETCHDIBITS
	}
	if !cut {
		recs = long(recs, 14, 20, 0, 0, 20)
	}
	b := long(nil, 1, 100, 0, 0, 99, 79, 0, 0, 2540, 2032, 0x464D4520, 0x10000, 100+len(recs), n, 16, 0, 0, 0, 1000, 1000, 254, 254, 0, 0, 0)
	return append(b, recs...)
}

// emfIcon is the EMF file of an icon with a label, as OLE makes it.
func emfIcon(label string) []byte {
	b := append(emf(image.NewGray(image.Rect(0, 0, 4, 2)), true), emf(nil, true, label)[100:]...)
	for range 2 {
		b = append(b, 70, 0, 0, 0, 32, 0, 0, 0, 18, 0, 0, 0) // EMR_COMMENT
		for _, c := range "IconOnly\x00\x00" {
			b = append(b, byte(c), 0)
		}
	}
	return append(b, 14, 0, 0, 0, 20, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 20, 0, 0, 0) // EMR_EOF
}

// drawnLines is what the pictures of a document and the text drawn in them
// are.
func drawnLines(doc *gofastcore.Document) string {
	var out []string
	for _, p := range doc.Parts {
		for i := range p.Blocks {
			b := &p.Blocks[i]
			switch {
			case b.Image != nil:
				s := fmt.Sprintf("%d %s %s", p.Number, b.Image.ID, b.Image.MIME)
				if c := b.Attrs[gofastcore.AttrChild]; c != "" {
					s += " child " + c
				}
				out = append(out, s)
			case b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText:
				s := fmt.Sprintf("%d %q of %s", p.Number, b.Text, b.Attrs[gofastcore.AttrPicture])
				if b.Display != 0 {
					s += " " + b.Display.String()
				}
				if i > 0 && p.Blocks[i-1].Image != nil && p.Blocks[i-1].Loc != b.Loc {
					s += " at another place than its picture"
				}
				out = append(out, s)
			}
			if _, left := b.Attrs["\x00object"]; left {
				out = append(out, "the mark of an object is left")
			}
		}
	}
	return strings.Join(out, "\n")
}

// emfBlip is the record that keeps an EMF file among the pictures, compressed
// as Office keeps it.
func emfBlip(file []byte) []byte {
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	w.Write(file)
	w.Close()
	return t.Art(0, 0x3D4, 0xF01A, t.Cat(make([]byte, 16), t.U32(uint32(len(file))), make([]byte, 24), t.U32(uint32(z.Len())), []byte{0, 0xFE}, z.Bytes())...)
}

// emfStore is the drawing group of the pictures of records; where stream is
// not nil they are put there, and the store names their places in it.
func emfStore(stream *[]byte, blips ...[]byte) []byte {
	var entries [][]byte
	for _, b := range blips {
		at := 0
		if stream != nil {
			at = len(*stream)
			*stream = append(*stream, b...)
		}
		entry := t.Cat([]byte{2, 2}, make([]byte, 16), t.U16(0xFF), t.U32(uint32(len(b))), t.U32(1), t.U32(uint32(at)), []byte{0, 0, 0, 0})
		if stream == nil {
			entry = append(entry, b...)
		}
		entries = append(entries, t.Art(2, 2, 0xF007, entry...))
	}
	return t.ArtContainer(0xF000, t.Art(0, 0, 0xF006, make([]byte, 16)...), t.ArtContainer(0xF001, entries...))
}

// drawnDeck is a presentation that shows the drawings of files.
func drawnDeck(deck pptDeck, files ...[]byte) []byte {
	var blips [][]byte
	for _, f := range files {
		blips = append(blips, emfBlip(f))
	}
	var stream []byte
	deck.doc = append(deck.doc, t.PPTContainer(t.PPTDrawingGroup, 0, emfStore(&stream, blips...)))
	streams := deck.file().Streams()
	streams["Pictures"] = stream
	return cfbtest.Compound(streams)
}

func showing(n uint32) t.ArtProp { return t.ArtProp{ID: 0x0104, Value: n} }

// slideDrawing is a shape of a slide that shows a picture.
func slideDrawing(left int16, n uint32, data []byte, props ...t.ArtProp) []byte {
	return t.PPTShape{Top: 100, Left: left, Right: left + 200, Bottom: 300, Props: append(props, showing(n)), Data: data}.Bytes()
}

// inParts reads a document a part at a time, and returns its warnings too.
func inParts(tt *testing.T, data []byte, opts gofastcore.Options) *gofastcore.Document {
	tt.Helper()
	f, err := gofastmsbin.OpenBytes(data, &opts)
	if err != nil {
		tt.Fatal(err)
	}
	defer f.Close()
	var doc gofastcore.Document
	for part, err := range f.Parts(context.Background()) {
		if err != nil {
			tt.Fatal(err)
		}
		doc.Parts = append(doc.Parts, part)
	}
	doc.Warnings = f.Warnings()
	return &doc
}

// TestDrawings: the text that a drawing of Windows (EMF) draws follows it,
// whatever Options.Images is, at the first of the places that show it. One
// that is one bitmap and no more is given as that.
func TestDrawings(tt *testing.T) {
	photo, err := png.Decode(bytes.NewReader(storedGrid.png(tt)))
	if err != nil {
		tt.Fatal(err)
	}
	files := [][]byte{emf(nil, false, "Größe", "1 000 €"), emf(photo, false)}
	blips := [][]byte{emfBlip(files[0]), emfBlip(files[1])}
	turned := turnedBy(90)
	deck := drawnDeck(pptDeck{slides: []pptSlide{{shapes: [][]byte{slideDrawing(100, 1, nil)}}, {shapes: [][]byte{slideDrawing(100, 2, nil, turned), slideDrawing(400, 1, nil)}}}}, files...)

	sheet := [][]byte{t.Label(0, 0, xfGeneral, "x")}
	for i, n := range []uint32{1, 2, 1} {
		props := []t.ArtProp{showing(n)}
		if n == 2 {
			props = append(cutOff(gofastcore.ImageCrop{Left: 0.34}), props...)
		}
		sheet = append(sheet, t.MsoDrawing(t.ArtShape(uint32(i+1), 2, uint16(2+i), props...)), t.Obj(8, uint16(i+1)))
	}
	workbook := book([][]byte{t.Rec(0x00EB, emfStore(nil, blips...)...)}, t.Sheet{Name: "S", Records: sheet})

	shape := func(id, n uint32, props ...t.ArtProp) []byte {
		return t.ArtContainer(0xF004, t.Art(2, 1, 0xF00A, t.U32(id, 0x0A00)...), t.ArtProps(append(props, showing(n))...))
	}
	word := wordFileOf(t.DocFile{
		Main:    []t.DocPara{{Text: "\x08\x08\x08.", Runs: []t.DocRun{{Len: 3, Chpx: t.Sprm(0x0855, 1)}, {Len: 1}}}},
		Drawing: t.Cat(emfStore(nil, blips...), []byte{0}, t.ArtContainer(0xF002, t.ArtContainer(0xF003, wordShape(1, true), shape(10, 1), shape(11, 2, turned), shape(12, 1)))),
		Anchors: []t.DocAnchor{{CP: 0, Shape: 10}, {CP: 1, Shape: 11}, {CP: 2, Shape: 12}},
	})
	const note = `1 "Größe\n1 000 €" of image1.emf`
	for _, c := range []struct {
		name string
		data []byte
		want string
		grid string
	}{
		{"ppt", deck, "1 image1.emf image/emf\n" + note + "\n2 image2.emf-bitmap-r90 image/png\n2 image1.emf image/emf", storedGrid.shown(false, false, 1)},
		{"xls", workbook, "1 image1.emf image/emf\n" + note + "\n1 image2.emf-bitmap image/png\n1 image1.emf image/emf", strings.Join(storedGrid, "/")},
		{"doc", word, "1 image1.emf image/emf\n" + note + "\n1 image2.emf-bitmap-r90 image/png\n1 image1.emf image/emf", storedGrid.shown(false, false, 1)},
	} {
		for mode, want := range map[gofastcore.ImageMode]string{gofastcore.ImagesMeta: c.want, gofastcore.ImagesData: c.want, gofastcore.ImagesNone: note} {
			doc := mustExtract(tt, c.data, &gofastcore.Options{Images: mode})
			if got := drawnLines(doc); got != want {
				tt.Errorf("%s, images %v:\n%s\nwant:\n%s", c.name, mode, got, want)
			}
			if len(doc.Warnings) != 0 {
				tt.Errorf("%s: %v", c.name, doc.Warnings)
			}
			if mode != gofastcore.ImagesData {
				continue
			}
			for _, img := range images(doc) {
				if img.MIME == "image/png" && readGrid(tt, img.Data) != c.grid {
					tt.Errorf("%s: the bitmap is %s, want %s", c.name, readGrid(tt, img.Data), c.grid)
				}
			}
		}
	}
}

// TestDrawingNotRead: a drawing that ends before its records do is said,
// once however many slides show it, and the text up to there is given. A
// slide of drawings alone holds no text but pictures. Where the first slide
// that shows a drawing is hidden, the first that is not has its text too.
func TestDrawingNotRead(tt *testing.T) {
	slide := pptSlide{shapes: [][]byte{slideDrawing(100, 1, nil)}}
	hidden := slide
	hidden.records = [][]byte{t.PPTHidden()}
	data := drawnDeck(pptDeck{slides: []pptSlide{hidden, slide, slide}}, emf(nil, true, "before"))
	const want = `1 "before" of image1.emf hidden
2 "before" of image1.emf`
	for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesNone} {
		opts := gofastcore.Options{Images: mode}
		for how, doc := range map[string]*gofastcore.Document{"whole": mustExtract(tt, data, &opts), "in parts": inParts(tt, data, opts)} {
			if len(doc.Warnings) != 1 || doc.Warnings[0].Code != gofastcore.WarnInputUnreadContent || doc.Warnings[0].Message != gofastcore.UnreadContentMessage([]gofastcore.Unread{{N: 1, One: "damaged drawing (WMF or EMF)"}}) {
				tt.Errorf("images %v, %s: %v", mode, how, doc.Warnings)
			}
			got := drawnLines(doc)
			if mode == gofastcore.ImagesMeta {
				got = strings.ReplaceAll(strings.ReplaceAll(got, "1 image1.emf image/emf\n", ""), "2 image1.emf image/emf\n", "")
				got = strings.TrimSuffix(got, "\n3 image1.emf image/emf")
			}
			if got != want {
				tt.Errorf("images %v, %s:\n%s\nwant:\n%s", mode, how, got, want)
			}
			for _, p := range doc.Parts {
				if !p.Has(gofastcore.WarnPartImageOnly) {
					tt.Errorf("images %v, slide %d: %v", mode, p.Number, p.Warnings)
				}
			}
		}
	}
}

// TestObjectPictures: the picture of an embedded file names it, and the
// text drawn in it is given only where the file is not read.
// The label of an icon is given always.
func TestObjectPictures(tt *testing.T) {
	inner := t.Workbook(styles, t.Sheet{Name: "Inner", Records: [][]byte{t.Label(0, 0, xfGeneral, "label")}})
	compound := cfbtest.Compound(map[string][]byte{"Workbook": inner})
	other := cfbtest.Compound(map[string][]byte{"Other": []byte("data")})
	equation := cfbtest.Compound(map[string][]byte{"Equation Native": t.EquationNative(t.MTEF3(t.EqLine(t.EqString(t.EqVariable, "x"))))})
	for _, look := range [][]byte{emf(nil, false, "label"), emfIcon("label")} {
		icon := len(look) != len(emf(nil, false, "label"))

		// The equation is read on its slide, and is no file: it has no number.
		// Nor has the chart, which cannot be read: what its picture says is
		// nowhere else.
		deck := drawnDeck(pptDeck{
			doc:     [][]byte{t.PPTContainer(t.PPTExObjList, 0, t.PPTExObj(1, 0, 41), t.PPTExObj(2, 6, 40), t.PPTExObj(3, 0, 42), t.PPTExObj(4, 0, 43), t.PPTExObj(5, 4, 44))},
			objects: map[uint32][]byte{40: t.PPTStorage(equation, true), 41: t.PPTStorage(compound, true), 42: t.PPTStorage(compound, false), 43: t.PPTStorage(other, true), 44: t.PPTStorage(compound, true)},
			slides: []pptSlide{
				{shapes: [][]byte{slideDrawing(100, 1, t.PPTExObjRef(1)), slideDrawing(400, 1, t.PPTExObjRef(2))}},
				{shapes: [][]byte{slideDrawing(100, 1, t.PPTExObjRef(3)), slideDrawing(400, 1, t.PPTExObjRef(1)), slideDrawing(700, 1, t.PPTExObjRef(4))}},
				{shapes: [][]byte{slideDrawing(100, 2, t.PPTExObjRef(5))}},
			},
		}, look, emf(nil, false, "axis"))
		const slides = `1 image1.emf image/emf child 1
%s2 image1.emf image/emf child 2
2 image1.emf image/emf child 1
2 image1.emf image/emf child 3%s
3 image2.emf image/emf
3 "axis" of image2.emf`

		embedded := func(storage uint32) []byte {
			fmla := make([]byte, 5)
			return t.Rec(0x005D, t.Cat(t.U16(0x0015, 0x0012, 8, 7, 0x6011), make([]byte, 12), t.U16(0x0009, uint16(2+len(fmla)+4), uint16(len(fmla))), fmla, t.U32(storage), t.U16(0, 0))...)
		}
		stream := t.Workbook(append(append([][]byte(nil), styles...), t.Rec(0x00EB, emfStore(nil, emfBlip(look))...)), t.Sheet{Name: "S", Records: [][]byte{t.Label(0, 0, xfGeneral, "x"),
			t.MsoDrawing(t.ArtShape(7, 3, 4, showing(1))), embedded(0xABCD), t.MsoDrawing(t.ArtShape(8, 3, 9, showing(1))), embedded(0x1234)}})
		workbook := cfbtest.Compound(map[string][]byte{"Workbook": stream, "MBD0000ABCD/Workbook": inner, "MBD00001234/Workbook": inner})

		shape := t.ArtContainer(0xF004, t.ArtProps(), emfBlip(look))
		pict := t.Cat(t.U32(uint32(68+len(shape))), t.U16(68), make([]byte, 62), shape)
		code := "\x13 EMBED Excel.Sheet.8 "
		streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{{Text: code + "\x14\x01\x15.", Runs: []t.DocRun{{Len: len(code)},
			{Len: 1, Chpx: t.Cat(t.Sprm(0x6A03, 0xEB, 3, 0, 0), t.Sprm(0x080A, 1))}, {Len: 1, Chpx: wordPictureAt(0)}, {Len: 2}}}}})
		streams["Data"], streams["ObjectPool/_1003/Workbook"] = pict, inner

		child := extractChild
		reads := func(name, mime string, r io.ReaderAt, size int64) bool { return strings.HasSuffix(name, ".xls") }
		for _, c := range []struct {
			name        string
			data        []byte
			read, given string // with ChildReads, and without
		}{
			{"ppt", deck, fmt.Sprintf(slides, "", "\n2 \"label\" of image1.emf"), fmt.Sprintf(slides, "1 \"label\" of image1.emf\n", "")},
			{"xls", workbook, "1 image1.emf image/emf child 2\n1 image1.emf image/emf child 1", "1 image1.emf image/emf child 2\n1 \"label\" of image1.emf\n1 image1.emf image/emf child 1"},
			{"doc", cfbtest.Compound(streams), "1 image-d0.emf image/emf child 1", "1 image-d0.emf image/emf child 1\n1 \"label\" of image-d0.emf"},
		} {
			if icon {
				c.read = c.given
			}
			for _, o := range []struct {
				opts gofastcore.Options
				want string
			}{
				{gofastcore.Options{Child: child, ChildReads: reads}, c.read},
				{gofastcore.Options{Child: child}, c.given},
				{gofastcore.Options{ChildReads: reads}, c.given},
			} {
				doc := mustExtract(tt, c.data, &o.opts)
				if got := drawnLines(doc); got != o.want {
					tt.Errorf("%s:\n%s\nwant:\n%s", c.name, got, o.want)
				}
				if got := drawnLines(inParts(tt, c.data, o.opts)); got != o.want {
					tt.Errorf("%s, in parts:\n%s\nwant:\n%s", c.name, got, o.want)
				}
				for _, p := range doc.Parts {
					for _, b := range p.Blocks {
						var n int
						if fmt.Sscan(b.Attrs[gofastcore.AttrChild], &n); n == 0 {
							continue
						}
						if n > len(doc.Children) || doc.Children[n-1].Source.Origin == nil {
							tt.Errorf("%s: no child %d", c.name, n)
							continue
						}
						if at := doc.Children[n-1].Source.Origin; c.name == "xls" && at.Loc.Range != b.Loc.Range {
							tt.Errorf("%s: child %d is at %s, its picture at %s", c.name, n, at.Loc.Range, b.Loc.Range)
						}
					}
				}
			}
		}
	}
}

// TestDrawingLimits: the text drawn in pictures is taken from the text the
// document may hold, and what they expand to from what it may decode. Both
// end at the same place, and the document is the same, with any number of
// workers, whole and in parts.
func TestDrawingLimits(tt *testing.T) {
	deck := pptDeck{}
	var files [][]byte
	for i := range 40 {
		files = append(files, emf(nil, false, fmt.Sprintf("drawing %d %s", i, strings.Repeat("label ", 100))))
		deck.slides = append(deck.slides, pptSlide{shapes: [][]byte{slideDrawing(100, uint32(i+1), nil),
			t.PPTShape{Top: 800, Left: 100, Right: 4000, Bottom: 1200, Text: t.PPTText(4, strings.Repeat("slide ", 20))}.Bytes()}})
	}
	data := drawnDeck(deck, files...)
	for _, c := range []struct {
		limits  gofastcore.Limits
		message string
	}{
		{gofastcore.Limits{MaxTextBytes: 12 << 10}, "the text of 1 drawing (WMF or EMF) is left out"},
		{gofastcore.Limits{MaxDecodedBytes: int64(12 * len(files[0]))}, "pictures from there on are named and not read"},
	} {
		var first []byte
		for round := range 10 {
			for _, workers := range []int{1, 2, 8} {
				opts := gofastcore.Options{Images: gofastcore.ImagesNone, Workers: workers, Limits: c.limits}
				doc := mustExtract(tt, data, &opts)
				js, err := json.Marshal(doc.Parts)
				if err != nil {
					tt.Fatal(err)
				}
				if first == nil {
					first = js
					if n := strings.Count(drawnLines(doc), "drawing"); n < 5 || n > 20 || !strings.Contains(string(js), c.message) {
						tt.Fatalf("%+v: the text of %d drawings is given: %.3000s", c.limits, n, js)
					}
				}
				if !bytes.Equal(js, first) {
					tt.Fatalf("%+v, round %d: %d workers give another document", c.limits, round, workers)
				}
				if js, err = json.Marshal(inParts(tt, data, opts).Parts); err != nil || !bytes.Equal(js, first) {
					tt.Fatalf("%+v, round %d: in parts, %d workers give another document, %v", c.limits, round, workers, err)
				}
			}
		}
	}
}

// TestObjectPictureLimits: whether the file that a picture stands for is read
// is told from what the document holds and not from how much the other workers
// have left of the limit: the document is the same with any number of them,
// wherever the limit ends.
func TestObjectPictureLimits(tt *testing.T) {
	const n = 16
	deck := pptDeck{objects: map[uint32][]byte{}}
	var files, ids [][]byte
	streams, sheets := map[string][]byte{}, []t.Sheet{}
	store := append([][]byte(nil), styles...)
	var blips [][]byte
	for i := range n {
		// One of them expands to far more than is read of it to tell, and the
		// slides before it take longer to read than it does.
		pad, lines := 1000*(1+i%5), 50+20*(i%7)
		if i < 4 {
			lines = 3000
		}
		if i == 4 {
			pad = 150_000
		}
		inner := cfbtest.Compound(map[string][]byte{"Workbook": t.Workbook(styles, t.Sheet{Name: "Inner", Records: [][]byte{t.Label(0, 0, xfGeneral, "label")}}),
			"Other": bytes.Repeat([]byte("pad "), pad)})
		look := emf(nil, false, fmt.Sprintf("drawing %d %s", i, strings.Repeat("label ", lines)))
		files, blips = append(files, look), append(blips, emfBlip(look))
		id := uint32(i + 1)
		ids = append(ids, t.PPTExObj(id, 0, 40+id))
		deck.objects[40+id] = t.PPTStorage(inner, true)
		deck.slides = append(deck.slides, pptSlide{shapes: [][]byte{slideDrawing(100, id, t.PPTExObjRef(id))}})

		fmla := make([]byte, 5)
		streams[fmt.Sprintf("MBD%08X/Workbook", id)] = bytes.Repeat([]byte("book"), 1000*(1+i%5))
		sheets = append(sheets, t.Sheet{Name: fmt.Sprint("S", i), Records: [][]byte{t.Label(0, 0, xfGeneral, "x"), t.MsoDrawing(t.ArtShape(7, 3, 4, showing(id))),
			t.Rec(0x005D, t.Cat(t.U16(0x0015, 0x0012, 8, 7, 0x6011), make([]byte, 12), t.U16(0x0009, uint16(2+len(fmla)+4), uint16(len(fmla))), fmla, t.U32(id), t.U16(0, 0))...)}})
	}
	deck.doc = [][]byte{t.PPTContainer(t.PPTExObjList, 0, ids...)}
	streams["Workbook"] = t.Workbook(append(store, t.Rec(0x00EB, emfStore(nil, blips...)...)), sheets...)

	reads := func(name, mime string, r io.ReaderAt, size int64) bool {
		var b [16]byte
		_, err := r.ReadAt(b[:], min(size, 8<<10)-int64(len(b)))
		return err == nil
	}
	for name, data := range map[string][]byte{"ppt": drawnDeck(deck, files...), "xls": cfbtest.Compound(streams)} {
		given, left := 0, 0
		for limit := 8 << 10; limit <= 2<<20; limit += limit / 8 {
			var first []byte
			for _, workers := range []int{1, 2, 4, 8, 8, 8} {
				opts := gofastcore.Options{Images: gofastcore.ImagesNone, Workers: workers, Child: extractChild, ChildReads: reads, Limits: gofastcore.Limits{MaxDecodedBytes: int64(limit)}}
				doc := mustExtract(tt, data, &opts)
				js, err := json.Marshal(doc.Parts)
				if err != nil {
					tt.Fatal(err)
				}
				if first == nil {
					first = js
					if bytes.Contains(js, []byte("drawing 1")) {
						given++
					} else {
						left++
					}
				}
				if !bytes.Equal(js, first) {
					tt.Errorf("%s, a limit of %d bytes: %d workers give another document", name, limit, workers)
				}
			}
		}
		if given == 0 || left == 0 {
			tt.Errorf("%s: the text is given under %d limits and left out under %d", name, given, left)
		}
	}
}

// TestObjectNumbersLimit: an equation that does not fit under the limit leaves
// the numbers of the embedded files unknown after it. A slide that asked for
// one before it says that the limit was reached too, and gives the text drawn
// in the picture, with any number of workers.
func TestObjectNumbersLimit(tt *testing.T) {
	equation := cfbtest.Compound(map[string][]byte{"Equation Native": t.EquationNative(t.MTEF3(t.EqLine(t.EqString(t.EqVariable, "x")))), "Other": bytes.Repeat([]byte("pad "), 10_000)})
	book := cfbtest.Compound(map[string][]byte{"Workbook": t.Workbook(styles, t.Sheet{Name: "Inner", Records: [][]byte{t.Label(0, 0, xfGeneral, "label")}})})
	object, shown := slideDrawing(100, 1, t.PPTExObjRef(1)), slideDrawing(400, 2, t.PPTExObjRef(2))
	for name, slides := range map[string][]pptSlide{
		"one slide":  {{shapes: [][]byte{object, shown}}},
		"two slides": {{shapes: [][]byte{object}}, {shapes: [][]byte{shown}}},
	} {
		data := drawnDeck(pptDeck{
			doc:     [][]byte{t.PPTContainer(t.PPTExObjList, 0, t.PPTExObj(1, 0, 40), t.PPTExObj(2, 6, 41))},
			objects: map[uint32][]byte{40: t.PPTStorage(book, false), 41: t.PPTStorage(equation, true)},
			slides:  slides,
		}, emf(nil, false, "label"), emf(nil, false, "x"))
		for _, limit := range []int64{20_000, 0} {
			for _, workers := range []int{1, 2, 4} {
				opts := gofastcore.Options{Images: gofastcore.ImagesNone, Workers: workers, Child: extractChild, Limits: gofastcore.Limits{MaxDecodedBytes: limit},
					ChildReads: func(name, mime string, r io.ReaderAt, size int64) bool { return true }}
				doc := mustExtract(tt, data, &opts)
				_, limited := warning(doc.Parts[0].Warnings, gofastcore.WarnLimitExceeded)
				if given := strings.Contains(drawnLines(doc), `"label"`); limited != (limit > 0) || given != (limit > 0) {
					tt.Errorf("%s, a limit of %d, %d workers: the text is given %v, the limit reached %v", name, limit, workers, given, limited)
				}
			}
		}
	}
}

// TestHeaderBoxLimit: a limit that is reached in a text box that is only
// counted, as no header holds it, is said of the document.
func TestHeaderBoxLimit(tt *testing.T) {
	shape := t.ArtContainer(0xF004, t.ArtProps(), emfBlip(emf(nil, false, strings.Repeat("label ", 1000))))
	streams := t.WordStreams(t.DocFile{Styles: docStyles, Main: []t.DocPara{{Text: "Body"}}, Headers: [][]t.DocPara{nil, nil, nil, nil, nil, nil, nil, {{Text: "Header"}}},
		HdrTextBoxes: [][]t.DocPara{{{Text: "\x01", Runs: []t.DocRun{{Len: 1, Chpx: wordPictureAt(0)}}}}, {{Text: ""}}}})
	streams["Data"] = t.Cat(t.U32(uint32(68+len(shape))), t.U16(68), make([]byte, 62), shape)
	for _, limit := range []int64{5_000, 0} {
		doc := mustExtract(tt, cfbtest.Compound(streams), &gofastcore.Options{Images: gofastcore.ImagesNone, Limits: gofastcore.Limits{MaxDecodedBytes: limit}})
		if _, limited := warning(doc.Parts[0].Warnings, gofastcore.WarnLimitExceeded); limited != (limit > 0) {
			tt.Errorf("a limit of %d: %v", limit, doc.Parts[0].Warnings)
		}
	}
}

// TestDrawingsOverOneAnother: where the file says that its drawings lie over
// one another, what is held of them does not grow with how many there are.
func TestDrawingsOverOneAnother(tt *testing.T) {
	const n, size = 400, 256 << 10
	pictures := make([]byte, size)
	entries := make([][]byte, 0, n)
	for i := range n {
		// The head of an EMF that says it goes on to the end of the stream.
		copy(pictures[16*i:], t.Cat(t.U16(0x3D4<<4, 0xF01A), t.U32(0x7FFFFFFF)))
		entries = append(entries, t.Art(2, 2, 0xF007, t.Cat([]byte{2, 2}, make([]byte, 16), t.U16(0xFF), t.U32(100), t.U32(1), t.U32(uint32(16*i)), make([]byte, 4))...))
	}
	store := t.ArtContainer(0xF000, t.Art(0, 0, 0xF006, make([]byte, 16)...), t.ArtContainer(0xF001, entries...))
	streams := pptDeck{doc: [][]byte{t.PPTContainer(t.PPTDrawingGroup, 0, store)}, slides: []pptSlide{{shapes: [][]byte{slideDrawing(100, 1, nil)}}}}.file().Streams()
	streams["Pictures"] = pictures
	data := cfbtest.Compound(streams)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesNone})
	runtime.ReadMemStats(&after)
	if took := after.TotalAlloc - before.TotalAlloc; took > 16*size {
		tt.Errorf("%d drawings over one another in %d KiB: %d KiB allocated", n, size>>10, took>>10)
	}
}

// TestAutoTextPicture: a picture of a template's AutoText, which has a store
// of its own, has an ID of its own, and is turned as a picture of the
// document is.
func TestAutoTextPicture(tt *testing.T) {
	stored := storedGrid.png(tt)
	blip := t.Art(0, 0x6E0, 0xF01E, t.Cat(make([]byte, 16), []byte{0xFF}, stored)...)
	shape := func(id, n uint32, props ...t.ArtProp) []byte {
		return t.ArtContainer(0xF004, t.Art(2, 1, 0xF00A, t.U32(id, 0x0A00)...), t.ArtProps(append(props, showing(n))...))
	}
	data := cfbtest.Compound(t.Template(t.WordStreams(t.DocFile{
		Main:          []t.DocPara{{Text: "\x08\x08Stamp", Runs: []t.DocRun{{Len: 2, Chpx: t.Sprm(0x0855, 1)}, {Len: 5}}}},
		GlossaryNames: []string{"Stamp"},
		GlossaryKinds: []byte{0},
		GlossaryCPs:   []int{0, 8, 9},
		Drawing:       t.Cat(emfStore(nil, blip, emfBlip(emf(nil, false, "label"))), []byte{0}, t.ArtContainer(0xF002, t.ArtContainer(0xF003, wordShape(1, true), shape(10, 1, turnedBy(90)), shape(11, 2)))),
		Anchors:       []t.DocAnchor{{CP: 0, Shape: 10}, {CP: 1, Shape: 11}},
	})))
	doc := mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesData})
	const want = "2 image-a1.png-r90 image/png\n2 image-a2.emf image/emf\n2 \"label\" of image-a2.emf"
	if got := drawnLines(doc); got != want {
		tt.Fatalf("%s\nwant:\n%s", got, want)
	}
	if got, want := readGrid(tt, images(doc)[0].Data), storedGrid.shown(false, false, 1); got != want {
		tt.Errorf("the picture is %s, want %s", got, want)
	}
	for _, b := range doc.Parts[1].Blocks {
		if b.Attrs[gofastcore.AttrStored] != gofastcore.StoredBuildingBlock || b.Attrs[gofastcore.AttrName] != "Stamp" {
			tt.Errorf("%s %q has %v", b.Kind, b.Text, b.Attrs)
		}
	}
}
