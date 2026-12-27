// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	gofastmsbin "github.com/go-fast-docs/go-fast-msbin"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// grid is a picture as the letters of its pixels, a string a row.
type grid []string

// storedGrid is the picture the tests place: no two of its eight
// positions are alike.
var storedGrid = grid{"abc", "def"}

// png writes the grid as a PNG: a letter is a shade.
func (g grid) png(tt testing.TB) []byte {
	tt.Helper()
	img := image.NewGray(image.Rect(0, 0, len(g[0]), len(g)))
	for y, row := range g {
		for x := range row {
			img.SetGray(x, y, color.Gray{row[x]})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		tt.Fatal(err)
	}
	return b.Bytes()
}

// readGrid reads a grid back from the data of a picture.
func readGrid(tt testing.TB, data []byte) string {
	tt.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		tt.Fatal(err)
	}
	var rows grid
	for y := range img.Bounds().Dy() {
		row := ""
		for x := range img.Bounds().Dx() {
			row += string(rune(color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y))
		}
		rows = append(rows, row)
	}
	return strings.Join(rows, "/")
}

// shown returns the grid as Office shows it: mirrored first, then turned
// clockwise by quarters.
func (g grid) shown(flipH, flipV bool, quarters int) string {
	rows := make([][]byte, len(g))
	for i, r := range g {
		rows[i] = []byte(r)
		if flipH {
			slices.Reverse(rows[i])
		}
	}
	if flipV {
		slices.Reverse(rows)
	}
	for range quarters {
		turned := make([][]byte, len(rows[0]))
		for x := range turned {
			for _, row := range slices.Backward(rows) {
				turned[x] = append(turned[x], row[x])
			}
		}
		rows = turned
	}
	return string(bytes.Join(rows, []byte("/")))
}

// The flags of a shape that say it is mirrored left to right and top to
// bottom.
const (
	shapeFlipH = 0x40
	shapeFlipV = 0x80
)

// placements are the ways a file can say a position, and what the ID
// then has after it.
var placements = []struct {
	flags    uint32
	rot      int32 // degrees clockwise
	quarters int   // the nearest
	suffix   string
}{
	{0, 0, 0, ""}, {0, 90, 1, "-r90"}, {0, 180, 2, "-r180"}, {0, 270, 3, "-r270"}, {0, -90, 3, "-r270"},
	{shapeFlipH, 0, 0, "-m"}, {shapeFlipH, 90, 1, "-m90"}, {shapeFlipH, 180, 2, "-m180"}, {shapeFlipH, 270, 3, "-m270"},
	{shapeFlipV, 0, 0, "-m180"}, {shapeFlipV, 90, 1, "-m270"}, {shapeFlipH | shapeFlipV, 0, 0, "-r180"},
	{0, 12, 0, ""}, {0, -80, 3, "-r270"},
}

// turnedBy is the rotation of a shape.
func turnedBy(degrees int32) t.ArtProp { return t.ArtProp{ID: 0x0004, Value: uint32(degrees * 65536)} }

// mirrors are the booleans of a shape that say its flags mirror its
// picture (fFlipHOverride, fFlipVOverride).
func mirrors(flags uint32) t.ArtProp {
	v := uint32(0)
	if flags&shapeFlipH != 0 {
		v |= 0x00800080
	}
	if flags&shapeFlipV != 0 {
		v |= 0x00400040
	}
	return t.ArtProp{ID: 0x033F, Value: v}
}

var showsFirst = t.ArtProp{ID: 0x0104, Value: 1}

// images returns the images of a document.
func images(doc *gofastcore.Document) (out []*gofastcore.Image) {
	for i := range doc.Parts {
		for j := range doc.Parts[i].Blocks {
			if img := doc.Parts[i].Blocks[j].Image; img != nil {
				out = append(out, img)
			}
		}
	}
	return out
}

// turnedDeck is a presentation with the shapes given on its slides and on
// the master they follow, which show the pictures given.
func turnedDeck(master [][]byte, slides [][][]byte, pictures ...[]byte) []byte {
	group, stream := t.PPTPictures(pictures...)
	deck := pptDeck{doc: [][]byte{group}}
	if master != nil {
		deck.master = [][]byte{t.PPTShapes(master...)}
	}
	for _, s := range slides {
		deck.slides = append(deck.slides, pptSlide{shapes: s})
	}
	streams := deck.file().Streams()
	streams["Pictures"] = stream
	return cfbtest.Compound(streams)
}

