// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

//go:build race

package gofastmsbin_test

// underRace says the tests were built with the race detector, which makes
// a program allocate more than it otherwise would.
const underRace = true
