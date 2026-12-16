package gofastmsbin_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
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
			for y := len(rows) - 1; y >= 0; y-- {
				turned[x] = append(turned[x], rows[y][x])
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
		{"past the limit", large.Bytes(), 100000, 400, 300, "it is not decoded: decoding it would take more than the limits allow", true},
	} {
		shape := t.PPTShape{Top: 100, Left: 100, Right: 300, Bottom: 300, Props: []t.ArtProp{turnedBy(90), showsFirst}}.Bytes()
		file := turnedDeck(nil, [][][]byte{{shape, shape}}, c.data)
		doc := mustExtract(tt, file, &gofastcore.Options{Images: gofastcore.ImagesData, Limits: gofastcore.Limits{MaxDecodedBytes: c.limit}})
		got := images(doc)
		if len(got) != 2 || !bytes.Equal(got[0].Data, c.data) || got[1].Data != nil {
			tt.Fatalf("%s: %+v", c.name, got)
		}
		for _, img := range got {
			if img.ID != "image1.png-r90" || img.Width != c.w || img.Height != c.h {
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
	const want = "the data of 1 image is not as the document shows it: the document turns or mirrors it, and its format is not decoded here: image/x-wmf"
	if w, _ := warning(doc.Parts[0].Warnings, gofastcore.WarnImageAsStored); w.Message != want {
		tt.Errorf("a metafile: %q", w.Message)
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