// TestPictureAsShown: the data of a picture that a document or a slide
// turns or mirrors is the picture as it is shown there, each position is
// an image with an ID of its own that has its data once, and the ID and
// the size are the same without the data.
func TestPictureAsShown(tt *testing.T) {
	data := storedGrid.png(tt)
	var onSlide, inText [][]byte
	var anchors []t.DocAnchor
	for i, p := range placements {
		onSlide = append(onSlide, t.PPTShape{Top: 100, Left: int16(100 + 300*i), Right: int16(300 + 300*i), Bottom: 300, Flags: p.flags, Props: []t.ArtProp{turnedBy(p.rot), showsFirst, mirrors(p.flags)}}.Bytes())
		inText = append(inText, t.ArtContainer(0xF004, t.Art(2, 1, 0xF00A, t.U32(uint32(10+i), 0x0A00|p.flags)...), t.ArtProps(turnedBy(p.rot), showsFirst, mirrors(p.flags))))
		anchors = append(anchors, t.DocAnchor{CP: i, Shape: uint32(10 + i)})
	}
	blip := t.Art(0, 0x6E0, 0xF01E, t.Cat(make([]byte, 16), []byte{0xFF}, data)...)
	entry := t.Art(2, 6, 0xF007, t.Cat([]byte{6, 6}, make([]byte, 16), t.U16(0xFF), t.U32(uint32(len(blip))), t.U32(1), t.U32(0), []byte{0, 0, 0, 0}, blip)...)
	store := t.ArtContainer(0xF000, t.Art(0, 0, 0xF006, make([]byte, 16)...), t.ArtContainer(0xF001, entry))
	word := wordFileOf(t.DocFile{
		Main:    []t.DocPara{{Text: strings.Repeat("\x08", len(placements)) + ".", Runs: []t.DocRun{{Len: len(placements), Chpx: t.Sprm(0x0855, 1)}, {Len: 1}}}},
		Drawing: t.Cat(store, []byte{0}, t.ArtContainer(0xF002, t.ArtContainer(0xF003, append([][]byte{wordShape(1, true)}, inText...)...))),
		Anchors: anchors,
	})
	for name, file := range map[string][]byte{"ppt": turnedDeck(nil, [][][]byte{onSlide}, data), "doc": word} {
		with := images(mustExtract(tt, file, &gofastcore.Options{Images: gofastcore.ImagesData}))
		without := images(mustExtract(tt, file, nil))
		if len(with) != len(placements) || len(without) != len(placements) {
			tt.Fatalf("%s: %d and %d images, want %d", name, len(with), len(without), len(placements))
		}
		given := map[string]bool{}
		for i, p := range placements {
			img, want := with[i], storedGrid.shown(p.flags&shapeFlipH != 0, p.flags&shapeFlipV != 0, p.quarters)
			id := "image1.png" + p.suffix
			if img.ID != id || img.Width != strings.Index(want, "/") || img.Height != strings.Count(want, "/")+1 || img.MIME != "image/png" {
				tt.Errorf("%s %+v: %s %s %dx%d, want %s as %s", name, p, img.ID, img.MIME, img.Width, img.Height, id, want)
			}
			if m := without[i]; m.ID != img.ID || m.Width != img.Width || m.Height != img.Height || m.Data != nil {
				tt.Errorf("%s %+v: without data %+v", name, p, m)
			}
			if given[id] {
				if img.Data != nil {
					tt.Errorf("%s %+v: the data is given twice", name, p)
				}
				continue
			}
			given[id] = true
			if img.Data == nil {
				tt.Errorf("%s %+v: no data", name, p)
			} else if got := readGrid(tt, img.Data); got != want {
				tt.Errorf("%s %+v: %s, want %s", name, p, got, want)
			}
			if p.suffix == "" && !bytes.Equal(img.Data, data) {
				tt.Errorf("%s %+v: a picture shown as it is stored has other bytes", name, p)
			}
		}
	}
}

// TestPictureFlagsAlone: the flags of a shape that say it is mirrored do
// not mirror its picture without the property that says they do, or with
// that of the other direction, or where that is not set: PowerPoint 2000
// shows such a picture as it is stored.
func TestPictureFlagsAlone(tt *testing.T) {
	shape := func(left int16, flags uint32, props ...t.ArtProp) []byte {
		return t.PPTShape{Top: 100, Left: left, Right: left + 200, Bottom: 300, Flags: flags, Props: append(props, showsFirst)}.Bytes()
	}
	bools := func(v uint32) t.ArtProp { return t.ArtProp{ID: 0x033F, Value: v} }
	file := turnedDeck(nil, [][][]byte{{
		shape(100, shapeFlipH), shape(400, shapeFlipV), shape(700, shapeFlipV, mirrors(shapeFlipH)), shape(1000, shapeFlipH, bools(0x00000080)),
		shape(1300, shapeFlipH, bools(0x00800000)), shape(1600, 0, mirrors(shapeFlipH|shapeFlipV)), shape(1900, shapeFlipV, turnedBy(90)),
	}}, storedGrid.png(tt))
	for i, img := range images(mustExtract(tt, file, nil)) {
		want := "image1.png"
		if i == 6 {
			want += "-r90"
		}
		if img.ID != want {
			tt.Errorf("shape %d: %s, want %s", i, img.ID, want)
		}
	}
}

// TestPictureAsShownInGroups: the groups on a slide that are turned turn
// the pictures in them.
func TestPictureAsShownInGroups(tt *testing.T) {
	space := &[4]int32{0, 0, 1000, 1000}
	group := func(rot int32, shape []byte) []byte {
		return t.ArtContainer(0xF003, t.PPTShape{Top: 100, Left: 100, Right: 1100, Bottom: 1100, Group: space, Flags: 1, Props: []t.ArtProp{turnedBy(rot)}}.Bytes(), shape)
	}
	inner := func(rot int32, shape []byte) []byte {
		return t.ArtContainer(0xF003, t.PPTShape{Child: space, Group: space, Flags: 3, Props: []t.ArtProp{turnedBy(rot)}}.Bytes(), shape)
	}
	pic := func(flags uint32, rot int32) []byte {
		return t.PPTShape{Child: &[4]int32{100, 100, 500, 400}, Flags: 2 | flags, Props: []t.ArtProp{turnedBy(rot), showsFirst, mirrors(flags)}}.Bytes()
	}
	for _, c := range []struct {
		shapes       []byte
		suffix, want string
	}{
		{group(90, pic(0, 0)), "-r90", storedGrid.shown(false, false, 1)},
		{group(90, pic(shapeFlipH, 0)), "-m90", storedGrid.shown(true, false, 1)},
		{group(90, inner(90, pic(0, 0))), "-r180", storedGrid.shown(false, false, 2)},
		{group(180, inner(90, pic(0, 90))), "", storedGrid.shown(false, false, 0)},
		{group(0, inner(0, pic(shapeFlipV, 0))), "-m180", storedGrid.shown(false, true, 0)},
	} {
		got := images(mustExtract(tt, turnedDeck(nil, [][][]byte{{c.shapes}}, storedGrid.png(tt)), &gofastcore.Options{Images: gofastcore.ImagesData}))
		if len(got) != 1 || got[0].ID != "image1.png"+c.suffix || readGrid(tt, got[0].Data) != c.want {
			tt.Errorf("%d images, %+v; want %q as %s", len(got), got, c.suffix, c.want)
		}
	}
}

