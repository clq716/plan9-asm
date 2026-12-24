// SPDX-FileCopyrightText: 2018 The Go Authors. All rights reserved.
// SPDX-License-Identifier: BSD-3-Clause

//go:build !gccgo
// +build !gccgo

// Package xor provides utility functions used by other Pion
// packages. AMD64 arch.
package xor

//go:noescape
func xorBytesSSE2(dst, a, b *byte, n int)
