#include "textflag.h"

// The value of the digit x is nibble[|x - 71|] + |x - 55|: the 22 digits have 22
// different indexes below 32. For all other characters the sum is above 15. The
// entries that no digit uses are 100, and TBL gives 0 for an index above 31.
DATA nibble<>+0(SB)/8, $0x6400000000000064
DATA nibble<>+8(SB)/8, $0x0707646464646464
DATA nibble<>+16(SB)/8, $0xf9fbfdff01030507
DATA nibble<>+24(SB)/8, $0xe0e0e0e0e0e06464
GLOBL nibble<>(SB), RODATA|NOPTR, $32

// func decodeBlocks(dst, src *byte, blocks int) (chars int)
//
// Bytes of blocks of 32 hexadecimal digits. It stops in front of the first block
// with another character, writes nothing for it and returns the number of
// characters before it.
//
// UABD, TBL and UABA give both the value of 16 characters and the answer whether
// they are digits, and one branch tests up to four blocks. The end takes the next
// and the last block, which are the same one if only one is left. All loads come
// before the stores, so dst and src may be the same.
//
// The frame is not used. It keeps the stack check, the place where a goroutine can
// be stopped between two calls (see the original version).
//
// R0 dst, R1 src, R2 blocks left, less 2, R3 last block, R4 end of dst, R5 result,
// R6 start of src, V28 71, V29 55, V30 and V31 the table
TEXT ·decodeBlocks(SB), 0, $128-32
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	blocks+16(FP), R2
	MOVD	$nibble<>(SB), R3
	FLDPQ	(R3), (F30, F31)
	VMOVI	$71, V28.B16
	VMOVI	$55, V29.B16
	ADD	R2<<5, R1, R3
	SUB	$32, R3
	ADD	R2<<4, R0, R4
	LSL	$5, R2, R5
	MOVD	R1, R6
	SUBS	$2, R2
	BLS	last
	SUBS	$2, R2
	BLS	small
	PCALIGN	$32

loop4:	// four blocks while more than four are left
	FMOVQ	(R1), F8
	FMOVQ	16(R1), F9
	FMOVQ	32(R1), F10
	FMOVQ	48(R1), F11
	FMOVQ	64(R1), F12
	FMOVQ	80(R1), F13
	FMOVQ	96(R1), F14
	FMOVQ	112(R1), F15
	VUZP1	V9.B16, V8.B16, V0.B16	// first digits of the bytes
	VUZP2	V9.B16, V8.B16, V1.B16	// second digits
	VUZP1	V11.B16, V10.B16, V2.B16
	VUZP2	V11.B16, V10.B16, V3.B16
	VUZP1	V13.B16, V12.B16, V20.B16
	VUZP2	V13.B16, V12.B16, V21.B16
	VUZP1	V15.B16, V14.B16, V22.B16
	VUZP2	V15.B16, V14.B16, V23.B16
	WORD $0x6e3c7404 // uabd v4.16b, v0.16b, v28.16b
	WORD $0x6e3c7425 // uabd v5.16b, v1.16b, v28.16b
	WORD $0x6e3c7446 // uabd v6.16b, v2.16b, v28.16b
	WORD $0x6e3c7467 // uabd v7.16b, v3.16b, v28.16b
	WORD $0x6e3c7698 // uabd v24.16b, v20.16b, v28.16b
	WORD $0x6e3c76b9 // uabd v25.16b, v21.16b, v28.16b
	WORD $0x6e3c76da // uabd v26.16b, v22.16b, v28.16b
	WORD $0x6e3c76fb // uabd v27.16b, v23.16b, v28.16b
	WORD $0x4e0423c4 // tbl v4.16b, {v30.16b, v31.16b}, v4.16b
	WORD $0x4e0523c5 // tbl v5.16b, {v30.16b, v31.16b}, v5.16b
	WORD $0x4e0623c6 // tbl v6.16b, {v30.16b, v31.16b}, v6.16b
	WORD $0x4e0723c7 // tbl v7.16b, {v30.16b, v31.16b}, v7.16b
	WORD $0x4e1823d8 // tbl v24.16b, {v30.16b, v31.16b}, v24.16b
	WORD $0x4e1923d9 // tbl v25.16b, {v30.16b, v31.16b}, v25.16b
	WORD $0x4e1a23da // tbl v26.16b, {v30.16b, v31.16b}, v26.16b
	WORD $0x4e1b23db // tbl v27.16b, {v30.16b, v31.16b}, v27.16b
	WORD $0x6e3d7c04 // uaba v4.16b, v0.16b, v29.16b
	WORD $0x6e3d7c25 // uaba v5.16b, v1.16b, v29.16b
	WORD $0x6e3d7c46 // uaba v6.16b, v2.16b, v29.16b
	WORD $0x6e3d7c67 // uaba v7.16b, v3.16b, v29.16b
	WORD $0x6e3d7e98 // uaba v24.16b, v20.16b, v29.16b
	WORD $0x6e3d7eb9 // uaba v25.16b, v21.16b, v29.16b
	WORD $0x6e3d7eda // uaba v26.16b, v22.16b, v29.16b
	WORD $0x6e3d7efb // uaba v27.16b, v23.16b, v29.16b
	VUMAX	V5.B16, V4.B16, V16.B16
	VUMAX	V7.B16, V6.B16, V17.B16
	VUMAX	V25.B16, V24.B16, V18.B16
	VUMAX	V27.B16, V26.B16, V19.B16
	VUMAX	V17.B16, V16.B16, V16.B16
	VUMAX	V19.B16, V18.B16, V18.B16
	VUMAX	V18.B16, V16.B16, V16.B16
	WORD $0x6e30a610 // umaxp v16.16b, v16.16b, v16.16b
	FMOVD	F16, R7
	TST	$0xf0f0f0f0f0f0f0f0, R7
	BNE	small	// the loop for two blocks finds out which one
	VSLI	$4, V4.B16, V5.B16
	VSLI	$4, V6.B16, V7.B16
	VSLI	$4, V24.B16, V25.B16
	VSLI	$4, V26.B16, V27.B16
	FMOVQ	F5, (R0)
	FMOVQ	F7, 16(R0)
	FMOVQ	F25, 32(R0)
	FMOVQ	F27, 48(R0)
	ADD	$64, R0
	ADD	$128, R1
	SUBS	$4, R2
	BHI	loop4

