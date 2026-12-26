#include "textflag.h"

DATA init<>+0(SB)/8, $0xdbe6d5d5fe4cce2f
DATA init<>+8(SB)/8, $0xa4093822299f31d0
DATA init<>+16(SB)/8, $0x13198a2e03707344
DATA init<>+24(SB)/8, $0x243f6a8885a308d3
DATA init<>+32(SB)/8, $0x3bd39e10cb0ef593
DATA init<>+40(SB)/8, $0xc0acf169b5f18a8c
DATA init<>+48(SB)/8, $0xbe5466cf34e90c6c
DATA init<>+56(SB)/8, $0x452821e638d01377
GLOBL init<>(SB), RODATA|NOPTR, $64

// func initialize(state *[16]uint64, key []byte)
TEXT ·initialize(SB), NOSPLIT, $0-32
	MOVD   state+0(FP), R0
	MOVD   key_base+8(FP), R1
	MOVD   $init<>(SB), R2
	FLDPQ  (R1), (F0, F1)
	FLDPQ  (R2), (F4, F5)
	FLDPQ  32(R2), (F6, F7)
	VREV64 V0.S4, V2.S4
	VREV64 V1.S4, V3.S4
	VEOR   V4.B16, V0.B16, V0.B16
	VEOR   V5.B16, V1.B16, V1.B16
	VEOR   V6.B16, V2.B16, V2.B16
	VEOR   V7.B16, V3.B16, V3.B16
	FSTPQ  (F0, F1), (R0)
	FSTPQ  (F2, F3), 32(R0)
	FSTPQ  (F4, F5), 64(R0)
	FSTPQ  (F6, F7), 96(R0)
	RET
