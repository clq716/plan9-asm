// Written for this port.

#include "textflag.h"

// func encodeMatMul32(src *[32]byte, intermediate *[9]uint64)
//
// intermediate[0] = 0, intermediate[k+1] = Σ bin[i] * encTable32[i][k] for i <= k
// (mod 2^64), bin the eight big-endian 32-bit words of src.
//
// The products of 32-bit values with 64-bit sums are exactly what UMLAL by
// element computes, two columns per instruction: 20 UMULL/UMLAL instead of 36
// MADD and 36 table loads. Columns 4-7 are summed in two chains each (rows 0-2
// or 0-3, and the rest), added at the end, to keep the dependency chains short.
TEXT ·encodeMatMul32(SB), NOSPLIT|NOFRAME, $0-16
	MOVD  src+0(FP), R0
	MOVD  intermediate+8(FP), R2
	MOVD  $·encTable32(SB), R1
	FLDPQ (R0), (F0, F1)
	VREV32 V0.B16, V0.B16 // bin[0..3]
	VREV32 V1.B16, V1.B16 // bin[4..7]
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
	WORD  $0x2fa02158 // umlal v24.2d, v10.2s, v0.s[1]
	WORD  $0x6fa02159 // umlal2 v25.2d, v10.4s, v0.s[1]
	WORD  $0x2fa0217a // umlal v26.2d, v11.2s, v0.s[1]
	WORD  $0x6fa0217b // umlal2 v27.2d, v11.4s, v0.s[1]
	WORD  $0x6f802999 // umlal2 v25.2d, v12.4s, v0.s[2]
	WORD  $0x2f8029ba // umlal v26.2d, v13.2s, v0.s[2]
	WORD  $0x6f8029bb // umlal2 v27.2d, v13.4s, v0.s[2]
	WORD  $0x6fa029d9 // umlal2 v25.2d, v14.4s, v0.s[3]
	WORD  $0x2fa0a9fc // umull v28.2d, v15.2s, v0.s[3]
	WORD  $0x6fa029fb // umlal2 v27.2d, v15.4s, v0.s[3]
	WORD  $0x2f81223c // umlal v28.2d, v17.2s, v1.s[0]
	WORD  $0x6f81a23d // umull2 v29.2d, v17.4s, v1.s[0]
	WORD  $0x2fa1227c // umlal v28.2d, v19.2s, v1.s[1]
	WORD  $0x6fa1227d // umlal2 v29.2d, v19.4s, v1.s[1]
	WORD  $0x6f812abd // umlal2 v29.2d, v21.4s, v1.s[2]
	WORD  $0x6fa12afd // umlal2 v29.2d, v23.4s, v1.s[3]
	VADD  V28.D2, V26.D2, V26.D2
	VADD  V29.D2, V27.D2, V27.D2
	MOVD  ZR, (R2)
	FMOVQ F24, 8(R2)
	FMOVQ F25, 24(R2)
	FMOVQ F26, 40(R2)
	FMOVQ F27, 56(R2)
	RET