small:
	ADDS	$2, R2
	BLE	last

loop:	// two blocks while more than two are left
	FMOVQ	(R1), F8
	FMOVQ	16(R1), F9
	FMOVQ	32(R1), F10
	FMOVQ	48(R1), F11
	VUZP1	V9.B16, V8.B16, V0.B16
	VUZP2	V9.B16, V8.B16, V1.B16
	VUZP1	V11.B16, V10.B16, V2.B16
	VUZP2	V11.B16, V10.B16, V3.B16
	WORD $0x6e3c7404 // uabd v4.16b, v0.16b, v28.16b
	WORD $0x6e3c7425 // uabd v5.16b, v1.16b, v28.16b
	WORD $0x6e3c7446 // uabd v6.16b, v2.16b, v28.16b
	WORD $0x6e3c7467 // uabd v7.16b, v3.16b, v28.16b
	WORD $0x4e0423c4 // tbl v4.16b, {v30.16b, v31.16b}, v4.16b
	WORD $0x4e0523c5 // tbl v5.16b, {v30.16b, v31.16b}, v5.16b
	WORD $0x4e0623c6 // tbl v6.16b, {v30.16b, v31.16b}, v6.16b
	WORD $0x4e0723c7 // tbl v7.16b, {v30.16b, v31.16b}, v7.16b
	WORD $0x6e3d7c04 // uaba v4.16b, v0.16b, v29.16b
	WORD $0x6e3d7c25 // uaba v5.16b, v1.16b, v29.16b
	WORD $0x6e3d7c46 // uaba v6.16b, v2.16b, v29.16b
	WORD $0x6e3d7c67 // uaba v7.16b, v3.16b, v29.16b
	VUMAX	V5.B16, V4.B16, V16.B16
	VUMAX	V7.B16, V6.B16, V17.B16
	VUMAX	V17.B16, V16.B16, V18.B16
	WORD $0x6e32a652 // umaxp v18.16b, v18.16b, v18.16b
	FMOVD	F18, R7
	TST	$0xf0f0f0f0f0f0f0f0, R7
	BNE	invalid
	VSLI	$4, V4.B16, V5.B16
	VSLI	$4, V6.B16, V7.B16
	FMOVQ	F7, 16(R0)
	FMOVQ.P	F5, 32(R0)
	ADD	$64, R1
	SUBS	$2, R2
	BHI	loop

last:	// LD2 separates the first and second digits, faster than UZP for a few blocks
	VLD2	(R1), [V0.B16, V1.B16]
	VLD2	(R3), [V2.B16, V3.B16]
	WORD $0x6e3c7404 // uabd v4.16b, v0.16b, v28.16b
	WORD $0x6e3c7425 // uabd v5.16b, v1.16b, v28.16b
	WORD $0x6e3c7446 // uabd v6.16b, v2.16b, v28.16b
	WORD $0x6e3c7467 // uabd v7.16b, v3.16b, v28.16b
	WORD $0x4e0423c4 // tbl v4.16b, {v30.16b, v31.16b}, v4.16b
	WORD $0x4e0523c5 // tbl v5.16b, {v30.16b, v31.16b}, v5.16b
	WORD $0x4e0623c6 // tbl v6.16b, {v30.16b, v31.16b}, v6.16b
	WORD $0x4e0723c7 // tbl v7.16b, {v30.16b, v31.16b}, v7.16b
	WORD $0x6e3d7c04 // uaba v4.16b, v0.16b, v29.16b
	WORD $0x6e3d7c25 // uaba v5.16b, v1.16b, v29.16b
	WORD $0x6e3d7c46 // uaba v6.16b, v2.16b, v29.16b
	WORD $0x6e3d7c67 // uaba v7.16b, v3.16b, v29.16b
	VUMAX	V5.B16, V4.B16, V16.B16
	VUMAX	V7.B16, V6.B16, V17.B16
	VUMAX	V17.B16, V16.B16, V18.B16
	WORD $0x6e32a652 // umaxp v18.16b, v18.16b, v18.16b
	FMOVD	F18, R7
	TST	$0xf0f0f0f0f0f0f0f0, R7
	BNE	invalid
	VSLI	$4, V4.B16, V5.B16
	VSLI	$4, V6.B16, V7.B16
	FMOVQ	F5, (R0)
	FMOVQ	F7, -16(R4)
	MOVD	R5, chars+24(FP)
	RET

invalid:	// one of two blocks is not valid: write the first one if it is not that
	WORD $0x6e30a610 // umaxp v16.16b, v16.16b, v16.16b
	SUB	R6, R1, R5
	FMOVD	F16, R7
	TST	$0xf0f0f0f0f0f0f0f0, R7
	BNE	done
	VSLI	$4, V4.B16, V5.B16
	FMOVQ	F5, (R0)
	ADD	$32, R5

done:
	MOVD	R5, chars+24(FP)
	RET
