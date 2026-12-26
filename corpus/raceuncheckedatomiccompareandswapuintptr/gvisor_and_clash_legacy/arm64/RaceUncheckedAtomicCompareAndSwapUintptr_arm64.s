#include "textflag.h"

// func RaceUncheckedAtomicCompareAndSwapUintptr(ptr *uint64, old, new uint64) bool
//
// The plain load decides the failing case without taking the cache line away from other
// cores. In the other case it has brought the line into the L1 cache, where CASAL is fast.
TEXT ·RaceUncheckedAtomicCompareAndSwapUintptr(SB), NOSPLIT|NOFRAME, $0-25
	MOVD	ptr+0(FP), R0
	MOVD	old+8(FP), R1
	MOVD	new+16(FP), R2
again:
	MOVD	(R0), R3
	CMP	R1, R3
	BNE	differs
	CASALD	R3, (R0), R2 // R3 = the value found
	CMP	R1, R3
	CSET	EQ, R3
	MOVB	R3, ret+24(FP)
	RET

differs:
	LDAR	(R0), R3 // a compare-and-swap that fails still is an ordered load
	CMP	R1, R3
	BEQ	again
	MOVB	ZR, ret+24(FP)
	RET
