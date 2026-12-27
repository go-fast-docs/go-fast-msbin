// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package xls

import (
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/go-fast-docs/go-fast-core/formula"
	"github.com/go-fast-docs/go-fast-msbin/internal/ptg"
	"github.com/go-fast-docs/go-fast-msbin/internal/warn"
)

// A formula longer than warn.MaxFormula bytes is not read back, and that
// is so of the formula as it is given: one within the bound as its
// strings are read, whose code points from U+0080 to U+009F are written
// as characters of three bytes, is not given past the bound.
func TestFormulaBoundIsOfTheFormulaGiven(t *testing.T) {
	str := func(s string) []byte {
		u := utf16.Encode([]rune(s))
		b := []byte{0x17, byte(len(u)), 1}
		for _, c := range u {
			b = append(b, byte(c), byte(c>>8))
		}
		return b
	}
	quoted := func(strings_ int, s string) []byte {
		rgce := str(s)
		for i := 1; i < strings_; i++ {
			rgce = append(append(rgce, str(s)...), 0x08) // & the next
		}
		return rgce
	}
	// 63 strings of 255 code points of two bytes: 32,318 bytes read,
	// 48,383 written.
	text, cleaned, ok := formulaText(quoted(63, strings.Repeat("\u0081", 255)), nil, &ptg.Book{}, formula.Place{})
	if ok {
		t.Errorf("a formula of %d bytes is given, past the bound of %d", len(text), warn.MaxFormula)
	}
	if n := cleaned.Counts; n.Replaced != 0 {
		t.Errorf("%d characters counted for a formula that is not given", n.Replaced)
	}
	// One that is within the bound as given is read back, and counted.
	text, cleaned, ok = formulaText(quoted(40, strings.Repeat("\u0081", 255)), nil, &ptg.Book{}, formula.Place{})
	if !ok || len(text) != 40*(3*255+2)+39 {
		t.Errorf("a formula of 30,719 bytes: %d bytes, %v", len(text), ok)
	}
	if n := cleaned.Counts; n.Replaced != 40*255 {
		t.Errorf("%d characters counted, want %d", n.Replaced, 40*255)
	}
}