// TestPictureAsShownWithField: a picture of a master whose shape has a
// text with a field, which each slide fills in, is turned all the same.
func TestPictureAsShownWithField(tt *testing.T) {
	shape := t.PPTShape{Top: 100, Left: 100, Right: 2000, Bottom: 300, Props: []t.ArtProp{turnedBy(90), showsFirst},
		Text: t.PPTText(4, "Page *", t.PPTField(0x0FD8, 5))}.Bytes()
	got := images(mustExtract(tt, turnedDeck([][]byte{shape}, make([][][]byte, 2), storedGrid.png(tt)), nil))
	if len(got) != 2 || got[0].ID != "image1.png-r90" || got[1].ID != "image1.png-r90" {
		tt.Errorf("images: %+v", got)
	}
}

// TestPictureAsShownOnEverySlide: a turned picture of the master is on
// each slide, the first has its data, and all this is the same for any
// number of workers and however the slides are asked for.
func TestPictureAsShownOnEverySlide(tt *testing.T) {
	shape := func(left int16, rot int32) []byte {
		return t.PPTShape{Top: 100, Left: left, Right: left + 200, Bottom: 300, Props: []t.ArtProp{turnedBy(rot), showsFirst}}.Bytes()
	}
	slides := make([][][]byte, 12)
	for i := range slides {
		if i%2 == 1 {
			slides[i] = [][]byte{shape(900, 0)}
		}
	}
	data := turnedDeck([][]byte{shape(100, 270)}, slides, storedGrid.png(tt))
	var first []byte
	for _, workers := range []int{1, 2, 7} {
		opts := gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers}
		doc := mustExtract(tt, data, &opts)
		js, err := json.Marshal(doc)
		if err != nil {
			tt.Fatal(err)
		}
		if first == nil {
			first = js
		} else if !bytes.Equal(first, js) {
			tt.Errorf("%d workers give another document", workers)
		}
		turned := 0
		for i, img := range images(doc) {
			if img.ID == "image1.png-r270" {
				if turned++; (img.Data != nil) != (turned == 1) || img.Width != 2 || img.Height != 3 {
					tt.Errorf("image %d: %+v", i, img)
				}
			} else if img.ID != "image1.png" {
				tt.Errorf("image %d: %s", i, img.ID)
			}
		}
		if turned != 12 {
			tt.Errorf("%d turned images, want 12", turned)
		}
		f, err := gofastmsbin.OpenBytes(data, &opts)
		if err != nil {
			tt.Fatal(err)
		}
		var parts gofastcore.Document
		for part, err := range f.Parts(context.Background()) {
			if err != nil {
				tt.Fatal(err)
			}
			parts.Parts = append(parts.Parts, part)
		}
		for i, img := range images(&parts) {
			if want := images(doc)[i]; img.ID != want.ID || !bytes.Equal(img.Data, want.Data) {
				tt.Errorf("Parts: image %d is %s, %d bytes", i, img.ID, len(img.Data))
			}
		}
		part, err := f.Part(context.Background(), 5)
		if err != nil {
			tt.Fatal(err)
		}
		parts.Parts = []gofastcore.Part{part}
		if got := images(&parts); len(got) != 1 || readGrid(tt, got[0].Data) != storedGrid.shown(false, false, 3) {
			tt.Errorf("Part: %+v", got)
		}
		f.Close()
	}
}

