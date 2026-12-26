//go:build arm64

#include "textflag.h"

// h:l += x*y, 128 bits; y is overwritten
#define mla(x, y, l, h, t) \
	MUL	x, y, t          \
	UMULH	x, y, y          \
	ADDS	t, l             \
	ADC	y, h

// One column of a double row: d + x0*y1 + f0*n1 + x1*y0 + f1*n0 + carry with
// x0, x1, f0, f1 in R7-R10 and the carry (65 bits) in R17:R16. The low 63 bits
// stay in R23. The four products and the rest are below 2^128 together because
// all factors are below 2^63. y0, n0 and d are overwritten.
#define column(y1, n1, y0, n0, d) \
	MUL	R7, y1, R23      \
	UMULH	R7, y1, R24      \
	MUL	R9, n1, R25      \
	UMULH	R9, n1, R3       \
	ADDS	R25, R23         \
	ADC	R3, R24          \
	MUL	R8, y0, R25      \
	UMULH	R8, y0, y0       \
	ADDS	R25, d           \
	ADC	ZR, y0           \
	mla(R10, n0, d, y0, R25) \
	ADDS	d, R23           \
	ADC	y0, R24          \
	ADDS	R16, R23         \
	ADC	R17, R24         \
	EXTR	$63, R23, R24, R16 \
	LSR	$63, R24, R17    \
	AND	$0x7fffffffffffffff, R23

// One limb of a single row: d + x0*y + f0*n + R16
#define limb(y, n, d) \
	MUL	R7, y, R23       \
	UMULH	R7, y, R24       \
	mla(R9, n, R23, R24, R25) \
	ADDS	d, R23           \
	ADC	ZR, R24          \
	ADDS	R16, R23         \
	ADC	ZR, R24          \
	EXTR	$63, R23, R24, R16 \
	AND	$0x7fffffffffffffff, R23

// One limb of a row for five limbs: d += x*y + f*n + carry with x in R1, f in
// R15 and the carry in R16. d takes the low 63 bits, R16 the rest.
#define limb5(y, n, d) \
	MUL	R1, y, R23       \
	UMULH	R1, y, R24       \
	MUL	R15, n, R25      \
	UMULH	R15, n, R26      \
	ADDS	d, R23           \
	ADC	ZR, R24          \
	ADDS	R25, R23         \
	ADC	R26, R24         \
	ADDS	R16, R23         \
	ADC	ZR, R24          \
	AND	$0x7fffffffffffffff, R23, d \
	EXTR	$63, R23, R24, R16

// A row for five limbs: d0-d4 += x*b + f*m with f chosen so that the low limb
// becomes zero. d1-d4 are the lowest limbs of the result, d0 the highest.
// R4 holds 2*m0inv, so R15 is 2*f without a mask and UMULH gives f*m[0] >> 63.
// The low 63 bits of f*m[0] cancel those of the sum; they carry 1 unless both
// are zero. This is the chain from one f to the next, all other columns wait less.
#define row5(d0, d1, d2, d3, d4) \
	MUL	R1, R5, R23      \
	UMULH	R1, R5, R24      \
	ADDS	d0, R23          \
	ADC	ZR, R24          \
	MUL	R4, R23, R15     \
	EXTR	$63, R23, R24, R16 \
	TST	$0x7fffffffffffffff, R23 \
	CINC	NE, R16, R16     \
	UMULH	R15, R10, R26    \
	LSR	$1, R15          \
	ADD	R26, R16         \
	limb5(R6, R11, d1)       \
	limb5(R7, R12, d2)       \
	limb5(R8, R13, d3)       \
	limb5(R9, R14, d4)       \
	ADD	R17, R16         \
	AND	$0x7fffffffffffffff, R16, d0 \
	LSR	$63, R16, R17

// func montgomeryLoop(d []uint, a []uint, b []uint, m []uint, m0inv uint) uint
//
// Two words of a at a time (columns of the product), for odd lengths the first
// word alone.
TEXT ·montgomeryLoop(SB), NOSPLIT, $0-112
	MOVD	d_base+0(FP), R0
	MOVD	d_len+8(FP), R5
	MOVD	a_base+24(FP), R1
	MOVD	b_base+48(FP), R2
	MOVD	m0inv+96(FP), R4
	CMP	$5, R5
	BEQ	five
	MOVD	ZR, R6          // overflow
	LSR	$1, R5, R15     // double rows
	TBZ	$0, R5, double

	// single row, the number of remaining limbs is even
	MOVD.P	8(R1), R7
	MOVD	(R2), R19
	MOVD	m_base+72(FP), R3
	MOVD	(R3), R21
	MOVD	(R0), R20
	MUL	R7, R19, R23
	UMULH	R7, R19, R24
	ADDS	R20, R23
	ADC	ZR, R24
	MUL	R4, R23, R9
	AND	$0x7fffffffffffffff, R9
	mla(R9, R21, R23, R24, R25)
	EXTR	$63, R23, R24, R16
	ADD	$8, R2, R11
	ADD	$8, R3, R12
	MOVD	R0, R13         // limb i goes to i-1
	CBZ	R15, single1
	MOVD	R15, R14

