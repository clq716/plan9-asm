// Copyright (c) 2024, Intel Corporation.
// SPDX-License-Identifier: BSD-3-Clause

//go:build amd64 && !noasmtest
// +build amd64,!noasmtest

// This file contains Intel AMD64-specific optimizations for DEFLATE decompression.
// It provides assembly-accelerated Huffman decoding that significantly improves
// decompression performance on supported Intel architectures.
package flate

// decodeHuffmanAsmArchV3 is the assembly implementation of optimized Huffman decoding
// for Intel ArchLevel 3 and above. This function is implemented in assembly language
// for maximum performance.
func decodeHuffmanAsmArchV3(state *inflate, output []byte, offset int) (written int, errno int)
