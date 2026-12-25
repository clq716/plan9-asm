// Written for this port; the path for values of 2^32 and above is the official
// code of github.com/solana-foundation/solana-go, base58/matmul_arm64.s (Apache-2.0).

#include "textflag.h"

// func decodeMatMul32(intermediate *[9]uint64, bin *[8]uint64)
//
// bin[k] = Σ intermediate[i] * decTable32[i][k] (mod 2^64), with the zero entries
// of the table skipped and row 8 added as intermediate[8], as in the official code.
//
// The callers pass base-58^5 limbs, below 2^30. When intermediate[0..7] are all
// below 2^32, each product is a 32x32-bit product, which UMLAL by element
// computes two columns at a time: 20 UMULL/UMLAL instead of 34 MADD and 34 table
// loads. Larger values take the official code.
TEXT ·decodeMatMul32(SB), NOSPLIT|NOFRAME, $0-16
	MOVD  intermediate+0(FP), R0
	MOVD  bin+8(FP), R2
	FLDPQ (R0), (F0, F1)   // V0 = x0, x1; V1 = x2, x3
	FLDPQ 32(R0), (F2, F3) // V2 = x4, x5; V3 = x6, x7
	VORR  V0.B16, V1.B16, V4.B16
	VORR  V2.B16, V3.B16, V5.B16
	VORR  V4.B16, V5.B16, V4.B16
	VMOV  V4.D[0], R4
	VMOV  V4.D[1], R5
	ORR   R5, R4, R4
	LSR   $32, R4, R4
	CBNZ  R4, big
	MOVD  64(R0), R3
	VEOR  V30.B16, V30.B16, V30.B16
	VMOV  R3, V30.D[1] // row 8: bin[7] += intermediate[8], as the start of a sum
	MOVD  $·decTable32(SB), R1
	FLDPQ 0(R1), (F8, F9) // row 0
	FLDPQ 32(R1), (F10, F11) // row 1
	FLDPQ 64(R1), (F12, F13) // row 2
	FLDPQ 96(R1), (F14, F15) // row 3
	FLDPQ 128(R1), (F16, F17) // row 4
	FLDPQ 160(R1), (F18, F19) // row 5
	FLDPQ 192(R1), (F20, F21) // row 6
	FLDPQ 224(R1), (F22, F23) // row 7
	WORD  $0x2f80a118 // umull v24.2d, v8.2s, v0.s[0]
	WORD  $0x6f80a119 // umull2 v25.2d, v8.4s, v0.s[0]
	WORD  $0x2f80a13a // umull v26.2d, v9.2s, v0.s[0]
	WORD  $0x6f80a13b // umull2 v27.2d, v9.4s, v0.s[0]
	WORD  $0x2f802958 // umlal v24.2d, v10.2s, v0.s[2]
	WORD  $0x6f802959 // umlal2 v25.2d, v10.4s, v0.s[2]
	WORD  $0x2f80297a // umlal v26.2d, v11.2s, v0.s[2]
	WORD  $0x6f80297b // umlal2 v27.2d, v11.4s, v0.s[2]
	WORD  $0x6f812199 // umlal2 v25.2d, v12.4s, v1.s[0]
	WORD  $0x2f8121ba // umlal v26.2d, v13.2s, v1.s[0]
	WORD  $0x6f8121bb // umlal2 v27.2d, v13.4s, v1.s[0]
	WORD  $0x6f8129d9 // umlal2 v25.2d, v14.4s, v1.s[2]
	WORD  $0x2f81a9fc // umull v28.2d, v15.2s, v1.s[2]
	WORD  $0x6f81a9fd // umull2 v29.2d, v15.4s, v1.s[2]
	WORD  $0x2f82223c // umlal v28.2d, v17.2s, v2.s[0]
	WORD  $0x6f82223d // umlal2 v29.2d, v17.4s, v2.s[0]
	WORD  $0x2f822a7c // umlal v28.2d, v19.2s, v2.s[2]
	WORD  $0x6f822a7d // umlal2 v29.2d, v19.4s, v2.s[2]
	WORD  $0x6f8322be // umlal2 v30.2d, v21.4s, v3.s[0]
	WORD  $0x6f832afe // umlal2 v30.2d, v23.4s, v3.s[2]
	VADD  V28.D2, V26.D2, V26.D2
	VADD  V29.D2, V27.D2, V27.D2
	VADD  V30.D2, V27.D2, V27.D2
	FMOVQ F24, (R2)
	FMOVQ F25, 16(R2)
	FMOVQ F26, 32(R2)
	FMOVQ F27, 48(R2)
	RET

