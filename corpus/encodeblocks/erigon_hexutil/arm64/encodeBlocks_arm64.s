#include "textflag.h"

DATA digits<>+0(SB)/8, $"01234567"
DATA digits<>+8(SB)/8, $"89abcdef"
GLOBL digits<>(SB), RODATA|NOPTR, $16

// func encodeBlocks(dst, src *byte, blocks int)
//
// Hexadecimal digits of blocks of 16 bytes. ST2 puts the digits of the upper and
// the lower halves of the bytes in turn, for the price of a store of two registers,
// so a block needs four operations and no ZIP.
//
// The end takes the next and the last block, which are the same one if only one is
// left: the only branch that depends on the length is that of the loop. All loads
// come before the stores, so src may be the second half of dst.
//
// The frame is not used. It keeps the stack check, the place where a goroutine can
// be stopped between two calls (see the original version).
TEXT ·encodeBlocks(SB), 0, $128-24
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	blocks+16(FP), R2
	MOVD	$digits<>(SB), R3
	FMOVQ	(R3), F30
	VMOVI	$15, V31.B16
	ADD	R2<<4, R1, R3
	ADD	R2<<5, R0, R4
	SUB	$32, R4	// the output of the last block
	SUBS	$2, R2
	BLS	last
	PCALIGN	$32

loop:	// two blocks while more than two are left
	FMOVQ	16(R1), F1
	FMOVQ.P	32(R1), F0
	VUSHR	$4, V0.B16, V4.B16
	VUSHR	$4, V1.B16, V6.B16
	VAND	V31.B16, V0.B16, V5.B16
	VAND	V31.B16, V1.B16, V7.B16
	VTBL	V4.B16, [V30.B16], V4.B16
	VTBL	V6.B16, [V30.B16], V6.B16
	VTBL	V5.B16, [V30.B16], V5.B16
	VTBL	V7.B16, [V30.B16], V7.B16
	VST2.P	[V4.B16, V5.B16], 32(R0)
	VST2.P	[V6.B16, V7.B16], 32(R0)
	SUBS	$2, R2
	BHI	loop

last:
	FMOVQ	(R1), F0
	FMOVQ	-16(R3), F1
	VUSHR	$4, V0.B16, V4.B16
	VUSHR	$4, V1.B16, V6.B16
	VAND	V31.B16, V0.B16, V5.B16
	VAND	V31.B16, V1.B16, V7.B16
	VTBL	V4.B16, [V30.B16], V4.B16
	VTBL	V6.B16, [V30.B16], V6.B16
	VTBL	V5.B16, [V30.B16], V5.B16
	VTBL	V7.B16, [V30.B16], V7.B16
	VST2	[V4.B16, V5.B16], (R0)
	VST2	[V6.B16, V7.B16], (R4)
	RET
