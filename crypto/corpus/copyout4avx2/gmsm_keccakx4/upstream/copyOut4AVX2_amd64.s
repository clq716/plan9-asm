// Copyright 2025 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build amd64 && !purego

#include "textflag.h"

// TRANSPOSE4x4 transposes a 4×4 matrix of uint64 values in Y0-Y3.
// Input:  Y0={a0,a1,a2,a3}, Y1={b0,b1,b2,b3}, Y2={c0,c1,c2,c3}, Y3={d0,d1,d2,d3}
// Output: Y0={a0,b0,c0,d0}, Y1={a1,b1,c1,d1}, Y2={a2,b2,c2,d2}, Y3={a3,b3,c3,d3}
// Uses Y4, Y5, Y6, Y7 as temporaries.
#define TRANSPOSE4x4() \
	VPUNPCKLQDQ Y1, Y0, Y4 \  // {a0, b0, a2, b2}
	VPUNPCKHQDQ Y1, Y0, Y5 \  // {a1, b1, a3, b3}
	VPUNPCKLQDQ Y3, Y2, Y6 \  // {c0, d0, c2, d2}
	VPUNPCKHQDQ Y3, Y2, Y7 \  // {c1, d1, c3, d3}
	VPERM2I128 $0x20, Y6, Y4, Y0 \ // {a0, b0, c0, d0}
	VPERM2I128 $0x20, Y7, Y5, Y1 \ // {a1, b1, c1, d1}
	VPERM2I128 $0x31, Y6, Y4, Y2 \ // {a2, b2, c2, d2}
	VPERM2I128 $0x31, Y7, Y5, Y3    // {a3, b3, c3, d3}

// func copyOut4AVX2(state *State4, out0, out1, out2, out3 *byte, lanes int)
TEXT ·copyOut4AVX2(SB), NOSPLIT, $0-48
	MOVQ state+0(FP), AX
	MOVQ out0+8(FP), R8
	MOVQ out1+16(FP), R9
	MOVQ out2+24(FP), R10
	MOVQ out3+32(FP), R11
	MOVQ lanes+40(FP), CX

	XORQ DX, DX  // DX = offset counter (0, 4, 8, ...)

copyout_loop4:
	// Check if we have at least 4 lanes remaining
	MOVQ CX, BX
	SUBQ DX, BX
	CMPQ BX, $4
	JL copyout_tail

	// Load 4 interleaved lanes from state
	MOVQ DX, BX
	SHLQ $5, BX     // BX = DX * 32 (byte offset into state)
	VMOVDQU (AX)(BX*1), Y0       // lane DX+0: {s0, s1, s2, s3}
	VMOVDQU 32(AX)(BX*1), Y1     // lane DX+1
	VMOVDQU 64(AX)(BX*1), Y2     // lane DX+2
	VMOVDQU 96(AX)(BX*1), Y3     // lane DX+3

	// Transpose: rows=lanes, cols=states → rows=states, cols=lanes
	TRANSPOSE4x4()

	// Store 32 bytes (4 sequential uint64) to each output buffer
	MOVQ DX, BX
	SHLQ $3, BX     // BX = DX * 8 (byte offset into output)
	VMOVDQU Y0, (R8)(BX*1)
	VMOVDQU Y1, (R9)(BX*1)
	VMOVDQU Y2, (R10)(BX*1)
	VMOVDQU Y3, (R11)(BX*1)

	ADDQ $4, DX
	JMP copyout_loop4

copyout_tail:
	// Process remaining lanes one at a time
	CMPQ DX, CX
	JGE copyout_done

	MOVQ DX, BX
	SHLQ $5, BX     // byte offset into state
	MOVQ (AX)(BX*1), R12       // state[lane*4+0]
	MOVQ 8(AX)(BX*1), R13     // state[lane*4+1]
	MOVQ 16(AX)(BX*1), R14    // state[lane*4+2]
	MOVQ 24(AX)(BX*1), R15    // state[lane*4+3]

	MOVQ DX, BX
	SHLQ $3, BX     // byte offset into output
	MOVQ R12, (R8)(BX*1)
	MOVQ R13, (R9)(BX*1)
	MOVQ R14, (R10)(BX*1)
	MOVQ R15, (R11)(BX*1)

	INCQ DX
	JMP copyout_tail

copyout_done:
	VZEROUPPER
	RET
