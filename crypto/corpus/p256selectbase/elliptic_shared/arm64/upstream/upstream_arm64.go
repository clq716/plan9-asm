// Origin: golang/go, src/crypto/elliptic/p256_asm_arm64.s (BSD-3-Clause).

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.

// Package upstream holds the arm64 version of Go's crypto/elliptic, extended
// from 32 to 64 table entries, as the baseline for the benchmark of the port.
package upstream

//go:noescape
func p256SelectBase(point, table []uint64, idx int)

func P256SelectBase(point, table []uint64, idx int) { p256SelectBase(point, table, idx) }
