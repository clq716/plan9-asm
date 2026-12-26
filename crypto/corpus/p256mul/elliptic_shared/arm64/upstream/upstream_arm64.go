// Origin: golang/go, src/crypto/elliptic/p256_asm_arm64.s (BSD-3-Clause).

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.

// Package upstream holds the arm64 version of Go's crypto/elliptic with the
// same slice arguments, as the baseline for the benchmark of the port.
package upstream

//go:noescape
func p256Mul(res, in1, in2 []uint64)

func P256Mul(res, in1, in2 []uint64) { p256Mul(res, in1, in2) }
