// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package doc

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core/langid"
)

// A language identifier gives the tag go-fast-core's langid names it
// by, which is that of [MS-LCID], also for a row the specification
// marks reserved and names; one the table does not name, the language
// of its primary language ("fr", "en"); one that states no language,
// none.
func TestLidTag(t *testing.T) {
	for lid, want := range map[uint16]string{
		0x040C: "fr-FR", 0x0C0C: "fr-CA", 0x080C: "fr-BE", 0x100C: "fr-CH", 0x000C: "fr",
		0x0409: "en-US", 0x0809: "en-GB", 0x4009: "en-IN", 0x0407: "de-DE", 0x0C0A: "es-ES", 0x040A: "es-ES",
		0x7C0C: "fr", 0xE40C: "fr-015",
		0x0000: "", 0x0400: "", 0x7C09: "en", 0x2409: "en-029", 0xFFFF: "",
	} {
		got, ok := langid.Tag(uint32(lid))
		if got != want || ok != (want != "") {
			t.Errorf("langid.Tag(%#04x) = %q, %v, want %q", lid, got, ok, want)
		}
	}
	// The French identifiers: every identifier whose primary language
	// is French (0x0C in its low ten bits) and no other. The table
	// names seventeen, French with no region and sixteen regions, and
	// the other 47 are French of no region.
	named, french := 0, 0
	for lid := uint32(0); lid <= 0xFFFF; lid++ {
		tag, _ := langid.Tag(lid)
		if tag == "fr" || strings.HasPrefix(tag, "fr-") {
			french++
			if tag != "fr" || lid == 0x000C {
				named++
			}
			if lid&0x3FF != 0x0C {
				t.Errorf("%#04x is %q", lid, tag)
			}
		} else if lid&0x3FF == 0x0C {
			t.Errorf("%#04x is %q", lid, tag)
		}
	}
	if named != 17 || french != 64 {
		t.Errorf("%d French identifiers named of %d, want 17 of 64", named, french)
	}
}
