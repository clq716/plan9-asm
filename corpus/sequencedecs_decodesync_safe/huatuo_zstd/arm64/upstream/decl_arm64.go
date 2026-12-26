// Origin: klauspost/compress, zstd/seqdec_arm64.s (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.

// Package upstream holds the arm64 version of klauspost/compress as the baseline
// for the benchmark of the port in the parent directory.
package upstream

import "unsafe"

//go:noescape
func DecodeSync(s, br, ctx unsafe.Pointer) int
