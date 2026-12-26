// Origin: intel/fastgo, compress/flate/internal/deflate/lz77_stub_arm64.go (BSD-3-Clause).

// Package upstream holds the arm64 kernel of github.com/intel/fastgo for comparison.
//
// Copyright (c) 2024, Intel Corporation.
// SPDX-License-Identifier: BSD-3-Clause
package upstream

import "unsafe"

type level1context struct{}

type token = uint32

func lz77Asm32kL12V2(base *level1context, input []byte, processed int, offset int, tokens []token, maxToken int) (nOffset int, ntokens []token)

// Lz77 is lz77Asm32kL12V2; base points to the table followed by the histogram.
func Lz77(base unsafe.Pointer, input []byte, processed int, offset int, tokens []uint32, maxToken int) (nOffset int, ntokens []uint32) {
	return lz77Asm32kL12V2((*level1context)(base), input, processed, offset, tokens, maxToken)
}