// TestPictureAsStored: a turned picture that cannot be decoded, or that a
// limit leaves no room for, is given as it is stored, with its size, and
// the part says so.
func TestPictureAsStored(tt *testing.T) {
	stored := storedGrid.png(tt)
	var large bytes.Buffer
	if err := png.Encode(&large, image.NewNRGBA(image.Rect(0, 0, 400, 300))); err != nil {
		tt.Fatal(err)
	}
	for _, c := range []struct {
		name     string
		data     []byte
		limit    int64
		w, h     int
		message  string
		exceeded bool
	}{
		{"cut short", stored[:50], 0, 3, 2, "it is not decoded: png: invalid format", false},
		{"past the limit", large.Bytes(), 800000 / gofastcore.PictureWork, 400, 300, "it is not decoded: decoding it would take more than the limits allow", true},
	} {
		shape := t.PPTShape{Top: 100, Left: 100, Right: 300, Bottom: 300, Props: []t.ArtProp{turnedBy(90), showsFirst}}.Bytes()
		file := turnedDeck(nil, [][][]byte{{shape, shape}}, c.data)
		doc := mustExtract(tt, file, &gofastcore.Options{Images: gofastcore.ImagesData, Limits: gofastcore.Limits{MaxDecodedBytes: c.limit}})
		got := images(doc)
		if len(got) != 2 || !bytes.Equal(got[0].Data, c.data) || got[1].Data != nil {
			tt.Fatalf("%s: %+v", c.name, got)
		}
		for _, img := range got {
			if img.ID != "image1.png" || img.Width != c.w || img.Height != c.h {
				tt.Errorf("%s: %s %dx%d, want %dx%d", c.name, img.ID, img.Width, img.Height, c.w, c.h)
			}
		}
		w, ok := warning(doc.Parts[0].Warnings, gofastcore.WarnImageAsStored)
		if !ok || w.Severity != gofastcore.SeverityWarning || !strings.HasPrefix(w.Message, "the data of 2 images is not as the document shows them; of the first: the document turns or mirrors it, and "+c.message) {
			tt.Errorf("%s: %+v", c.name, w)
		}
		if doc.Parts[0].Has(gofastcore.WarnLimitExceeded) != c.exceeded {
			tt.Errorf("%s: warnings %v", c.name, doc.Parts[0].Warnings)
		}
		// Without the data there is nothing to say.
		if mustExtract(tt, file, nil).Parts[0].Has(gofastcore.WarnImageAsStored) {
			tt.Errorf("%s: said without data", c.name)
		}
	}
	// A metafile, not compressed, which has no size in pixels.
	wmf := t.Art(0, 0x216, 0xF01B, t.Cat(make([]byte, 16), t.U32(4), make([]byte, 24), t.U32(4), []byte{0xFE, 0xFE}, []byte("data"))...)
	entry := t.Art(2, 3, 0xF007, t.Cat([]byte{3, 3}, make([]byte, 16), t.U16(0xFF), t.U32(uint32(len(wmf))), t.U32(1), t.U32(0), []byte{0, 0, 0, 0})...)
	deck := pptDeck{
		doc:    [][]byte{t.PPTContainer(t.PPTDrawingGroup, 0, t.ArtContainer(0xF000, t.Art(0, 0, 0xF006, make([]byte, 16)...), t.ArtContainer(0xF001, entry)))},
		slides: []pptSlide{{shapes: [][]byte{t.PPTShape{Top: 100, Left: 100, Right: 300, Bottom: 300, Flags: shapeFlipH, Props: []t.ArtProp{showsFirst, mirrors(shapeFlipH)}}.Bytes()}}},
	}
	streams := deck.file().Streams()
	streams["Pictures"] = wmf
	doc := mustExtract(tt, cfbtest.Compound(streams), &gofastcore.Options{Images: gofastcore.ImagesData})
	got := images(doc)
	if len(got) != 1 || got[0].ID != "image1.wmf" || len(got[0].Data) == 0 {
		tt.Fatalf("a metafile: %+v", got)
	}
	const want = "the data of 1 image is not as the document shows it: the document turns or mirrors it, and its format is not decoded here: image/wmf"
	if w, _ := warning(doc.Parts[0].Warnings, gofastcore.WarnImageAsStored); w.Message != want {
		tt.Errorf("a metafile: %q", w.Message)
	}
}

// croppedGrid is the picture the crops are tried on.
var croppedGrid = grid{"abcd", "efgh"}

// crops are the ways a file can crop it: what is cut off each side, with
// what the ID then has after it and the grid the picture is then given as,
// whole and as it is stored, or turned or mirrored. An empty shown is a
// picture given as it is stored.
var crops = []struct {
	cut           gofastcore.ImageCrop // as the file says it
	flipH         bool
	quarters      int
	suffix, shown string
	says          *gofastcore.ImageCrop
}{
	{gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5}, false, 0, "", "", &gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5, Width: 4, Height: 2}},
	// The side cut is that of the picture as it is stored.
	{gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5}, true, 0, "-m", "dcba/hgfe", &gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5, Width: 4, Height: 2}},
	{gofastcore.ImageCrop{Right: 0.5}, false, 1, "-r90", "ea/fb/gc/hd", &gofastcore.ImageCrop{Right: 0.5, Width: 4, Height: 2}},
	// A border is not added, and not said.
	{gofastcore.ImageCrop{Left: -0.5, Right: 0.25}, false, 0, "", "", &gofastcore.ImageCrop{Right: 0.25, Width: 4, Height: 2}},
	{gofastcore.ImageCrop{Left: -0.5, Top: -0.5}, false, 0, "", "", nil},
	// Less than half a pixel.
	{gofastcore.ImageCrop{Left: 0.1}, false, 0, "", "", nil},
	// Nothing is left.
	{gofastcore.ImageCrop{Left: 0.5, Right: 0.5}, false, 0, "", "", &gofastcore.ImageCrop{Left: 0.5, Right: 0.5, Width: 4, Height: 2}},
}

