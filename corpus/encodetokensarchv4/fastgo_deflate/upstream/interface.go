// Copyright (c) 2024, Intel Corporation.
// SPDX-License-Identifier: BSD-3-Clause

//go:build amd64 && !noasmtest
// +build amd64,!noasmtest

// This file contains Intel AMD64-specific optimizations for token encoding.
// It provides assembly-accelerated implementations for encoding LZ77 tokens
// into DEFLATE bit streams with optimal performance on different Intel architectures.
package deflate

// Assembly implementations for different Intel architecture levels
func encodeTokensArchV4(hist *histogram, tokens []token, buf *BitBuf) int
