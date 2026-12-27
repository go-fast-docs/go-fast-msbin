// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package doc

import "github.com/go-fast-docs/go-fast-core/fieldcode"

// fltSymbol is the type number of SYMBOL ([MS-DOC] 2.9.90).
const fltSymbol = 0x39

// isSymbol reports whether the field is a SYMBOL field: by the type
// number the file stores for it, where it stores one [MS-DOC] lists, and
// otherwise by the first word of its code.
func (f *field) isSymbol() bool {
	if f.typed {
		return f.flt == fltSymbol
	}
	return fieldcode.Type(f.code) == "SYMBOL"
}

// symbolField puts the character of a SYMBOL field whose result holds no
// text in the text where the field stands, as go-fast-rtf does: Word
// writes such a field with an empty result, or with none, so the
// character is in the instruction alone. It is written as text typed
// there would be (fieldText).
func (r *reader) symbolField(code []byte, a attrs, c *chp) {
	// Text of one byte to a character is windows-1252 in a document of
	// Word 97 to 2003 ([MS-DOC] 2.9.73, FcCompressed), and so is the
	// byte of a field that names no other reading.
	text, _, missed, ok := fieldcode.Symbol(string(code), 1252)
	if !ok {
		return
	}
	r.unmapped += missed
	r.fieldText(text, a, c)
}

// fieldText writes text a field shows that is not in its result, where
// the field ends: in the run of the field's end mark, with that run's
// formatting (a), its display reasons and the link it is in; in a run a
// tracked change removed (c), with the text removed.
func (r *reader) fieldText(text string, a attrs, c *chp) {
	if r.d.opts != nil && r.d.opts.Spans {
		a.href = r.linkHref()
	}
	if c.del {
		d := r.deletion(c)
		d.attr(a)
		for _, ch := range text {
			d.put(ch)
		}
		return
	}
	r.attr(a)
	for _, ch := range text {
		r.put(ch)
	}
}