// checkCrops checks the images of a document that shows croppedGrid in
// each way of crops, stored with the given ID and bytes.
func checkCrops(tt *testing.T, name, id string, stored []byte, extract func(gofastcore.ImageMode) *gofastcore.Document) {
	tt.Helper()
	doc := extract(gofastcore.ImagesData)
	with, without := images(doc), images(extract(gofastcore.ImagesMeta))
	if len(with) != len(crops) || len(without) != len(crops) {
		tt.Fatalf("%s: %d and %d images, want %d", name, len(with), len(without), len(crops))
	}
	given := false
	for i, c := range crops {
		img, want := with[i], c.shown
		if want == "" {
			want = strings.Join(croppedGrid, "/")
		}
		if img.ID != id+c.suffix || img.Width != strings.Index(want+"/", "/") || img.Height != strings.Count(want, "/")+1 || !reflect.DeepEqual(img.Crop, c.says) {
			tt.Errorf("%s %+v: %s %dx%d, crop %+v", name, c, img.ID, img.Width, img.Height, img.Crop)
		}
		if m := without[i]; m.ID != img.ID || m.Width != img.Width || m.Height != img.Height || m.Data != nil || !reflect.DeepEqual(m.Crop, c.says) {
			tt.Errorf("%s %+v: without data %+v", name, c, m)
		}
		switch {
		case c.suffix != "":
			if img.Data == nil || readGrid(tt, img.Data) != want {
				tt.Errorf("%s %+v: %q, want %s", name, c, img.Data, want)
			}
		case given != (img.Data == nil) || !given && !bytes.Equal(img.Data, stored):
			tt.Errorf("%s %+v: the stored picture is not given once, as it is", name, c)
		default:
			given = true
		}
	}
	if w := asStored(doc); len(w) != 0 {
		tt.Errorf("%s: %q", name, w)
	}
}

// asStored returns the messages of image.as_stored of the parts.
func asStored(doc *gofastcore.Document) (out []string) {
	for _, p := range doc.Parts {
		for _, w := range p.Warnings {
			if w.Code == gofastcore.WarnImageAsStored && w.Severity == gofastcore.SeverityWarning {
				out = append(out, w.Message)
			}
		}
	}
	return out
}

// cutOff are the properties of a shape that crop its picture.
func cutOff(c gofastcore.ImageCrop) []t.ArtProp {
	fixed := func(v float64) uint32 { return uint32(int32(v * 65536)) }
	return []t.ArtProp{{ID: 0x0100, Value: fixed(c.Top)}, {ID: 0x0101, Value: fixed(c.Bottom)}, {ID: 0x0102, Value: fixed(c.Left)}, {ID: 0x0103, Value: fixed(c.Right)}}
}

// TestPictureCropped: the data of a picture that a slide, a document or a
// sheet crops is the picture whole, as it is stored or turned or mirrored,
// the image says what is cut off and how large the picture is whole, and a
// picture given in more than one way is one ID with its data once.
func TestPictureCropped(tt *testing.T) {
	stored := croppedGrid.png(tt)
	blip := t.Art(0, 0x6E0, 0xF01E, t.Cat(make([]byte, 16), []byte{0xFF}, stored)...)
	var onSlide, inText [][]byte
	var anchors []t.DocAnchor
	sheet := [][]byte{t.Label(0, 0, xfGeneral, "x")}
	var data []byte // the pictures of the characters, in the Data stream
	line := t.DocPara{}
	for i, c := range crops {
		flags := uint32(0)
		if c.flipH {
			flags = shapeFlipH
		}
		props := append(cutOff(c.cut), showsFirst)
		lies := append(props[:len(props):len(props)], turnedBy(int32(90*c.quarters)), mirrors(flags))
		onSlide = append(onSlide, t.PPTShape{Top: 100, Left: int16(100 + 300*i), Right: int16(300 + 300*i), Bottom: 300, Flags: flags, Props: lies}.Bytes())
		inText = append(inText, t.ArtContainer(0xF004, t.Art(2, 1, 0xF00A, t.U32(uint32(10+i), 0x0A00|flags)...), t.ArtProps(lies...)))
		anchors = append(anchors, t.DocAnchor{CP: i, Shape: uint32(10 + i)})
		sheet = append(sheet, t.MsoDrawing(t.ArtShape(uint32(i+1), 2, uint16(2+i), props...)), t.Obj(8, uint16(i+1)))
		shape := t.Cat(t.ArtContainer(0xF004, t.ArtProps(props...)), blip)
		line.Text += "\x01"
		line.Runs = append(line.Runs, t.DocRun{Len: 1, Chpx: wordPictureAt(len(data))})
		data = append(data, t.Cat(t.U32(uint32(68+len(shape))), t.U16(68), make([]byte, 62), shape)...)
	}
	entry := t.Art(2, 6, 0xF007, t.Cat([]byte{6, 6}, make([]byte, 16), t.U16(0xFF), t.U32(uint32(len(blip))), t.U32(1), t.U32(0), []byte{0, 0, 0, 0}, blip)...)
	store := t.ArtContainer(0xF000, t.Art(0, 0, 0xF006, make([]byte, 16)...), t.ArtContainer(0xF001, entry))
	word := wordFileOf(t.DocFile{
		Main:    []t.DocPara{{Text: strings.Repeat("\x08", len(crops)) + ".", Runs: []t.DocRun{{Len: len(crops), Chpx: t.Sprm(0x0855, 1)}, {Len: 1}}}},
		Drawing: t.Cat(store, []byte{0}, t.ArtContainer(0xF002, t.ArtContainer(0xF003, append([][]byte{wordShape(1, true)}, inText...)...))),
		Anchors: anchors,
	})
	for name, file := range map[string][]byte{"ppt": turnedDeck(nil, [][][]byte{onSlide}, stored), "doc": word} {
		checkCrops(tt, name, "image1.png", stored, func(m gofastcore.ImageMode) *gofastcore.Document {
			return mustExtract(tt, file, &gofastcore.Options{Images: m})
		})
	}

	// The pictures of a sheet and those in the line of a text are given
	// whole, and not turned: a picture shown in more than one place has its
	// data once, each place with its own crop.
	line.Text, line.Runs = line.Text+".", append(line.Runs, t.DocRun{Len: 1})
	streams := t.WordStreams(t.DocFile{Main: []t.DocPara{line}})
	streams["Data"] = data
	for name, file := range map[string][]byte{"xls": book([][]byte{t.DrawingGroup(stored)}, t.Sheet{Name: "S", Records: sheet}), "line": cfbtest.Compound(streams)} {
		got := images(mustExtract(tt, file, &gofastcore.Options{Images: gofastcore.ImagesData}))
		if len(got) != len(crops) {
			tt.Fatalf("%s: %d images", name, len(got))
		}
		seen := map[string]bool{}
		for i, img := range got {
			c := crops[i]
			if !strings.HasSuffix(img.ID, ".png") || !reflect.DeepEqual(img.Crop, c.says) {
				tt.Errorf("%s, %+v: %s, crop %+v", name, c, img.ID, img.Crop)
			}
			if (img.Data != nil) != !seen[img.ID] {
				tt.Errorf("%s, %+v: the stored picture is not given once, as it is", name, c)
			} else if img.Data != nil && !bytes.Equal(img.Data, stored) {
				tt.Errorf("%s, %+v: the stored picture is given other bytes", name, c)
			}
			seen[img.ID] = true
		}
	}
}

