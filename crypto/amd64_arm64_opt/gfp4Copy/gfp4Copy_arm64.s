#include "textflag.h"

// func gfp4Copy(res, in *gfP4)
//
// General registers: the values come from the STPs of the field arithmetic and go to its
// LDPs, and store forwarding is fastest between accesses of the same kind.
TEXT ·gfp4Copy(SB), NOSPLIT|NOFRAME, $0-16
	MOVD	res+0(FP), R0
	MOVD	in+8(FP), R1
	LDP	0(R1), (R2, R3)
	LDP	16(R1), (R4, R5)
	LDP	32(R1), (R6, R7)
	LDP	48(R1), (R8, R9)
	STP	(R2, R3), 0(R0)
	STP	(R4, R5), 16(R0)
	STP	(R6, R7), 32(R0)
	STP	(R8, R9), 48(R0)
	LDP	64(R1), (R2, R3)
	LDP	80(R1), (R4, R5)
	LDP	96(R1), (R6, R7)
	LDP	112(R1), (R8, R9)
	STP	(R2, R3), 64(R0)
	STP	(R4, R5), 80(R0)
	STP	(R6, R7), 96(R0)
	STP	(R8, R9), 112(R0)
	RET
