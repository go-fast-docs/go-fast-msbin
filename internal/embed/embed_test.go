// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package embed

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// A storage whose name holds a control character, C1 among them, gives
// its path as go-fast-core's PathEscape writes it, which PathUnescape
// reads back: go-fast-core's Validate allows no control character in a
// string, and such a storage gave no place before. Only a name that is
// not valid UTF-8 gives none. Found by FuzzExtract (U+0080 in a
// storage's name).
func TestOriginPathControl(tt *testing.T) {
	for _, c := range []struct {
		name string
		want string // "": no place
	}{
		{"_989232967", "ObjectPool/_989232967"},
		{"Olé", "ObjectPool/Olé"},
		{"50%", "ObjectPool/50%"},
		{"_\x01", "ObjectPool/_%01"},
		{"_\x7f", "ObjectPool/_%7F"},
		{"_\u0080", "ObjectPool/_%C2%80"},
		{"_\u009f%", "ObjectPool/_%C2%9F%25"},
		{"_\xff", ""},
	} {
		var res Result
		res.add(Object{Path: []string{"ObjectPool", c.name}}, listed("object", "", 1))
		got := ""
		if o := res.Children[0].Source.Origin; o != nil {
			got = o.Loc.Path
		}
		if got != c.want {
			tt.Errorf("%q: path %q, want %q", c.name, got, c.want)
		}
		if name := gofastcore.PathUnescape(got); got != "" && name != "ObjectPool/"+c.name {
			tt.Errorf("%q: the path %q reads back as %q", c.name, got, name)
		}
		doc := gofastcore.New("doc")
		doc.Parts = []gofastcore.Part{{Kind: gofastcore.PartBody, Number: 1,
			Blocks: []gofastcore.Block{{Kind: gofastcore.KindParagraph, Text: "Text."}}}}
		doc.Children = res.Children
		if err := doc.Validate(); err != nil {
			tt.Errorf("%q: %v", c.name, err)
		}
	}
}
