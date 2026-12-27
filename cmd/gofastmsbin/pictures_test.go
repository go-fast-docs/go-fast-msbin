// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// -images files, -spans and -emphasis, as every go-fast command has them.
func TestPicturesAndFormatting(t *testing.T) {
	dir := t.TempDir()
	var point bytes.Buffer
	if err := png.Encode(&point, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "a.doc")
	shape := msbintest.ArtContainer(0xF004, msbintest.ArtProps(msbintest.ArtProp{ID: 0x0381, Text: "un point"}),
		msbintest.Art(0, 0x6E0, 0xF01E, msbintest.Cat(make([]byte, 16), []byte{0xFF}, point.Bytes())...))
	// The picture is in the Data stream at 0: sprmCPicLocation and sprmCFSpec.
	at := msbintest.Cat(msbintest.U16(0x6A03), msbintest.U32(0), msbintest.Sprm(0x0855, 1))
	streams := msbintest.WordStreams(msbintest.DocFile{Main: []msbintest.DocPara{
		{Text: "Un mot \x13 HYPERLINK \"https://example.org\" \x14lié\x15", Runs: []msbintest.DocRun{{Len: 3}, {Len: 3, Chpx: msbintest.Sprm(0x0835, 1)}, {Len: 40}}},
		{Text: "\x01", Runs: []msbintest.DocRun{{Len: 1, Chpx: at}}},
	}})
	streams["Data"] = msbintest.Cat(msbintest.U32(uint32(68+len(shape))), msbintest.U16(68), make([]byte, 62), shape)
	if err := os.WriteFile(path, cfbtest.Compound(streams), 0o644); err != nil {
		t.Fatal(err)
	}
	file := fmt.Sprintf("%x", sha256.Sum256(point.Bytes()))[:32] + ".png"
	command := func(args ...string) (string, string, int) {
		var out, errs bytes.Buffer
		code := run(context.Background(), append(args, path), &out, &errs)
		return out.String(), errs.String(), code
	}
	const text = "Un **mot** [lié](<https://example.org>)\n\n"
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, text + "<!-- image -->\nun point\n"},
		{[]string{"-emphasis=false"}, "Un mot [lié](<https://example.org>)\n\n<!-- image -->\nun point\n"},
		{[]string{"-spans=false"}, "Un mot lié\n\n<!-- image -->\nun point\n"},
		{[]string{"-images-dir", filepath.Join(dir, "p")}, "/p/" + file + ")\n"},
		{[]string{"-images-dir", filepath.Join(dir, "p"), "-timeout=0"}, "/p/" + file + ")\n"},
		{[]string{"-images-dir", filepath.Join(dir, "p"), "-children=separate"}, "/p/" + file + ")\n"},
	} {
		out, errs, code := command(append(c.args, "-format", "markdown")...)
		if code != 0 || !strings.HasSuffix(strings.TrimSpace(out), strings.TrimSpace(c.want)) {
			t.Errorf("%q: status %d, %q, %s", c.args, code, out, errs)
		}
	}
	if _, errs, code := command("-format", "markdown", "-images", "files", "-o", filepath.Join(dir, "un rapport.md")); code != 0 {
		t.Fatal(errs)
	}
	md, err := os.ReadFile(filepath.Join(dir, "un rapport.md"))
	if err != nil || strings.TrimSpace(string(md)) != text+"![un point](un%20rapport.images/"+file+")" {
		t.Errorf("%q, %v", md, err)
	}
	for _, d := range []string{"p", "un rapport.images"} {
		if b, err := os.ReadFile(filepath.Join(dir, d, file)); err != nil || !bytes.Equal(b, point.Bytes()) {
			t.Errorf("%s: %d bytes, %v", d, len(b), err)
		}
	}
	if out, errs, code := command("-images-dir", filepath.Join(dir, "p")); code != 0 || !strings.Contains(out, file+`"`) || strings.Contains(out, `"data"`) {
		t.Errorf("JSON: status %d, %s%s", code, out, errs)
	}
	// A picture that cannot be saved fails its document, which is not written.
	if err := os.Symlink(filepath.Join(dir, "gone", "away"), filepath.Join(dir, "lost")); err != nil {
		t.Skip("no symbolic links here:", err)
	}
	if out, errs, code := command("-format", "markdown", "-images-dir", filepath.Join(dir, "lost")); code != 1 || out != "" || !strings.Contains(errs, "a picture cannot be saved") {
		t.Errorf("status %d, %q, %s", code, out, errs)
	}
}