// TestPictureCroppedOnEverySlide: a picture of a master in a group, also
// one whose shape has a text with a field that each slide fills in, is
// cropped on each slide, and the first has its data.
func TestPictureCroppedOnEverySlide(tt *testing.T) {
	space := &[4]int32{0, 0, 1000, 1000}
	props := append(cutOff(gofastcore.ImageCrop{Left: 0.25}), showsFirst, turnedBy(180))
	group := t.ArtContainer(0xF003, t.PPTShape{Top: 100, Left: 100, Right: 1100, Bottom: 1100, Group: space, Flags: 1, Props: []t.ArtProp{turnedBy(0)}}.Bytes(),
		t.PPTShape{Child: &[4]int32{100, 100, 500, 400}, Flags: 2, Props: props}.Bytes())
	field := t.PPTShape{Top: 1200, Left: 100, Right: 2000, Bottom: 1500, Props: append(cutOff(gofastcore.ImageCrop{Bottom: 0.5}), showsFirst), Text: t.PPTText(4, "Page *", t.PPTField(0x0FD8, 5))}.Bytes()
	got := images(mustExtract(tt, turnedDeck([][]byte{group, field}, make([][][]byte, 3), croppedGrid.png(tt)), &gofastcore.Options{Images: gofastcore.ImagesData}))
	ids := map[string]struct {
		grid string
		crop *gofastcore.ImageCrop
	}{
		"image1.png-r180": {"hgfe/dcba", &gofastcore.ImageCrop{Left: 0.25, Width: 4, Height: 2}},
		"image1.png":      {"abcd/efgh", &gofastcore.ImageCrop{Bottom: 0.5, Width: 4, Height: 2}},
	}
	seen := map[string]int{}
	for i, img := range got {
		want, ok := ids[img.ID]
		if seen[img.ID]++; !ok || !reflect.DeepEqual(img.Crop, want.crop) || (img.Data != nil) != (seen[img.ID] == 1) {
			tt.Errorf("image %d: %+v", i, img)
		} else if img.Data != nil && readGrid(tt, img.Data) != want.grid {
			tt.Errorf("image %d: %s, want %s", i, readGrid(tt, img.Data), want.grid)
		}
	}
	if len(got) != 6 || len(seen) != 2 {
		tt.Errorf("%d images, %v", len(got), seen)
	}
}

// TestPictureNames: a name this library gives, a number and the extension
// of a type, cannot end like the position a picture is shown in, so that
// none has "-r0" after it and no two pictures have one name.
func TestPictureNames(tt *testing.T) {
	const pictures = 100
	stored, shapes := make([][]byte, pictures), [][]byte(nil)
	for i := range stored {
		g := slices.Clone(croppedGrid)
		g[0] = string(rune('a'+i%26)) + string(rune('a'+i/26)) + g[0][2:]
		stored[i] = g.png(tt)
		first := t.ArtProp{ID: 0x0104, Value: uint32(i + 1)}
		for _, props := range [][]t.ArtProp{{first}, {first, turnedBy(90)}, append(cutOff(gofastcore.ImageCrop{Left: 0.25}), first)} {
			shapes = append(shapes, t.PPTShape{Top: 100, Left: 100, Right: 300, Bottom: 300, Props: props}.Bytes())
		}
	}
	got := images(mustExtract(tt, turnedDeck(nil, [][][]byte{shapes}, stored...), nil))
	if len(got) != 3*pictures {
		tt.Fatalf("%d images", len(got))
	}
	for i, img := range got {
		if want := fmt.Sprintf("image%d.png%s", i/3+1, []string{"", "-r90", ""}[i%3]); img.ID != want {
			tt.Errorf("image %d is %s, want %s", i+1, img.ID, want)
		}
	}
}

