#include "textflag.h"

// func And8(ptr *uint8, val uint8)
//
// Byte-sized exclusives are slower on the 920B than word-sized ones, so the change is made
// in the aligned word that contains the byte.
TEXT ·And8(SB), NOSPLIT|NOFRAME, $0-9
	MOVD	ptr+0(FP), R0
	MOVBU	val+8(FP), R1
	ORR	$0xffffff00, R1 // other bytes stay
	AND	$3, R0, R2
	LSL	$3, R2
	NEG	R2, R2
	RORW	R2, R1, R1 // to the place of the byte, little endian
	BIC	$3, R0
again:
	LDAXRW	(R0), R3
	ANDW	R1, R3
	STLXRW	R3, (R0), R4
	CBNZ	R4, again
	RET
