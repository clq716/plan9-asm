// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build (amd64 || arm64 || (riscv64 && go1.27)) && !purego

package cipher

// polyvalBlocksUpdate processes len(blocks)/16 complete 16-byte blocks,
// updating the accumulator y in-place.  blocks must be a multiple of 16 bytes.
//
//go:noescape
func polyvalBlocksUpdateAsm(table *polyvalAsmTable, y *[16]byte, blocks []byte)
