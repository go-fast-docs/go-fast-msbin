// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastmsbin_test

import (
	"math"
	"testing"
	"time"

	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	t "github.com/go-fast-docs/go-fast-msbin/internal/msbintest"
)

// When a document was last printed (the PIDSI_LASTPRINTED of the summary
// information, property 11) is in Metadata.Extra["printed"], the key of
// the series, in the form go-fast-ooxml gives a .docx's cp:lastPrinted
// in. A FILETIME of zero is no date, and nothing is said. One that is
// not a date that can be read is kept as written, the number in decimal,
// and said in the sentence of the other dates. It is read the same from
// a Word document and a workbook: the properties are read by one reader.
func TestPropertyLastPrinted(tt *testing.T) {
	filetime := func(v uint64) t.Raw {
		return t.Raw(t.Cat(t.U32(0x40), t.U32(uint32(v), uint32(v>>32))))
	}
	const year10000 = 2650467744000000000 // 1 January 10000, in the intervals of a FILETIME
	said := `the PIDSI_LASTPRINTED of the summary information is not a date that can be read; it is kept as written in Metadata.Extra["printed"]`
	for _, c := range []struct {
		name    string
		printed any
		want    string
		has     bool
		said    []string
	}{
		{name: "a date", printed: time.Date(2026, 3, 1, 9, 21, 44, 0, time.UTC), want: "2026-03-01T09:21:44Z", has: true},
		{name: "with a fraction of a second", printed: filetime(year10000 - 1), want: "9999-12-31T23:59:59.9999999Z", has: true},
		{name: "zero", printed: filetime(0)},
		{name: "past the year 9999", printed: filetime(year10000), want: "2650467744000000000", has: true, said: []string{said}},
		{name: "all bits set", printed: filetime(math.MaxUint64), want: "18446744073709551615", has: true, said: []string{said}},
		{name: "none"},
	} {
		props := []t.Prop{{ID: 2, Value: "A title"}}
		if c.printed != nil {
			props = append(props, t.Prop{ID: 11, Value: c.printed})
		}
		summary := map[string][]byte{"\x05SummaryInformation": t.PropertyStream(t.Section{Format: t.FmtSummary, CodePage: 1252, Props: props})}
		for kind, file := range map[string]map[string][]byte{"Word": wordFile(), "Excel": bookFile()} {
			doc := mustExtract(tt, cfbtest.Compound(with(file, summary)), nil)
			if got, has := doc.Metadata.Extra["printed"]; got != c.want || has != c.has {
				tt.Errorf("%s, %s: Extra[\"printed\"] %q (%v), want %q (%v)", kind, c.name, got, has, c.want, c.has)
			}
			wantLines(tt, kind+", "+c.name+": input.repaired", repaired(doc.Warnings), c.said)
			if doc.Metadata.Title != "A title" || !doc.Metadata.Created.IsZero() || !doc.Metadata.Modified.IsZero() {
				tt.Errorf("%s, %s: %+v", kind, c.name, doc.Metadata)
			}
		}
	}
}
