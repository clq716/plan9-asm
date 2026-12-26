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

// func xorIn4AVX2(state *State4, in0, in1, in2, in3 *byte, lanes int)
TEXT ·xorIn4AVX2(SB), NOSPLIT, $0-48
	MOVQ state+0(FP), AX
	MOVQ in0+8(FP), R8
	MOVQ in1+16(FP), R9
	MOVQ in2+24(FP), R10
	MOVQ in3+32(FP), R11
	MOVQ lanes+40(FP), CX

	XORQ DX, DX  // DX = lane offset counter

xorin_loop4:
	MOVQ CX, BX
	SUBQ DX, BX
	CMPQ BX, $4
	JL xorin_tail

	// Load 32 bytes from each input buffer (4 consecutive uint64 = 4 lanes per state)
	MOVQ DX, BX
	SHLQ $3, BX     // BX = DX * 8 (byte offset into inputs)
	VMOVDQU (R8)(BX*1), Y0    // {in0_lane_j, in0_lane_j+1, in0_lane_j+2, in0_lane_j+3}
	VMOVDQU (R9)(BX*1), Y1
	VMOVDQU (R10)(BX*1), Y2
	VMOVDQU (R11)(BX*1), Y3

	// Transpose: rows=states, cols=lanes → rows=lanes, cols=states
	TRANSPOSE4x4()

	// XOR into state at interleaved positions
	MOVQ DX, BX
	SHLQ $5, BX     // BX = DX * 32 (byte offset into state)
	VPXOR (AX)(BX*1), Y0, Y0
	VMOVDQU Y0, (AX)(BX*1)
	VPXOR 32(AX)(BX*1), Y1, Y1
	VMOVDQU Y1, 32(AX)(BX*1)
	VPXOR 64(AX)(BX*1), Y2, Y2
	VMOVDQU Y2, 64(AX)(BX*1)
	VPXOR 96(AX)(BX*1), Y3, Y3
	VMOVDQU Y3, 96(AX)(BX*1)

	ADDQ $4, DX
	JMP xorin_loop4

xorin_tail:
	CMPQ DX, CX
	JGE xorin_done

	// Load 8 bytes from each input, interleave, XOR into state
	MOVQ DX, BX
	SHLQ $3, BX     // byte offset into inputs
	MOVQ (R8)(BX*1), R12
	MOVQ (R9)(BX*1), R13
	MOVQ (R10)(BX*1), R14
	MOVQ (R11)(BX*1), R15

	MOVQ DX, BX
	SHLQ $5, BX     // byte offset into state
	XORQ (AX)(BX*1), R12
	MOVQ R12, (AX)(BX*1)
	XORQ 8(AX)(BX*1), R13
	MOVQ R13, 8(AX)(BX*1)
	XORQ 16(AX)(BX*1), R14
	MOVQ R14, 16(AX)(BX*1)
	XORQ 24(AX)(BX*1), R15
	MOVQ R15, 24(AX)(BX*1)

	INCQ DX
	JMP xorin_tail

xorin_done:
	VZEROUPPER
	RET
