#include "textflag.h"

// func scrubRegisters(sve, invert bool, first, step uint64)
// Vector n gets first + (n+1)*step in every 64-bit lane, the general registers
// first + 32*step + 8k + 1. Predicates are set to
// three active bytes, or to all bytes if invert is set. For the inverted junk the
// caller passes ^first and -step.
TEXT ·scrubRegisters(SB), NOSPLIT, $0-24
	MOVBU	sve+0(FP), R3
	MOVBU	invert+1(FP), R4
	MOVD	first+8(FP), R0
	MOVD	step+16(FP), R1
	CBNZ	R3, scalable
	ADD	R1, R0
	VDUP	R0, V0.D2
	ADD	R1, R0
	VDUP	R0, V1.D2
	ADD	R1, R0
	VDUP	R0, V2.D2
	ADD	R1, R0
	VDUP	R0, V3.D2
	ADD	R1, R0
	VDUP	R0, V4.D2
	ADD	R1, R0
	VDUP	R0, V5.D2
	ADD	R1, R0
	VDUP	R0, V6.D2
	ADD	R1, R0
	VDUP	R0, V7.D2
	ADD	R1, R0
	VDUP	R0, V8.D2
	ADD	R1, R0
	VDUP	R0, V9.D2
	ADD	R1, R0
	VDUP	R0, V10.D2
	ADD	R1, R0
	VDUP	R0, V11.D2
	ADD	R1, R0
	VDUP	R0, V12.D2
	ADD	R1, R0
	VDUP	R0, V13.D2
	ADD	R1, R0
	VDUP	R0, V14.D2
	ADD	R1, R0
	VDUP	R0, V15.D2
	ADD	R1, R0
	VDUP	R0, V16.D2
	ADD	R1, R0
	VDUP	R0, V17.D2
	ADD	R1, R0
	VDUP	R0, V18.D2
	ADD	R1, R0
	VDUP	R0, V19.D2
	ADD	R1, R0
	VDUP	R0, V20.D2
	ADD	R1, R0
	VDUP	R0, V21.D2
	ADD	R1, R0
	VDUP	R0, V22.D2
	ADD	R1, R0
	VDUP	R0, V23.D2
	ADD	R1, R0
	VDUP	R0, V24.D2
	ADD	R1, R0
	VDUP	R0, V25.D2
	ADD	R1, R0
	VDUP	R0, V26.D2
	ADD	R1, R0
	VDUP	R0, V27.D2
	ADD	R1, R0
	VDUP	R0, V28.D2
	ADD	R1, R0
	VDUP	R0, V29.D2
	ADD	R1, R0
	VDUP	R0, V30.D2
	ADD	R1, R0
	VDUP	R0, V31.D2
	B	general
