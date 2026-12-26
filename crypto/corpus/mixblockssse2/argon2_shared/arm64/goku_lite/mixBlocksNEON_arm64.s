#include "textflag.h"

// func mixBlocksNEON(out, a, b, c *block)
//
// out = a ^ b ^ c, 128 bytes per iteration. All loads of an iteration come before
// its stores, so out may be one of the inputs. Loading 128 bytes from one block
// before turning to the next is about 5% faster than alternating every 64 bytes.
TEXT ·mixBlocksNEON(SB), NOSPLIT, $0-32
	MOVD out+0(FP), R0
	MOVD a+8(FP), R1
	MOVD b+16(FP), R2
	MOVD c+24(FP), R3
	MOVD $8, R4

loop:
	FLDPQ 0(R1), (F0, F1)
	FLDPQ 32(R1), (F2, F3)
	FLDPQ 64(R1), (F4, F5)
	FLDPQ 96(R1), (F6, F7)
	FLDPQ 0(R2), (F8, F9)
	FLDPQ 32(R2), (F10, F11)
	FLDPQ 64(R2), (F12, F13)
	FLDPQ 96(R2), (F14, F15)
	FLDPQ 0(R3), (F16, F17)
	FLDPQ 32(R3), (F18, F19)
	FLDPQ 64(R3), (F20, F21)
	FLDPQ 96(R3), (F22, F23)
	VEOR V8.B16, V0.B16, V0.B16
	VEOR V9.B16, V1.B16, V1.B16
	VEOR V10.B16, V2.B16, V2.B16
	VEOR V11.B16, V3.B16, V3.B16
	VEOR V12.B16, V4.B16, V4.B16
	VEOR V13.B16, V5.B16, V5.B16
	VEOR V14.B16, V6.B16, V6.B16
	VEOR V15.B16, V7.B16, V7.B16
	VEOR V16.B16, V0.B16, V0.B16
	VEOR V17.B16, V1.B16, V1.B16
	VEOR V18.B16, V2.B16, V2.B16
	VEOR V19.B16, V3.B16, V3.B16
	VEOR V20.B16, V4.B16, V4.B16
	VEOR V21.B16, V5.B16, V5.B16
	VEOR V22.B16, V6.B16, V6.B16
	VEOR V23.B16, V7.B16, V7.B16
	FSTPQ (F0, F1), 0(R0)
	FSTPQ (F2, F3), 32(R0)
	FSTPQ (F4, F5), 64(R0)
	FSTPQ (F6, F7), 96(R0)
	ADD $128, R1
	ADD $128, R2
	ADD $128, R3
	ADD $128, R0
	SUBS $1, R4
	BNE loop
	RET
