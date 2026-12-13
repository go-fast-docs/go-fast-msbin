package doc

import (
	"strings"
	"testing"
)

// A language identifier gives the tag [MS-LCID] names it by; a French
// one the table does not name, "fr"; one that states no language, and
// any other the table does not name or only reserves, none.
func TestLidTag(t *testing.T) {
	for lid, want := range map[uint16]string{
		0x040C: "fr-FR", 0x0C0C: "fr-CA", 0x080C: "fr-BE", 0x100C: "fr-CH", 0x000C: "fr",
		0x0409: "en-US", 0x0809: "en-GB", 0x4009: "en-IN", 0x0407: "de-DE", 0x0C0A: "es-ES", 0x040A: "es-ES_tradnl",
		0x7C0C: "fr", 0xE40C: "fr",
		0x0000: "", 0x0400: "", 0x7C09: "", 0x2409: "", 0xFFFF: "",
	} {
		if got := lidTag(lid); got != want {
			t.Errorf("lidTag(%#04x) = %q, want %q", lid, got, want)
		}
	}
	// The French identifiers of the table: French with no region, and
	// fifteen regions.
	french := 0
	for lid, tag := range lidTags {
		if tag == "fr" || strings.HasPrefix(tag, "fr-") {
			french++
			if lid&0xFF != 0x0C {
				t.Errorf("%#04x is %q", lid, tag)
			}
		} else if lid&0x3FF == 0x0C {
			t.Errorf("%#04x is %q", lid, tag)
		}
	}
	if french != 16 || len(lidTags) != 410 {
		t.Errorf("%d French identifiers of %d, want 16 of 410", french, len(lidTags))
	}
}
