#include "textflag.h"

// func compareAndSwapUint32(addr *uint32, old, new uint32) uint32
//
// Returns the value found. The plain load decides the failing case without taking the cache
// line away from other cores. In the other case it has brought the line into the L1 cache,
// where CASAL is fast.
TEXT ·compareAndSwapUint32(SB), NOSPLIT|NOFRAME, $0-20
	MOVD	addr+0(FP), R0
	MOVWU	old+8(FP), R1
	MOVWU	new+12(FP), R2
again:
	MOVWU	(R0), R3
	CMPW	R1, R3
	BNE	differs
	CASALW	R3, (R0), R2
	MOVW	R3, ret+16(FP)
	RET

differs:
	LDARW	(R0), R3 // a compare-and-swap that fails still is an ordered load
	CMPW	R1, R3
	BEQ	again
	MOVW	R3, ret+16(FP)
	RET
