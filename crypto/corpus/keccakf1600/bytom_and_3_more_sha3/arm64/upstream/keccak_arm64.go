// Origin: golang/go, src/crypto/internal/fips140/sha3/sha3_arm64.s (BSD-3-Clause).

// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package upstream holds sha3_arm64.s of the Go standard library, which uses
// the SHA-3 instructions. Go itself enables it only on Apple hardware.
package upstream

//go:noescape
func KeccakF1600(a *[200]byte)
