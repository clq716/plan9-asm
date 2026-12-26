#include "textflag.h"

// func memclrNoHeapPointers(ptr unsafe.Pointer, n uintptr)
//
// VL is the size of an SVE vector, 32 bytes on Kunpeng 920B.
//   n <= VL    one predicated store: no branches on the length, no loop over bytes
//   n <= 4*VL  one or two vectors from each end, they may overlap
//   longer     whole cache lines in ascending order between the two ends. Four
//              stores to one line are merged, so memory that is not in the
//              caches is overwritten without reading it first.
// DC ZVA is twice as fast as long as the lines are in the L2 cache, but 2.7
// times slower for all other memory, slower than the original loop.
//
// An aligned 8-byte word is always cleared by one access, as the garbage
// collector requires.
TEXT ·memclrNoHeapPointers(SB), NOSPLIT|NOFRAME, $0-16
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1
	VEOR	V0.B16, V0.B16, V0.B16
	WORD $0x25211fe0 // whilelo p0.b, xzr, x1
	BLO	over1		// b.last: the last element is active, n >= VL
	WORD $0xe400e000 // st1b {z0.b}, p0, [x0]
	RET

over1:	// p0 is all true from here on
	WORD $0x04bf5023 // rdvl x3, #1
	ADD	R0, R1, R5
	WORD $0xeb03043f // cmp x1, x3, lsl #1
	BHI	over2
	WORD $0xe5e0e000 // st1d {z0.d}, p0, [x0]
	WORD $0xe5efe0a0 // st1d {z0.d}, p0, [x5, #-1, mul vl]
	RET

over2:
	WORD $0xeb03083f // cmp x1, x3, lsl #2
	BHI	long
	WORD $0xe5e0e000 // st1d {z0.d}, p0, [x0]
	WORD $0xe5e1e000 // st1d {z0.d}, p0, [x0, #1, mul vl]
	WORD $0xe5eee0a0 // st1d {z0.d}, p0, [x5, #-2, mul vl]
	WORD $0xe5efe0a0 // st1d {z0.d}, p0, [x5, #-1, mul vl]
	RET

long:
	STP	(ZR, ZR), (R0)
	STP	(ZR, ZR), 16(R0)
	STP	(ZR, ZR), 32(R0)
	STP	(ZR, ZR), 48(R0)
	AND	$~63, R0, R2
	ADD	$64, R2, R2
	SUB	$64, R5, R6
	CMP	R6, R2
	BHS	tail		// only with vectors of 128 bits
	PCALIGN	$64

loop:
	STP	(ZR, ZR), (R2)
	STP	(ZR, ZR), 16(R2)
	STP	(ZR, ZR), 32(R2)
	STP	(ZR, ZR), 48(R2)
	ADD	$64, R2, R2
	CMP	R6, R2
	BLO	loop

tail:
	STP	(ZR, ZR), -64(R5)
	STP	(ZR, ZR), -48(R5)
	STP	(ZR, ZR), -32(R5)
	STP	(ZR, ZR), -16(R5)
	RET
