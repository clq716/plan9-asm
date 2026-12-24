// Copyright (c) 2024, Intel Corporation.
// SPDX-License-Identifier: BSD-3-Clause

//go:build amd64 && !noasmtest
// +build amd64,!noasmtest

// This file contains Intel AMD64-specific optimizations for Huffman-only compression.
// It provides assembly-accelerated implementations that are automatically selected
// based on the detected CPU architecture level.
package deflate

func encodeHuffmansArchV4(hist *histogram, input []byte, buf *BitBuf) int
