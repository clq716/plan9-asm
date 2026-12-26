// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build (amd64 || arm64 || (riscv64 && go1.27)) && !purego

package cipher

// polyvalTableInit builds the Karatsuba product table from the 16-byte POLYVAL
// authentication key h (little-endian byte order, as returned by
// deriveMessageKeys).
//
//go:noescape
func polyvalTableInitAsm(h *[16]byte, table *polyvalAsmTable)
