// Written for this port.

#include "textflag.h"

// dst[3i+k] = src[4i+k] for k < 3, i < n; n is a multiple of 8.
//
// Sixteen pixels: two LDP of q registers, three TBL of two registers and three
// 16-byte stores, instead of LD4 and ST3, which this core splits into many
// micro-operations. With n mod 16 = 8 and n > 8 the last sixteen pixels are done
// again from 8 pixels back, writing the same bytes again. n = 8 uses LD4 and ST3
// of 8-byte vectors like the official code: no table to load.

// TBL indexes of the three output vectors of a group of sixteen pixels, each
// relative to the two source vectors it reads.
DATA rgbIdx<>+0(SB)/8, $0x0908060504020100
DATA rgbIdx<>+8(SB)/8, $0x141211100e0d0c0a
DATA rgbIdx<>+16(SB)/8, $0x0e0d0c0a09080605
DATA rgbIdx<>+24(SB)/8, $0x1918161514121110
DATA rgbIdx<>+32(SB)/8, $0x141211100e0d0c0a
DATA rgbIdx<>+40(SB)/8, $0x1e1d1c1a19181615
GLOBL rgbIdx<>(SB), RODATA|NOPTR, $48

#define SIXTEEN \
	FLDPQ (R1), (F0, F1)                   \
	FLDPQ 32(R1), (F2, F3)                 \
	VTBL  V4.B16, [V0.B16, V1.B16], V16.B16 \
	VTBL  V5.B16, [V1.B16, V2.B16], V17.B16 \
	VTBL  V6.B16, [V2.B16, V3.B16], V18.B16 \
	FMOVQ F16, (R0)                        \
	FMOVQ F17, 16(R0)                      \
	FMOVQ F18, 32(R0)

// func rgbFromRGBA(dst, src *byte, n int)
TEXT ·rgbFromRGBA(SB), NOSPLIT, $0-24
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD n+16(FP), R2
	SUBS $16, R2, R2
	BLT  small
	MOVD $rgbIdx<>(SB), R3
	VLD1 (R3), [V4.B16, V5.B16, V6.B16]
	AND  $15, R2, R4 // 0, or 8 pixels after the last full group

	PCALIGN $16
loop:
	SIXTEEN
	ADD  $64, R1
	ADD  $48, R0
	SUBS $16, R2, R2
	BGE  loop
	CBZ  R4, done
	SUB  $32, R1
	SUB  $24, R0
	SIXTEEN
	RET

small:
	// n = 0 or 8, as in the official code
	ADDS $16, R2, R2
	BEQ  done
	VLD4 (R1), [V0.B8, V1.B8, V2.B8, V3.B8]
	VST3 [V0.B8, V1.B8, V2.B8], (R0)

done:
	RET