scalable:
	ADD	R1, R0
	WORD	$0x05e03800 // mov z0.d, x0
	ADD	R1, R0
	WORD	$0x05e03801 // mov z1.d, x0
	ADD	R1, R0
	WORD	$0x05e03802 // mov z2.d, x0
	ADD	R1, R0
	WORD	$0x05e03803 // mov z3.d, x0
	ADD	R1, R0
	WORD	$0x05e03804 // mov z4.d, x0
	ADD	R1, R0
	WORD	$0x05e03805 // mov z5.d, x0
	ADD	R1, R0
	WORD	$0x05e03806 // mov z6.d, x0
	ADD	R1, R0
	WORD	$0x05e03807 // mov z7.d, x0
	ADD	R1, R0
	WORD	$0x05e03808 // mov z8.d, x0
	ADD	R1, R0
	WORD	$0x05e03809 // mov z9.d, x0
	ADD	R1, R0
	WORD	$0x05e0380a // mov z10.d, x0
	ADD	R1, R0
	WORD	$0x05e0380b // mov z11.d, x0
	ADD	R1, R0
	WORD	$0x05e0380c // mov z12.d, x0
	ADD	R1, R0
	WORD	$0x05e0380d // mov z13.d, x0
	ADD	R1, R0
	WORD	$0x05e0380e // mov z14.d, x0
	ADD	R1, R0
	WORD	$0x05e0380f // mov z15.d, x0
	ADD	R1, R0
	WORD	$0x05e03810 // mov z16.d, x0
	ADD	R1, R0
	WORD	$0x05e03811 // mov z17.d, x0
	ADD	R1, R0
	WORD	$0x05e03812 // mov z18.d, x0
	ADD	R1, R0
	WORD	$0x05e03813 // mov z19.d, x0
	ADD	R1, R0
	WORD	$0x05e03814 // mov z20.d, x0
	ADD	R1, R0
	WORD	$0x05e03815 // mov z21.d, x0
	ADD	R1, R0
	WORD	$0x05e03816 // mov z22.d, x0
	ADD	R1, R0
	WORD	$0x05e03817 // mov z23.d, x0
	ADD	R1, R0
	WORD	$0x05e03818 // mov z24.d, x0
	ADD	R1, R0
	WORD	$0x05e03819 // mov z25.d, x0
	ADD	R1, R0
	WORD	$0x05e0381a // mov z26.d, x0
	ADD	R1, R0
	WORD	$0x05e0381b // mov z27.d, x0
	ADD	R1, R0
	WORD	$0x05e0381c // mov z28.d, x0
	ADD	R1, R0
	WORD	$0x05e0381d // mov z29.d, x0
	ADD	R1, R0
	WORD	$0x05e0381e // mov z30.d, x0
	ADD	R1, R0
	WORD	$0x05e0381f // mov z31.d, x0
	WORD	$0x2518e060 // ptrue p0.b, vl3
	WORD	$0x2518e061 // ptrue p1.b, vl3
	WORD	$0x2518e062 // ptrue p2.b, vl3
	WORD	$0x2518e063 // ptrue p3.b, vl3
	WORD	$0x2518e064 // ptrue p4.b, vl3
	WORD	$0x2518e065 // ptrue p5.b, vl3
	WORD	$0x2518e066 // ptrue p6.b, vl3
	WORD	$0x2518e067 // ptrue p7.b, vl3
	WORD	$0x2518e068 // ptrue p8.b, vl3
	WORD	$0x2518e069 // ptrue p9.b, vl3
	WORD	$0x2518e06a // ptrue p10.b, vl3
	WORD	$0x2518e06b // ptrue p11.b, vl3
	WORD	$0x2518e06c // ptrue p12.b, vl3
	WORD	$0x2518e06d // ptrue p13.b, vl3
	WORD	$0x2518e06e // ptrue p14.b, vl3
	WORD	$0x2518e06f // ptrue p15.b, vl3
	CBZ	R4, general
	WORD	$0x2518e3e0 // ptrue p0.b
	WORD	$0x2518e3e1 // ptrue p1.b
	WORD	$0x2518e3e2 // ptrue p2.b
	WORD	$0x2518e3e3 // ptrue p3.b
	WORD	$0x2518e3e4 // ptrue p4.b
	WORD	$0x2518e3e5 // ptrue p5.b
	WORD	$0x2518e3e6 // ptrue p6.b
	WORD	$0x2518e3e7 // ptrue p7.b
	WORD	$0x2518e3e8 // ptrue p8.b
	WORD	$0x2518e3e9 // ptrue p9.b
	WORD	$0x2518e3ea // ptrue p10.b
	WORD	$0x2518e3eb // ptrue p11.b
	WORD	$0x2518e3ec // ptrue p12.b
	WORD	$0x2518e3ed // ptrue p13.b
	WORD	$0x2518e3ee // ptrue p14.b
	WORD	$0x2518e3ef // ptrue p15.b
general:
	ADD	$9, R0, R1
	ADD	$17, R0, R2
	ADD	$25, R0, R3
	ADD	$41, R0, R5
	ADD	$49, R0, R6
	ADD	$57, R0, R7
	ADD	$65, R0, R8
	ADD	$73, R0, R9
	ADD	$81, R0, R10
	ADD	$89, R0, R11
	ADD	$97, R0, R12
	ADD	$105, R0, R13
	ADD	$113, R0, R14
	ADD	$121, R0, R15
	ADD	$129, R0, R16
	ADD	$137, R0, R17
	ADD	$153, R0, R19
	ADD	$161, R0, R20
	ADD	$169, R0, R21
	ADD	$177, R0, R22
	ADD	$185, R0, R23
	ADD	$193, R0, R24
	ADD	$201, R0, R25
	ADD	$209, R0, R26
	ADD	$33, R0, R4
	RET

