// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

DATA simpleBitPack4WordsPermdIdx<>+0x00(SB)/8, $0x0000000100000000
DATA simpleBitPack4WordsPermdIdx<>+0x08(SB)/8, $0x0000000500000004
DATA simpleBitPack4WordsPermdIdx<>+0x10(SB)/8, $0x0000000300000002
DATA simpleBitPack4WordsPermdIdx<>+0x18(SB)/8, $0x0000000700000006
GLOBL simpleBitPack4WordsPermdIdx<>(SB), RODATA, $32

DATA simpleBitPack6ShuffleIdx<>+0x00(SB)/8, $0x0908060504020100
DATA simpleBitPack6ShuffleIdx<>+0x08(SB)/8, $0x808080800E0D0C0A
DATA simpleBitPack6ShuffleIdx<>+0x10(SB)/8, $0x0908060504020100
DATA simpleBitPack6ShuffleIdx<>+0x18(SB)/8, $0x808080800E0D0C0A
GLOBL simpleBitPack6ShuffleIdx<>(SB), RODATA, $32

DATA simpleBitPack6MaddubswWord<>+0x00(SB)/2, $0x4001
GLOBL simpleBitPack6MaddubswWord<>(SB), RODATA, $2

DATA simpleBitPack6MaddwdDword<>+0x00(SB)/4, $0x10000001
GLOBL simpleBitPack6MaddwdDword<>(SB), RODATA, $4

// simpleBitPack6BitsAVX2 narrows 32 coefficients to bytes with AVX2, then emits
// the 6-bit byte layout required by FIPS 204 SimpleBitPack for b=6:
//   x = c0 | (c1 << 6) | (c2 << 12) | (c3 << 18)
//   out = [x0, x8, x16] per 4-coefficient group.
//
// The AVX2 pack is fully vectorized:
// 1) VPMADDUBSW with [1,64] forms p=a+64*b and q=c+64*d in 16-bit lanes.
// 2) VPMADDWD with [1,4096] forms g=p+(q<<12), one 24-bit group per dword.
// 3) VPSHUFB drops each dword's highest byte and compacts to 24 output bytes.
TEXT ·simpleBitPack6BitsAVX2(SB), NOSPLIT, $32-16
	MOVQ dst+0(FP), AX
	MOVQ f+8(FP), BX
	MOVL $8, DX

	VMOVDQU simpleBitPack4WordsPermdIdx<>(SB), Y12
	VPBROADCASTW simpleBitPack6MaddubswWord<>(SB), Y13
	VPBROADCASTD simpleBitPack6MaddwdDword<>(SB), Y14
	VMOVDQU simpleBitPack6ShuffleIdx<>(SB), Y15

simpleBitPack6BitsLoop:
	VMOVDQU (BX), Y0
	VMOVDQU 32(BX), Y1
	VMOVDQU 64(BX), Y2
	VMOVDQU 96(BX), Y3

	VPACKUSDW Y1, Y0, Y0
	VPACKUSDW Y3, Y2, Y2
	VPERMD Y0, Y12, Y0
	VPERMD Y2, Y12, Y2
	VPACKUSWB Y2, Y0, Y0
	VPERMD Y0, Y12, Y0

	VPMADDUBSW Y13, Y0, Y1
	VPMADDWD Y14, Y1, Y1
	VPSHUFB Y15, Y1, Y1
	VMOVDQU Y1, 0(SP)
	MOVQ 0(SP), R8
	MOVQ R8, 0(AX)
	MOVL 8(SP), R8
	MOVL R8, 8(AX)
	MOVQ 16(SP), R8
	MOVQ R8, 12(AX)
	MOVL 24(SP), R8
	MOVL R8, 20(AX)
	ADDQ $24, AX

	ADDQ $128, BX
	DECQ DX
	JNZ simpleBitPack6BitsLoop

	VZEROUPPER
	RET
