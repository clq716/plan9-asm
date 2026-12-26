#include "textflag.h"

// func lastIndexByteTwo(s []byte, b1, b2 byte) int
//
// Returns the index of the last occurrence of b1 or b2 in s, or -1.
// Scans backward using ARM64 NEON.
TEXT ·lastIndexByteTwo(SB),NOSPLIT,$0-40
	MOVD	s_base+0(FP), R0
	MOVD	s_len+8(FP), R2
	MOVBU	b1+24(FP), R1
	MOVBU	b2+25(FP), R7
	MOVD	$ret+32(FP), R8

	CBZ	R2, lfail
	MOVD	R0, R11          // save base
	ADD	R0, R2, R12      // R12 = end = base + len
	MOVD	$0x40100401, R5
	VMOV	R1, V0.B16       // V0 = splat(b1)
	VMOV	R7, V7.B16       // V7 = splat(b2)
	VMOV	R5, V5.S4

	// Align: find the aligned block containing the last byte
	SUB	$1, R12, R3
	BIC	$0x1f, R3, R3    // R3 = start of aligned block containing last byte

	// --- Process tail block ---
	VLD1	(R3), [V1.B16, V2.B16]
	VCMEQ	V0.B16, V1.B16, V3.B16
	VCMEQ	V7.B16, V1.B16, V8.B16
	VORR	V8.B16, V3.B16, V3.B16
	VCMEQ	V0.B16, V2.B16, V4.B16
	VCMEQ	V7.B16, V2.B16, V9.B16
	VORR	V9.B16, V4.B16, V4.B16
	VAND	V5.B16, V3.B16, V3.B16
	VAND	V5.B16, V4.B16, V4.B16
	VADDP	V4.B16, V3.B16, V6.B16
	VADDP	V6.B16, V6.B16, V6.B16
	VMOV	V6.D[0], R6

	// Mask upper bits (bytes past end of slice)
	// tail_bytes = end - R3 (1..32)
	SUB	R3, R12, R10     // R10 = tail_bytes
	MOVD	$64, R4
	SUB	R10<<1, R4, R4   // R4 = 64 - 2*tail_bytes
	LSL	R4, R6, R6
	LSR	R4, R6, R6

	// Is this also the head block?
	CMP	R11, R3          // R3 - R11
	BLO	lmaskfirst       // R3 < base: head+tail in same block
	BEQ	ltailonly         // R3 == base: single aligned block

	// R3 > base: more blocks before this one
	CBNZ	R6, llast
	B	lbacksetup

ltailonly:
	// Single block, already masked upper bits
	CBNZ	R6, llast
	B	lfail

lmaskfirst:
	// Mask lower bits (bytes before start of slice)
	SUB	R3, R11, R4      // R4 = base - R3
	LSL	$1, R4, R4
	LSR	R4, R6, R6
	LSL	R4, R6, R6
	CBNZ	R6, llast
	B	lfail

lbacksetup:
	SUB	$0x20, R3

lbackloop:
	VLD1	(R3), [V1.B16, V2.B16]
	VCMEQ	V0.B16, V1.B16, V3.B16
	VCMEQ	V7.B16, V1.B16, V8.B16
	VORR	V8.B16, V3.B16, V3.B16
	VCMEQ	V0.B16, V2.B16, V4.B16
	VCMEQ	V7.B16, V2.B16, V9.B16
	VORR	V9.B16, V4.B16, V4.B16
	// Quick check: any match in this block?
	VORR	V4.B16, V3.B16, V6.B16
	VADDP	V6.D2, V6.D2, V6.D2
	VMOV	V6.D[0], R6

	// Is this a head block? (R3 < base)
	CMP	R11, R3
	BLO	lheadblock

	// Full block (R3 >= base)
	CBNZ	R6, lbackfound
	// More blocks?
	BEQ	lfail            // R3 == base, no more
	SUB	$0x20, R3
	B	lbackloop

lbackfound:
	// Build full syndrome
	VAND	V5.B16, V3.B16, V3.B16
	VAND	V5.B16, V4.B16, V4.B16
	VADDP	V4.B16, V3.B16, V6.B16
	VADDP	V6.B16, V6.B16, V6.B16
	VMOV	V6.D[0], R6
	B	llast

lheadblock:
	// R3 < base. Build full syndrome if quick check had a match.
	CBZ	R6, lfail
	VAND	V5.B16, V3.B16, V3.B16
	VAND	V5.B16, V4.B16, V4.B16
	VADDP	V4.B16, V3.B16, V6.B16
	VADDP	V6.B16, V6.B16, V6.B16
	VMOV	V6.D[0], R6
	// Mask lower bits
	SUB	R3, R11, R4      // R4 = base - R3
	LSL	$1, R4, R4
	LSR	R4, R6, R6
	LSL	R4, R6, R6
	CBZ	R6, lfail

llast:
	// Find last match: highest set bit in syndrome
	// Syndrome has bit 2i set for matching byte i.
	// CLZ gives leading zeros; byte_offset = (63 - CLZ) / 2.
	CLZ	R6, R6
	MOVD	$63, R4
	SUB	R6, R4, R6       // R6 = 63 - CLZ = bit position
	LSR	$1, R6            // R6 = byte offset within block
	ADD	R3, R6, R0        // R0 = absolute address
	SUB	R11, R0, R0       // R0 = slice index
	MOVD	R0, (R8)
	RET

lfail:
	MOVD	$-1, R0
	MOVD	R0, (R8)
	RET