big:
	// the official code

	// Load 9 intermediate values.
	MOVD	0(R0), R3
	MOVD	8(R0), R4
	MOVD	16(R0), R5
	MOVD	24(R0), R6
	MOVD	32(R0), R7
	MOVD	40(R0), R8
	MOVD	48(R0), R9
	MOVD	56(R0), R10
	MOVD	64(R0), R21

	// Zero accumulators for bin[0..7].
	MOVD	$0, R11
	MOVD	$0, R12
	MOVD	$0, R13
	MOVD	$0, R14
	MOVD	$0, R15
	MOVD	$0, R16
	MOVD	$0, R17
	MOVD	$0, R19

	MOVD	$·decTable32(SB), R1

	// Row 0: bin[k] += intermediate[0] * decTable32[0][k], k=0..6 (table[0][7]=0)
	MOVWU	0(R1), R20
	MADD	R3, R11, R20, R11
	MOVWU	4(R1), R20
	MADD	R3, R12, R20, R12
	MOVWU	8(R1), R20
	MADD	R3, R13, R20, R13
	MOVWU	12(R1), R20
	MADD	R3, R14, R20, R14
	MOVWU	16(R1), R20
	MADD	R3, R15, R20, R15
	MOVWU	20(R1), R20
	MADD	R3, R16, R20, R16
	MOVWU	24(R1), R20
	MADD	R3, R17, R20, R17

	// Row 1: k=1..6 (table[1][0]=0, table[1][7]=0)
	MOVWU	36(R1), R20
	MADD	R4, R12, R20, R12
	MOVWU	40(R1), R20
	MADD	R4, R13, R20, R13
	MOVWU	44(R1), R20
	MADD	R4, R14, R20, R14
	MOVWU	48(R1), R20
	MADD	R4, R15, R20, R15
	MOVWU	52(R1), R20
	MADD	R4, R16, R20, R16
	MOVWU	56(R1), R20
	MADD	R4, R17, R20, R17

	// Row 2: k=2..7
	MOVWU	72(R1), R20
	MADD	R5, R13, R20, R13
	MOVWU	76(R1), R20
	MADD	R5, R14, R20, R14
	MOVWU	80(R1), R20
	MADD	R5, R15, R20, R15
	MOVWU	84(R1), R20
	MADD	R5, R16, R20, R16
	MOVWU	88(R1), R20
	MADD	R5, R17, R20, R17
	MOVWU	92(R1), R20
	MADD	R5, R19, R20, R19

	// Row 3: k=3..7
	MOVWU	108(R1), R20
	MADD	R6, R14, R20, R14
	MOVWU	112(R1), R20
	MADD	R6, R15, R20, R15
	MOVWU	116(R1), R20
	MADD	R6, R16, R20, R16
	MOVWU	120(R1), R20
	MADD	R6, R17, R20, R17
	MOVWU	124(R1), R20
	MADD	R6, R19, R20, R19

	// Row 4: k=4..7
	MOVWU	144(R1), R20
	MADD	R7, R15, R20, R15
	MOVWU	148(R1), R20
	MADD	R7, R16, R20, R16
	MOVWU	152(R1), R20
	MADD	R7, R17, R20, R17
	MOVWU	156(R1), R20
	MADD	R7, R19, R20, R19

	// Row 5: k=5..7
	MOVWU	180(R1), R20
	MADD	R8, R16, R20, R16
	MOVWU	184(R1), R20
	MADD	R8, R17, R20, R17
	MOVWU	188(R1), R20
	MADD	R8, R19, R20, R19

	// Row 6: k=6..7
	MOVWU	216(R1), R20
	MADD	R9, R17, R20, R17
	MOVWU	220(R1), R20
	MADD	R9, R19, R20, R19

	// Row 7: k=7 only (table[7][7] = 656356768)
	MOVWU	252(R1), R20
	MADD	R10, R19, R20, R19

	// Row 8: table[8] = {0,0,0,0,0,0,0,1} -> bin[7] += intermediate[8]
	ADD	R21, R19, R19

	// Store bin[0..7].
	MOVD	R11, 0(R2)
	MOVD	R12, 8(R2)
	MOVD	R13, 16(R2)
	MOVD	R14, 24(R2)
	MOVD	R15, 32(R2)
	MOVD	R16, 40(R2)
	MOVD	R17, 48(R2)
	MOVD	R19, 56(R2)
	RET
