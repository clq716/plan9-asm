#include "textflag.h"

// func loadUint128_(addr *unsafe.Pointer) (pp unsafe.Pointer, uu uint64)
//
// Since ARMv8.4 (LSE2, "uscat") an aligned LDP reads its 16 bytes in one access, so no
// exclusive load is needed: LDAXP takes the cache line away from the other readers. The
// first LDAR keeps the pair behind earlier store-releases, as LDAXP does. The last two keep
// later accesses behind the pair: each reads the same or a newer value of its half. A
// DMB ISHLD would do the same but takes 12 cycles longer.
TEXT ·loadUint128_(SB), NOSPLIT|NOFRAME, $0-24
	MOVD	addr+0(FP), R0
	LDAR	(R0), R1
	LDP	(R0), (R1, R2)
	ADD	$8, R0, R4
	LDAR	(R0), R3
	LDAR	(R4), R3
	MOVD	R1, pp+8(FP)
	MOVD	R2, uu+16(FP)
	RET
