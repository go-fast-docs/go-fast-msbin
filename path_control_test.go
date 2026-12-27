// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-core/vba/vbatest"
)

// A VBA project in a storage whose name holds a control character: its
// modules give the storage of the project's modules as their location,
// the name written as go-fast-core's PathEscape writes it, which
// PathUnescape reads back. They had no location before, as
// go-fast-core's Validate allows no control character in a path.
func TestMacroPathWithControlCharacter(t *testing.T) {
	streams := with(bookFile(), vbatest.VBAStreams("Some\x01where 5%/", 1252,
		vbatest.VBAModule{Name: "Module1", Code: "Sub Hello()\r\nEnd Sub\r\n"}))
	doc := mustExtract(t, cfbtest.Compound(streams), nil)
	if err := doc.Validate(); err != nil {
		t.Fatal(err)
	}
	blocks := doc.Parts[len(doc.Parts)-1].Blocks
	if len(blocks) != 1 || blocks[0].Attrs[gofastcore.AttrStored] != gofastcore.StoredMacro {
		t.Fatalf("blocks %+v", blocks)
	}
	if got, want := blocks[0].Loc.Path, "Some%01where 5%25/VBA"; got != want {
		t.Errorf("path %q, want %q", got, want)
	}
	if got, want := gofastcore.PathUnescape(blocks[0].Loc.Path), "Some\x01where 5%/VBA"; got != want {
		t.Errorf("the path reads back as %q, want %q", got, want)
	}
}
