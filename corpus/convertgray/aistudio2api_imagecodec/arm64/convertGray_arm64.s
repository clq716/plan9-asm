// Written for this port.

#include "textflag.h"

// dst[4i+k] = float64(src[i] * 0x101) for k = 0..3 and i < n.
//
// 32 bytes are written per pixel, so the bound is two 16-byte stores per pixel
// (about 1.06 cycles); this loop takes about 1.1. The doubles are made without
// conversion instructions: TBL puts the two copies of src[i] into the low bytes
// and 0x4330 into the top bytes of a 64-bit lane, which is the double 2^52 + g;
// FSUB of 2^52 leaves g exactly. Every vector holds two pixels, EXT moves the
// second one down, and STP of a D register with itself writes 16 bytes.
// The last 1-7 pixels of n >= 8 repeat the last group of eight, writing the
// same values again; n < 8 goes pixel by pixel.

#define FSUB2D(m, n, d) WORD $(0x4EE0D400 | (m)<<16 | (n)<<5 | (d)) // fsub vd.2d, vn.2d, vm.2d

// TBL indexes for pixels 2k and 2k+1: bytes 0 and 1 the pixel, 2-5 zero (out of
// range), 6 and 7 the bytes 0x30 and 0x43 at 16 and 17 of the table V0:V1.
DATA grayTab<>+0(SB)/8, $0x1110ffffffff0000
DATA grayTab<>+8(SB)/8, $0x1110ffffffff0101
DATA grayTab<>+16(SB)/8, $0x1110ffffffff0202
DATA grayTab<>+24(SB)/8, $0x1110ffffffff0303
DATA grayTab<>+32(SB)/8, $0x1110ffffffff0404
DATA grayTab<>+40(SB)/8, $0x1110ffffffff0505
DATA grayTab<>+48(SB)/8, $0x1110ffffffff0606
DATA grayTab<>+56(SB)/8, $0x1110ffffffff0707
DATA grayTab<>+64(SB)/8, $0x4330 // V1: bytes 16 and 17 of the table
DATA grayTab<>+72(SB)/8, $0
DATA grayTab<>+80(SB)/8, $0x4330000000000000 // 2^52
DATA grayTab<>+88(SB)/8, $0x4330000000000000
GLOBL grayTab<>(SB), RODATA|NOPTR, $96

// eight pixels from R1 to R0
#define EIGHT \
	FMOVD (R1), F0 \
	VTBL V24.B16, [V0.B16, V1.B16], V16.B16 \
	VTBL V25.B16, [V0.B16, V1.B16], V17.B16 \
	VTBL V26.B16, [V0.B16, V1.B16], V18.B16 \
	VTBL V27.B16, [V0.B16, V1.B16], V19.B16 \
	FSUB2D(2, 16, 16) \
	FSUB2D(2, 17, 17) \
	FSUB2D(2, 18, 18) \
	FSUB2D(2, 19, 19) \
	VEXT $8, V16.B16, V16.B16, V20.B16 \
	VEXT $8, V17.B16, V17.B16, V21.B16 \
	VEXT $8, V18.B16, V18.B16, V22.B16 \
	VEXT $8, V19.B16, V19.B16, V23.B16 \
	FSTPD (F16, F16), 0(R0) \
	FSTPD (F16, F16), 16(R0) \
	FSTPD (F20, F20), 32(R0) \
	FSTPD (F20, F20), 48(R0) \
	FSTPD (F17, F17), 64(R0) \
	FSTPD (F17, F17), 80(R0) \
	FSTPD (F21, F21), 96(R0) \
	FSTPD (F21, F21), 112(R0) \
	FSTPD (F18, F18), 128(R0) \
	FSTPD (F18, F18), 144(R0) \
	FSTPD (F22, F22), 160(R0) \
	FSTPD (F22, F22), 176(R0) \
	FSTPD (F19, F19), 192(R0) \
	FSTPD (F19, F19), 208(R0) \
	FSTPD (F23, F23), 224(R0) \
	FSTPD (F23, F23), 240(R0)

// func convertGray(dst *float64, src *byte, n int)
TEXT ·convertGray(SB), NOSPLIT, $0-24
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD n+16(FP), R2
	SUBS $8, R2, R2
	BLT  small
	MOVD $grayTab<>(SB), R4
	VLD1.P 64(R4), [V24.B16, V25.B16, V26.B16, V27.B16]
	VLD1 (R4), [V1.B16, V2.B16]
	AND  $7, R2, R3   // pixels after the last full group of eight

	PCALIGN $32
loop:
	EIGHT
	ADD  $8, R1
	ADD  $256, R0
	SUBS $8, R2, R2
	BGE  loop

	CBZ  R3, done
	// the last eight pixels again, ending at pixel n
	SUB  $8, R3, R3
	ADD  R3, R1, R1
	ADD  R3<<5, R0, R0
	EIGHT
	RET

small:
	ADDS $8, R2, R2
	BEQ  done

one:
	MOVBU.P 1(R1), R3
	ORRW    R3<<8, R3, R3
	UCVTFWD R3, F0
	FSTPD   (F0, F0), (R0)
	FSTPD   (F0, F0), 16(R0)
	ADD     $32, R0
	SUBS    $1, R2, R2
	BNE     one

done:
	RET
