#include "textflag.h"

// func compareAndSwapUint64(addr *uint64, old, new uint64) uint64
//
// Returns the value found. The plain load decides the failing case without taking the cache
// line away from other cores. In the other case it has brought the line into the L1 cache,
// where CASAL is fast.
TEXT ·compareAndSwapUint64(SB), NOSPLIT|NOFRAME, $0-32
	MOVD	addr+0(FP), R0
	MOVD	old+8(FP), R1
	MOVD	new+16(FP), R2
again:
	MOVD	(R0), R3
	CMP	R1, R3
	BNE	differs
	CASALD	R3, (R0), R2
	MOVD	R3, ret+24(FP)
	RET

differs:
	LDAR	(R0), R3 // a compare-and-swap that fails still is an ordered load
	CMP	R1, R3
	BEQ	again
	MOVD	R3, ret+24(FP)
	RET