// checkInks checks the images that extract gives of a document that shows
// testdata/cmyk.jpg, a JPEG of four inks: they have the IDs of want, the
// first has an RGB JPEG as its data, and without data they are the same.
func checkInks(tt testing.TB, name string, extract func(gofastcore.ImageMode) *gofastcore.Document, want ...string) {
	tt.Helper()
	with, without := extract(gofastcore.ImagesData), images(extract(gofastcore.ImagesMeta))
	got := images(with)
	if len(got) != len(want) || len(without) != len(want) {
		tt.Fatalf("%s: %d and %d images, want %d", name, len(got), len(without), len(want))
	}
	for i, img := range got {
		if m := without[i]; img.ID != want[i] || m.ID != want[i] || m.Width != img.Width || m.Height != img.Height || m.Data != nil {
			tt.Errorf("%s: image %d is %s %dx%d, without data %s %dx%d; want %s", name, i+1, img.ID, img.Width, img.Height, m.ID, m.Width, m.Height, want[i])
		}
		if i > 0 && want[i] == want[0] {
			if img.Data != nil {
				tt.Errorf("%s: image %d has its data again", name, i+1)
			}
			continue
		}
		cfg, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
		if err != nil || format != "jpeg" || cfg.ColorModel != color.YCbCrModel || cfg.Width != img.Width || cfg.Height != img.Height {
			tt.Errorf("%s: image %d is a %s of %dx%d, %v", name, i+1, format, cfg.Width, cfg.Height, err)
		}
	}
	for _, p := range with.Parts {
		if p.Has(gofastcore.WarnImageAsStored) {
			tt.Errorf("%s: %v", name, p.Warnings)
		}
	}
}

// inks returns testdata/cmyk.jpg, which go-fast-core's
// picture/testdata/make.py makes: 23 wide and 17 high.
func inks(tt testing.TB) []byte {
	tt.Helper()
	data, err := os.ReadFile("testdata/cmyk.jpg")
	if err != nil {
		tt.Fatal(err)
	}
	return data
}

// TestPictureInks: a JPEG of four inks is given as an RGB JPEG, also where
// the document neither crops nor turns it, with the ID it has as it is
// stored.
func TestPictureInks(tt *testing.T) {
	data := inks(tt)
	blip := t.Art(0, 0x46A, 0xF01D, t.Cat(make([]byte, 16), []byte{0xFF}, data)...)
	entry := t.Art(2, 5, 0xF007, t.Cat([]byte{5, 5}, make([]byte, 16), t.U16(0xFF), t.U32(uint32(len(blip))), t.U32(1), t.U32(0), []byte{0, 0, 0, 0}, blip)...)
	store := t.ArtContainer(0xF000, t.Art(0, 0, 0xF006, make([]byte, 16)...), t.ArtContainer(0xF001, entry))
	shown := t.ArtContainer(0xF004, t.Art(2, 1, 0xF00A, t.U32(10, 0x0A00)...), t.ArtProps(showsFirst))
	sheet := t.Cat(t.MsoDrawing(t.ArtShape(1, 2, 2, showsFirst)), t.Obj(8, 1), t.MsoDrawing(t.ArtShape(2, 2, 9, showsFirst)), t.Obj(8, 2))
	for name, d := range map[string]struct {
		file []byte
		want []string
	}{
		"ppt": {turnedDeck(nil, [][][]byte{{t.PPTShape{Top: 100, Left: 100, Right: 300, Bottom: 300, Props: []t.ArtProp{showsFirst}}.Bytes()}}, data), []string{"image1.png"}},
		"doc": {wordFileOf(t.DocFile{
			Main:    []t.DocPara{{Text: "\x08.", Runs: []t.DocRun{{Len: 1, Chpx: t.Sprm(0x0855, 1)}, {Len: 1}}}},
			Drawing: t.Cat(store, []byte{0}, t.ArtContainer(0xF002, t.ArtContainer(0xF003, wordShape(1, true), shown))),
			Anchors: []t.DocAnchor{{CP: 0, Shape: 10}},
		}), []string{"image1.jpg"}},
		"xls": {book([][]byte{t.Rec(0x00EB, store...)}, t.Sheet{Name: "S", Records: [][]byte{t.Label(0, 0, xfGeneral, "x"), sheet}}), []string{"image1.jpg", "image1.jpg"}},
	} {
		checkInks(tt, name, func(m gofastcore.ImageMode) *gofastcore.Document {
			return mustExtract(tt, d.file, &gofastcore.Options{Images: m})
		}, d.want...)
	}
}

// TestPictureAnyWorkers: many pictures of one part are the same, each with
// its data in the same block, and so are the warnings, for any number of
// workers and under any limit.
func TestPictureAnyWorkers(tt *testing.T) {
	stored := make([][]byte, 5)
	for i := range stored {
		g := make(grid, 30+10*i)
		for y := range g {
			row := make([]byte, 50)
			for x := range row {
				row[x] = 'a' + byte((x*x*7+y*13+x*y*i)%26)
			}
			g[y] = string(row)
		}
		stored[i] = g.png(tt)
	}
	stored[4] = stored[4][:len(stored[4])-30]
	shapes := make([][]byte, 20)
	for i := range shapes {
		left := int16(100 * i)
		shapes[i] = t.PPTShape{Top: 100, Left: left, Right: left + 90, Bottom: 190, Props: []t.ArtProp{turnedBy(int32(i % 4 * 90)), {ID: 0x0104, Value: uint32(1 + i%5)}}}.Bytes()
	}
	data := turnedDeck(nil, [][][]byte{shapes}, stored...)
	for _, limit := range []int64{0, 60_000, 20_000, 12_000} {
		var first []byte
		for _, workers := range []int{1, 2, 7} {
			doc := mustExtract(tt, data, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers, Limits: gofastcore.Limits{MaxDecodedBytes: limit}})
			js, err := json.Marshal(doc)
			if err != nil {
				tt.Fatal(err)
			}
			if first == nil {
				first = js
			} else if !bytes.Equal(first, js) {
				tt.Errorf("limit %d: %d workers give another document", limit, workers)
			}
			if limit == 0 && len(images(doc)) != 20 {
				tt.Errorf("%d images", len(images(doc)))
			}
		}
	}
}

