// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !purego

package sha3

// keccakF1600x4AVX2 permutes four states at once. The same state may be
// passed for multiple lanes: every lane is loaded before any is stored, and
// duplicate lanes compute (and store) the same output.
//
//go:noescape
func keccakF1600x4AVX2(a0, a1, a2, a3 *[200]byte)
