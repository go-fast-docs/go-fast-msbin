// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-msbin"
	"github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// look is an EMF drawing that draws the word "label": the picture that
// stands for an embedded document.
const look = "AQAAAGQAAAAAAAAAAAAAAGMAAABPAAAAAAAAAAAAAADsCQAA8AcAACBFTUYAAAEA0AAAAAMAAAAQAAAAAAAAAAAAAAAAAAAA6AMAAOgDAAD+AAAA/gAAAAAAAAAAAAAAAAAAAFQAAABYAAAAAAAAAAAAAABkAAAAUAAAAAEAAAAAAIA/AACAPwIAAAAAAAAABQAAAEwAAAAAAAAAAAAAAAAAAAD//////////wAAAABsAGEAYgBlAGwAAAAOAAAAFAAAAAAAAAAAAAAAFAAAAA=="

// TestPreviewText: the text drawn in the picture of an embedded document is
// not given where the document is read and written, and is given where
// -children=false leaves the document out.
func TestPreviewText(t *testing.T) {
	picture, err := base64.StdEncoding.DecodeString(look)
	if err != nil {
		t.Fatal(err)
	}
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	w.Write(picture)
	w.Close()
	cat, u16, u32, sprm := msbintest.Cat, msbintest.U16, msbintest.U32, msbintest.Sprm
	blip := msbintest.Art(0, 0x3D4, 0xF01A, cat(make([]byte, 16), u32(uint32(len(picture))), make([]byte, 24), u32(uint32(z.Len())), []byte{0, 0xFE}, z.Bytes())...)
	shape := msbintest.ArtContainer(0xF004, msbintest.ArtProps(), blip)
	inner := msbintest.WordStreams(msbintest.DocFile{Main: []msbintest.DocPara{{Text: "inside"}}})
	code := "\x13 EMBED Word.Document.8 "
	streams := msbintest.WordStreams(msbintest.DocFile{Main: []msbintest.DocPara{{Text: code + "\x14\x01\x15.", Runs: []msbintest.DocRun{{Len: len(code)},
		{Len: 1, Chpx: cat(sprm(0x6A03, 0xEB, 3, 0, 0), sprm(0x080A, 1))}, {Len: 1, Chpx: cat(sprm(0x0855, 1), sprm(0x6A03, 0, 0, 0, 0))}, {Len: 2}}}}})
	streams["Data"] = cat(u32(uint32(68+len(shape))), u16(68), make([]byte, 62), shape)
	streams["ObjectPool/_1003/WordDocument"], streams["ObjectPool/_1003/1Table"] = inner["WordDocument"], inner["1Table"]
	outer := cfbtest.Compound(streams)

	path := filepath.Join(t.TempDir(), "outer.doc")
	if err := os.WriteFile(path, outer, 0o600); err != nil {
		t.Fatal(err)
	}
	for args, labels := range map[string]int{"-format=json": 0, "-format=text": 0, "-format=text -children=separate": 0, "-format=text -children=false": 1, "-format=json -children=false": 0} {
		var out, errs bytes.Buffer
		if status := run(context.Background(), append(strings.Fields("-quiet "+args), path), &out, &errs); status != 0 {
			t.Fatalf("%s: status %d: %s", args, status, errs.String())
		}
		if n := strings.Count(out.String(), "label"); n != labels {
			t.Errorf("%s: the text of the picture is there %d times, want %d:\n%s", args, n, labels, out.String())
		}
		if inner := strings.Contains(out.String(), "inside"); inner != (args != "-format=text -children=false") {
			t.Errorf("%s: the text of the embedded document: %v", args, inner)
		}
	}
}

// TestReads: what the command says of an embedded file beforehand
// (Options.ChildReads) is whether it reads it.
func TestReads(t *testing.T) {
	word := func(password string) []byte {
		streams := msbintest.WordStreams(msbintest.DocFile{Main: []msbintest.DocPara{{Text: "inside"}}})
		if password != "" {
			msbintest.EncryptWord(streams, msbintest.CryptRC4, password)
		}
		return cfbtest.Compound(streams)
	}
	plain, encrypted, newer := word(""), word("secret"), docx(t, "inside")
	extractor := &gofastmsbin.Extractor{}
	for _, c := range []struct {
		name     string
		data     []byte
		password string
		want     bool
	}{
		{"a document", plain, "", true},
		{"an encrypted one", encrypted, "", false},
		{"an encrypted one, with its password", encrypted, "secret", true},
		{"an encrypted one, with another password", encrypted, "other", false},
		{"one cut off", plain[:600], "", false},
		{"an Office Open XML file", newer, "", true},
		{"one of these cut off", newer[:len(newer)/4], "", false},
		{"another compound file", cfbtest.Compound(map[string][]byte{"Other": []byte("data")}), "", false},
		{"a PDF", []byte("%PDF-1.7 and so on"), "", false},
		{"a PDF that a document follows", append([]byte("%PDF-1.7 and so on"), newer...), "", false},
		{"nothing", nil, "", false},
	} {
		opts := gofastcore.Options{Password: c.password}
		r, size := bytes.NewReader(c.data), int64(len(c.data))
		if got := reads(extractor, opts)(c.name, "", r, size); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
		// It is what children then does.
		if _, err := children(extractor)(context.Background(), c.name, "", r, size, &opts); (err == nil) != c.want {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if reads(extractor, gofastcore.Options{})("a.doc", "", nil, 0) {
		t.Error("without the bytes it cannot be told")
	}
}
