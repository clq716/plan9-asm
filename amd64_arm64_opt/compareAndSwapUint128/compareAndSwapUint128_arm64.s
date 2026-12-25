#include "textflag.h"

// func compareAndSwapUint128(addr *uint128, old1, old2, new1, new2 uint64) (swapped bool)
//
// The plain 16-byte load (one access since ARMv8.4 LSE2) decides the failing case without
// taking the cache line away from other cores. CASPAL has acquire and release semantics,
// like LOCK CMPXCHG16B; the assembler only knows the relaxed CASPD.
TEXT ·compareAndSwapUint128(SB), NOSPLIT|NOFRAME, $0-41
	MOVD	addr+0(FP), R0
	MOVD	old1+8(FP), R2
	MOVD	old2+16(FP), R3
	MOVD	new1+24(FP), R4
	MOVD	new2+32(FP), R5
again:
	LDP	(R0), (R6, R7)
	CMP	R2, R6
	CCMP	EQ, R3, R7, $0
	BNE	differs
	WORD	$0x4866fc04 // caspal x6, x7, x4, x5, [x0]
	CMP	R2, R6
	CCMP	EQ, R3, R7, $0
	CSET	EQ, R6
	MOVB	R6, swapped+40(FP)
	RET

differs: // a compare-and-swap that fails still is an ordered load, see loadUint128
	LDAR	(R0), R6
	LDP	(R0), (R6, R7)
	ADD	$8, R0, R1
	LDAR	(R0), R8
	LDAR	(R1), R8
	CMP	R2, R6
	CCMP	EQ, R3, R7, $0
	BEQ	again
	MOVB	ZR, swapped+40(FP)
	RET
