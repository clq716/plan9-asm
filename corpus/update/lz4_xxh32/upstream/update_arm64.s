//go:build gc && !noasm && !purego

#include "textflag.h"

// Register allocation. h and v1 deliberately share a register: v1 is dead
// by the time h is computed, and the tail loops reuse the register file.
#define p	R0
#define n	R1
#define v1	R2	// Alias for h.
#define v2	R3
#define v3	R4
#define v4	R5
#define x1	R6
#define x2	R7
#define x3	R8
#define x4	R9
#define pend	R10
#define prime1r	R11
#define prime2r	R12
#define total	R16
#define saved	R17

// 16-byte round. Matches the multiplier-pipe-bound schedule gcc emits for
// the reference C: two LDPW pairs, then MADD/ROR/MUL per lane, one pointer
// increment, and nothing else -- the byte-count bookkeeping the Go compiler
// adds to the portable version costs ~15% on Cortex-A72.
#define round16 \
	LDPW  (p), (x1, x2)	\
	LDPW  8(p), (x3, x4)	\
	ADD   $16, p	\
	MADDW prime2r, v1, x1, v1	\
	MADDW prime2r, v2, x2, v2	\
	MADDW prime2r, v3, x3, v3	\
	MADDW prime2r, v4, x4, v4	\
	RORW  $19, v1, v1	\
	RORW  $19, v2, v2	\
	RORW  $19, v3, v3	\
	RORW  $19, v4, v4	\
	MULW  prime1r, v1, v1	\
	MULW  prime1r, v2, v2	\
	MULW  prime1r, v3, v3	\
	MULW  prime1r, v4, v4

// func update(v *[4]uint32, buf *[16]byte, input []byte)
//
// Processes buf (when non-nil) and then every full 16-byte block of input;
// the caller retains the trailing partial block, matching updateGo.
TEXT ·update(SB), NOSPLIT, $0-40
	MOVD v+0(FP), x1
	MOVD buf+8(FP), saved
	MOVD input_base+16(FP), p
	MOVD input_len+24(FP), n

	MOVD $2654435761, prime1r
	MOVD $2246822519, prime2r

	LDPW (x1), (v1, v2)
	LDPW 8(x1), (v3, v4)

	CBZ saved, blocks

	// One round over *buf, preserving the input cursor.
	MOVD p, total
	MOVD saved, p
	round16
	MOVD total, p

blocks:
	AND $-16, n, x1
	ADD x1, p, pend
	CMP pend, p
	BHS store

	// See loop16 in ChecksumZero.
	PCALIGN $64
loop:
	round16
	CMP pend, p
	BLO loop

store:
	MOVD v+0(FP), x1
	STPW (v1, v2), (x1)
	STPW (v3, v4), 8(x1)
	RET
