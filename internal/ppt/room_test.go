// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package ppt

import (
	"testing"
	"unsafe"

	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
	"github.com/go-fast-docs/go-fast-msbin/internal/officeart"
	"github.com/go-fast-docs/go-fast-msbin/internal/warn"
)

// Room for the items of a drawing of many shapes is made once, and only for
// shapes whose bytes can give an item: not for empty records, nor past the
// bound on a slide's shapes.
func TestShapesRoom(tt *testing.T) {
	picture := t.ArtContainer(officeart.SpContainer, t.ArtProps(t.ArtProp{ID: officeart.PropBlip, Value: 1}))
	empty := t.ArtContainer(officeart.SpContainer)
	// Room made at once is rounded up to whole pages of 8 KiB: at most one
	// page of items more than asked for, whatever the size of an item is
	// (192 bytes with pointers of 32 bits, 304 with 64).
	page := 8192/int(unsafe.Sizeof(item{})) + 1
	for _, c := range []struct {
		name             string
		pictures, empty  int
		items, roomBelow int
	}{
		{"few", 100, 0, 100, 256},
		{"many", 5000, 0, 5000, 5000 + page},
		{"empty records after them", 300, 100_000, 300, 512},
		{"more than are read", warn.MaxSlideShapes + 5000, 0, warn.MaxSlideShapes, warn.MaxSlideShapes + page},
	} {
		shapes := make([][]byte, 0, c.pictures+c.empty)
		for range c.pictures {
			shapes = append(shapes, picture)
		}
		for range c.empty {
			shapes = append(shapes, empty)
		}
		drawing := t.PPTShapes(t.ArtContainer(officeart.SpgrContainer, shapes...))
		s := &slideReader{d: &Deck{}, ref: &slideRef{}}
		items := s.shapes(drawing[8:])
		if len(items) != c.items || cap(items) > c.roomBelow {
			tt.Errorf("%s: %d items in room for %d, want %d in room for %d at most", c.name, len(items), cap(items), c.items, c.roomBelow)
		}
	}
}
