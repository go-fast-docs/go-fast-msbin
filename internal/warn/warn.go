// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package warn holds the library's fixed bounds and the texts that say
// what they left out. What counts them, and the messages the libraries
// share, are go-fast-core's package loss; the codes are go-fast-core's
// too: this library has none of its own.
package warn

import (
	"github.com/go-fast-docs/go-fast-core"
)

// TextLimit says the text budget ran out, worded by go-fast-core as in
// every library; what it cut follows it in a message of its own.
var TextLimit = gofastcore.TextLimitMessage("")
