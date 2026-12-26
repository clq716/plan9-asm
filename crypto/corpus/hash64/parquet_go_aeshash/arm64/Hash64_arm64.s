#include "textflag.h"

// AESENC(x, k) = AESMC(AESE(x, 0)) ^ k. AESE adds its key first, so the key of
// one round becomes the key operand of the next AESE.

// func Hash64(value uint64, seed uintptr) uintptr
TEXT ·Hash64(SB), NOSPLIT, $0-24
	FMOVD  value+0(FP), F1
	FMOVD  seed+8(FP), F0
	MOVD   $·aeskeysched(SB), R0
	VLD1   (R0), [V2.B16, V3.B16, V4.B16]
	VEOR   V5.B16, V5.B16, V5.B16
	VZIP1  V1.D2, V0.D2, V0.D2 // seed, value
	AESE   V5.B16, V0.B16
	AESMC  V0.B16, V0.B16
	AESE   V2.B16, V0.B16
	AESMC  V0.B16, V0.B16
	AESE   V3.B16, V0.B16
	AESMC  V0.B16, V0.B16
	VEOR   V4.B16, V0.B16, V0.B16
	FMOVD  F0, ret+16(FP)
	RET