// func clearRegisters(sve bool)
// Clearing a vector register also clears its SVE part.
TEXT ·clearRegisters(SB), NOSPLIT, $0-1
	MOVBU	sve+0(FP), R0
	VEOR	V0.B16, V0.B16, V0.B16
	VEOR	V1.B16, V1.B16, V1.B16
	VEOR	V2.B16, V2.B16, V2.B16
	VEOR	V3.B16, V3.B16, V3.B16
	VEOR	V4.B16, V4.B16, V4.B16
	VEOR	V5.B16, V5.B16, V5.B16
	VEOR	V6.B16, V6.B16, V6.B16
	VEOR	V7.B16, V7.B16, V7.B16
	VEOR	V8.B16, V8.B16, V8.B16
	VEOR	V9.B16, V9.B16, V9.B16
	VEOR	V10.B16, V10.B16, V10.B16
	VEOR	V11.B16, V11.B16, V11.B16
	VEOR	V12.B16, V12.B16, V12.B16
	VEOR	V13.B16, V13.B16, V13.B16
	VEOR	V14.B16, V14.B16, V14.B16
	VEOR	V15.B16, V15.B16, V15.B16
	VEOR	V16.B16, V16.B16, V16.B16
	VEOR	V17.B16, V17.B16, V17.B16
	VEOR	V18.B16, V18.B16, V18.B16
	VEOR	V19.B16, V19.B16, V19.B16
	VEOR	V20.B16, V20.B16, V20.B16
	VEOR	V21.B16, V21.B16, V21.B16
	VEOR	V22.B16, V22.B16, V22.B16
	VEOR	V23.B16, V23.B16, V23.B16
	VEOR	V24.B16, V24.B16, V24.B16
	VEOR	V25.B16, V25.B16, V25.B16
	VEOR	V26.B16, V26.B16, V26.B16
	VEOR	V27.B16, V27.B16, V27.B16
	VEOR	V28.B16, V28.B16, V28.B16
	VEOR	V29.B16, V29.B16, V29.B16
	VEOR	V30.B16, V30.B16, V30.B16
	VEOR	V31.B16, V31.B16, V31.B16
	CBZ	R0, general
	WORD	$0x2518e400 // pfalse p0.b
	WORD	$0x2518e401 // pfalse p1.b
	WORD	$0x2518e402 // pfalse p2.b
	WORD	$0x2518e403 // pfalse p3.b
	WORD	$0x2518e404 // pfalse p4.b
	WORD	$0x2518e405 // pfalse p5.b
	WORD	$0x2518e406 // pfalse p6.b
	WORD	$0x2518e407 // pfalse p7.b
	WORD	$0x2518e408 // pfalse p8.b
	WORD	$0x2518e409 // pfalse p9.b
	WORD	$0x2518e40a // pfalse p10.b
	WORD	$0x2518e40b // pfalse p11.b
	WORD	$0x2518e40c // pfalse p12.b
	WORD	$0x2518e40d // pfalse p13.b
	WORD	$0x2518e40e // pfalse p14.b
	WORD	$0x2518e40f // pfalse p15.b
general:
	MOVD	ZR, R0
	MOVD	ZR, R1
	MOVD	ZR, R2
	MOVD	ZR, R3
	MOVD	ZR, R4
	MOVD	ZR, R5
	MOVD	ZR, R6
	MOVD	ZR, R7
	MOVD	ZR, R8
	MOVD	ZR, R9
	MOVD	ZR, R10
	MOVD	ZR, R11
	MOVD	ZR, R12
	MOVD	ZR, R13
	MOVD	ZR, R14
	MOVD	ZR, R15
	MOVD	ZR, R16
	MOVD	ZR, R17
	MOVD	ZR, R19
	MOVD	ZR, R20
	MOVD	ZR, R21
	MOVD	ZR, R22
	MOVD	ZR, R23
	MOVD	ZR, R24
	MOVD	ZR, R25
	MOVD	ZR, R26
	RET
