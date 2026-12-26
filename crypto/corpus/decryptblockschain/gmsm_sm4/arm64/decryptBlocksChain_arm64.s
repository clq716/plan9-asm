//go:build !purego

// SM4-CBC decryption with the SM4E instruction of ARMv8.2 (FEAT_SM4).
// Written for this port; the interface is that of emmansun/gmsm internal/sm4.

#include "textflag.h"

// SM4E Vb.4S, Vk.4S: four rounds of block b with the four round keys in register k.
#define SM4E(k, b) WORD $(0xcec08400 | (k)<<5 | (b))

#define ROUNDS1(k) \
	SM4E(k, 0)

#define ROUNDS2(k) \
	SM4E(k, 0); \
	SM4E(k, 1)

#define ROUNDS4(k) \
	SM4E(k, 0); \
	SM4E(k, 1); \
	SM4E(k, 2); \
	SM4E(k, 3)

#define ROUNDS8(k) \
	SM4E(k, 0); \
	SM4E(k, 1); \
	SM4E(k, 2); \
	SM4E(k, 3); \
	SM4E(k, 4); \
	SM4E(k, 5); \
	SM4E(k, 6); \
	SM4E(k, 7)

// The 32 round keys are in V24-V31, in the order of use.
#define ALL(R) \
	R(24); \
	R(25); \
	R(26); \
	R(27); \
	R(28); \
	R(29); \
	R(30); \
	R(31)

// The result of SM4E has its words in reverse order and in the byte order of the
// machine, so the output block is the state with all 16 bytes reversed.
#define REVERSE V23.B16
#define PREV V22.B16

// func decryptBlocksChain(xk *uint32, dst, src []byte, iv *byte)
TEXT ·decryptBlocksChain(SB), NOSPLIT, $0-64
	MOVD	xk+0(FP), R0
	MOVD	dst+8(FP), R1
	MOVD	src+32(FP), R2
	MOVD	src_len+40(FP), R3
	MOVD	iv+56(FP), R4
	VMOVQ	$0x08090a0b0c0d0e0f, $0x0001020304050607, V23
	VLD1.P	64(R0), [V24.S4, V25.S4, V26.S4, V27.S4]
	VLD1	(R0), [V28.S4, V29.S4, V30.S4, V31.S4]
	VLD1	(R4), [PREV]
	SUBS	$128, R3
	BLT	tail

	PCALIGN	$16
loop8:
	VLD1.P	64(R2), [V8.B16, V9.B16, V10.B16, V11.B16]
	VLD1.P	64(R2), [V12.B16, V13.B16, V14.B16, V15.B16]
	VREV32	V8.B16, V0.B16
	VREV32	V9.B16, V1.B16
	VREV32	V10.B16, V2.B16
	VREV32	V11.B16, V3.B16
	VREV32	V12.B16, V4.B16
	VREV32	V13.B16, V5.B16
	VREV32	V14.B16, V6.B16
	VREV32	V15.B16, V7.B16
	SUBS	$128, R3
	ALL(ROUNDS8)
	VTBL	REVERSE, [V0.B16], V0.B16
	VTBL	REVERSE, [V1.B16], V1.B16
	VTBL	REVERSE, [V2.B16], V2.B16
	VTBL	REVERSE, [V3.B16], V3.B16
	VTBL	REVERSE, [V4.B16], V4.B16
	VTBL	REVERSE, [V5.B16], V5.B16
	VTBL	REVERSE, [V6.B16], V6.B16
	VTBL	REVERSE, [V7.B16], V7.B16
	VEOR	PREV, V0.B16, V0.B16
	VEOR	V8.B16, V1.B16, V1.B16
	VEOR	V9.B16, V2.B16, V2.B16
	VEOR	V10.B16, V3.B16, V3.B16
	VEOR	V11.B16, V4.B16, V4.B16
	VEOR	V12.B16, V5.B16, V5.B16
	VEOR	V13.B16, V6.B16, V6.B16
	VEOR	V14.B16, V7.B16, V7.B16
	VMOV	V15.B16, PREV
	FMOVQ	F0, (R1)
	FMOVQ	F1, 16(R1)
	FMOVQ	F2, 32(R1)
	FMOVQ	F3, 48(R1)
	FMOVQ	F4, 64(R1)
	FMOVQ	F5, 80(R1)
	FMOVQ	F6, 96(R1)
	FMOVQ	F7, 112(R1)
	ADD	$128, R1
	BGE	loop8

tail:
	// R3 = bytes left - 128, its low bits are those of the bytes left
	TBZ	$6, R3, tail2
	VLD1.P	64(R2), [V8.B16, V9.B16, V10.B16, V11.B16]
	VREV32	V8.B16, V0.B16
	VREV32	V9.B16, V1.B16
	VREV32	V10.B16, V2.B16
	VREV32	V11.B16, V3.B16
	ALL(ROUNDS4)
	VTBL	REVERSE, [V0.B16], V0.B16
	VTBL	REVERSE, [V1.B16], V1.B16
	VTBL	REVERSE, [V2.B16], V2.B16
	VTBL	REVERSE, [V3.B16], V3.B16
	VEOR	PREV, V0.B16, V0.B16
	VEOR	V8.B16, V1.B16, V1.B16
	VEOR	V9.B16, V2.B16, V2.B16
	VEOR	V10.B16, V3.B16, V3.B16
	VMOV	V11.B16, PREV
	VST1.P	[V0.B16, V1.B16, V2.B16, V3.B16], 64(R1)

tail2:
	TBZ	$5, R3, tail1
	VLD1.P	32(R2), [V8.B16, V9.B16]
	VREV32	V8.B16, V0.B16
	VREV32	V9.B16, V1.B16
	ALL(ROUNDS2)
	VTBL	REVERSE, [V0.B16], V0.B16
	VTBL	REVERSE, [V1.B16], V1.B16
	VEOR	PREV, V0.B16, V0.B16
	VEOR	V8.B16, V1.B16, V1.B16
	VMOV	V9.B16, PREV
	VST1.P	[V0.B16, V1.B16], 32(R1)

tail1:
	TBZ	$4, R3, done
	VLD1	(R2), [V8.B16]
	VREV32	V8.B16, V0.B16
	ALL(ROUNDS1)
	VTBL	REVERSE, [V0.B16], V0.B16
	VEOR	PREV, V0.B16, V0.B16
	VMOV	V8.B16, PREV
	VST1	[V0.B16], (R1)

done:
	VST1	[PREV], (R4)
	RET
