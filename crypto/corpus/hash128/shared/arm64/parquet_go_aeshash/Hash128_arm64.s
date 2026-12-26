#include "textflag.h"

// The length 16, repeated as four 16-bit words in the upper half.
DATA length<>+0(SB)/8, $0
DATA length<>+8(SB)/8, $0x0010001000100010
GLOBL length<>(SB), RODATA|NOPTR, $16

// SCRAMBLE is AESENC(x, x) = AESMC(AESE(x, 0)) ^ x: the state is its own round
// key. V7 is zero, old is overwritten.
#define SCRAMBLE(x, old) \
	VMOV  x.B16, old.B16 \
	AESE  V7.B16, x.B16  \
	AESMC x.B16, x.B16   \
	VEOR  old.B16, x.B16, x.B16

// func Hash128(value [16]byte, seed uintptr) uintptr
TEXT ·Hash128(SB), NOSPLIT, $0-32
	FMOVD seed+16(FP), F0
	MOVD  $length<>(SB), R0
	MOVD  $·aeskeysched(SB), R1
	FMOVQ (R0), F1
	FMOVQ (R1), F2
	// Callers usually store value as two words: a 16-byte load would have to wait for both.
	FMOVD value_0+0(FP), F3
	FMOVD value_8+8(FP), F5
	VZIP1 V5.D2, V3.D2, V3.D2
	VEOR  V7.B16, V7.B16, V7.B16
	VEOR  V1.B16, V0.B16, V0.B16
	VEOR  V2.B16, V0.B16, V0.B16
	SCRAMBLE(V0, V4)
	VEOR  V3.B16, V0.B16, V0.B16
	SCRAMBLE(V0, V4)
	SCRAMBLE(V0, V4)
	SCRAMBLE(V0, V4)
	FMOVD F0, ret+24(FP)
	RET