single2:
	LDP.P	16(R11), (R19, R20)
	LDP.P	16(R12), (R21, R22)
	MOVD	8(R13), R26
	limb(R19, R21, R26)
	MOVD	16(R13), R26
	MOVD	R23, (R13)
	limb(R20, R22, R26)
	MOVD	R23, 8(R13)
	ADD	$16, R13
	SUB	$1, R14
	CBNZ	R14, single2

single1:
	AND	$0x7fffffffffffffff, R16, R23
	LSR	$63, R16, R6
	MOVD	R23, (R13)
	CBZ	R15, done

double:
	// columns 0 and 1 choose f0 and f1 so that their low 63 bits become zero
	LDP.P	16(R1), (R7, R8)
	LDP	(R2), (R19, R20)
	MOVD	m_base+72(FP), R3
	LDP	(R3), (R21, R22)
	LDP	(R0), (R16, R17)
	MUL	R7, R19, R23
	UMULH	R7, R19, R24
	ADDS	R16, R23
	ADC	ZR, R24
	MUL	R4, R23, R9
	AND	$0x7fffffffffffffff, R9
	MUL	R9, R21, R25
	UMULH	R9, R21, R26
	ADDS	R25, R23
	ADC	R26, R24
	EXTR	$63, R23, R24, R16

	MUL	R7, R20, R23
	UMULH	R7, R20, R24
	mla(R8, R19, R23, R24, R25)
	MUL	R9, R22, R25
	UMULH	R9, R22, R26
	ADDS	R25, R23
	ADC	R26, R24
	ADDS	R17, R23
	ADC	ZR, R24
	ADDS	R16, R23
	ADC	ZR, R24
	MUL	R4, R23, R10
	AND	$0x7fffffffffffffff, R10
	mla(R10, R21, R23, R24, R25)
	EXTR	$63, R23, R24, R16
	LSR	$63, R24, R17

	ADD	$16, R2, R11
	ADD	$16, R3, R12
	MOVD	R0, R13         // column i goes to i-2
	SUB	$2, R5, R14
	TBZ	$0, R5, even
	MOVD.P	8(R11), R19
	MOVD.P	8(R12), R21
	MOVD	16(R13), R26
	column(R19, R21, R20, R22, R26)
	MOVD	R19, R20
	MOVD	R21, R22
	MOVD.P	R23, 8(R13)

even:
	LSR	$1, R14
	CBZ	R14, top

loop:
	MOVD	0(R11), R19
	MOVD	0(R12), R21
	MOVD	16(R13), R26
	column(R19, R21, R20, R22, R26)
	MOVD	8(R11), R20
	MOVD	8(R12), R22
	MOVD	24(R13), R26
	MOVD	R23, 0(R13)
	column(R20, R22, R19, R21, R26)
	MOVD	R23, 8(R13)
	ADD	$16, R11
	ADD	$16, R12
	ADD	$16, R13
	SUB	$1, R14
	CBNZ	R14, loop

top:
	// column n holds only two products and the overflow so far
	MUL	R8, R20, R23
	UMULH	R8, R20, R24
	mla(R10, R22, R23, R24, R25)
	ADDS	R6, R23
	ADC	ZR, R24
	ADDS	R16, R23
	ADC	R17, R24
	EXTR	$63, R23, R24, R16
	AND	$0x7fffffffffffffff, R23
	AND	$0x7fffffffffffffff, R16, R24
	LSR	$63, R16, R6
	STP	(R23, R24), (R13)
	SUB	$1, R15
	CBNZ	R15, double

done:
	MOVD	R6, ret+104(FP)
	RET

	// Five limbs (P-256): one word of a at a time with d, b and m in registers.
	// The next f is ready sooner than with double rows, which decides here.
five:
	LSL	$1, R4
	MOVD	m_base+72(FP), R3
	LDP	(R2), (R5, R6)
	LDP	16(R2), (R7, R8)
	MOVD	32(R2), R9
	LDP	(R3), (R10, R11)
	LDP	16(R3), (R12, R13)
	MOVD	32(R3), R14
	LDP	(R0), (R19, R20)
	LDP	16(R0), (R21, R22)
	MOVD	32(R0), R3
	MOVD	R1, R2
	MOVD	ZR, R17
	MOVD	(R2), R1
	row5(R19, R20, R21, R22, R3)
	MOVD	8(R2), R1
	row5(R20, R21, R22, R3, R19)
	MOVD	16(R2), R1
	row5(R21, R22, R3, R19, R20)
	MOVD	24(R2), R1
	row5(R22, R3, R19, R20, R21)
	MOVD	32(R2), R1
	row5(R3, R19, R20, R21, R22)
	STP	(R19, R20), (R0)
	STP	(R21, R22), 16(R0)
	MOVD	R3, 32(R0)
	MOVD	R17, ret+104(FP)
	RET