// TestPictureInLastPart: a picture of the last part, which is still
// being made when all is read, is there, and so is its part.
func TestPictureInLastPart(tt *testing.T) {
	big := make(grid, 500)
	for y := range big {
		big[y] = strings.Repeat("abcdefg", 100)
	}
	shape := t.PPTShape{Top: 100, Left: 100, Right: 300, Bottom: 300, Props: []t.ArtProp{turnedBy(90), showsFirst}}.Bytes()
	data := turnedDeck(nil, [][][]byte{nil, nil, {shape}}, big.png(tt))
	for _, workers := range []int{1, 4} {
		opts := gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers}
		check := func(how string, parts ...gofastcore.Part) {
			tt.Helper()
			got := images(&gofastcore.Document{Parts: parts})
			if len(got) != 1 || got[0].ID != "image1.png-r90" || got[0].Data == nil || parts[len(parts)-1].Number != 3 {
				tt.Errorf("%s, %d workers: %d parts, images %+v", how, workers, len(parts), got)
			}
		}
		check("Extract", mustExtract(tt, data, &opts).Parts...)
		f, err := gofastmsbin.OpenBytes(data, &opts)
		if err != nil {
			tt.Fatal(err)
		}
		var parts []gofastcore.Part
		for part, err := range f.Parts(context.Background()) {
			if err != nil {
				tt.Fatal(err)
			}
			parts = append(parts, part)
		}
		check("Parts", parts...)
		part, err := f.Part(context.Background(), 3)
		if err != nil {
			tt.Fatal(err)
		}
		check("Part", part)
		f.Close()
	}
}

// TestPicturePartsLeft: a loop over the parts that is left early, or whose
// context ends in it, gets no part after that, with pictures being made.
func TestPicturePartsLeft(tt *testing.T) {
	const slides = 12
	shown, pictures := make([][][]byte, slides), make([][]byte, slides)
	for i := range slides {
		var b bytes.Buffer
		if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 100+i, 80))); err != nil {
			tt.Fatal(err)
		}
		pictures[i] = b.Bytes()
		shown[i] = [][]byte{t.PPTShape{Top: 100, Left: 100, Right: 300, Bottom: 300, Props: []t.ArtProp{turnedBy(90), {ID: 0x0104, Value: uint32(i + 1)}}}.Bytes()}
	}
	data := turnedDeck(nil, shown, pictures...)
	for _, workers := range []int{1, 4} {
		for _, c := range []struct {
			at        int
			cancelled bool
		}{{3, false}, {3, true}, {slides, true}} {
			f, err := gofastmsbin.OpenBytes(data, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers})
			if err != nil {
				tt.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			n, failed := 0, error(nil)
			for part, err := range f.Parts(ctx) {
				if failed != nil {
					tt.Fatal("a part after the error")
				}
				if failed = err; err != nil {
					continue
				}
				if n++; part.Number != n || len(part.Blocks) == 0 || part.Blocks[0].Image.Width != 80 || part.Blocks[0].Image.Data == nil {
					tt.Errorf("part %d is %d", n, part.Number)
				}
				if n == c.at && c.cancelled {
					cancel()
				} else if n == c.at {
					break
				}
			}
			// Ended in the last part, there is nothing left to give up.
			if cancel(); n != c.at || (c.cancelled && c.at < slides) != errors.Is(failed, context.Canceled) {
				tt.Errorf("%d workers, %+v: %d parts, %v", workers, c, n, failed)
			}
			f.Close()
		}
	}
}

// TestPictureAsShownCancelled: the end of the context while a picture is
// turned ends the reading.
func TestPictureAsShownCancelled(tt *testing.T) {
	var large bytes.Buffer
	if err := png.Encode(&large, image.NewNRGBA(image.Rect(0, 0, 400, 300))); err != nil {
		tt.Fatal(err)
	}
	data := turnedDeck(nil, [][][]byte{{t.PPTShape{Top: 100, Left: 100, Right: 300, Bottom: 300, Props: []t.ArtProp{turnedBy(90), showsFirst}}.Bytes()}}, large.Bytes())
	opts := &gofastcore.Options{Images: gofastcore.ImagesData, Workers: 1}
	ctx := &countedContext{Context: context.Background(), after: 1 << 30}
	if _, err := gofastmsbin.Extract(ctx, bytes.NewReader(data), int64(len(data)), opts); err != nil {
		tt.Fatal(err)
	}
	// The last looks are those of the writing of the picture.
	for _, left := range []int64{3, 6} {
		ctx := &countedContext{Context: context.Background(), after: ctx.n.Load() - left}
		if _, err := gofastmsbin.Extract(ctx, bytes.NewReader(data), int64(len(data)), opts); !errors.Is(err, context.Canceled) {
			tt.Errorf("ended %d looks before the end: %v", left, err)
		}
	}
}

// countedContext ends after a number of looks at it (Err).
type countedContext struct {
	context.Context
	n     atomic.Int64
	after int64
}

func (c *countedContext) Err() error {
	if c.n.Add(1) > c.after {
		return context.Canceled
	}
	return nil
}
