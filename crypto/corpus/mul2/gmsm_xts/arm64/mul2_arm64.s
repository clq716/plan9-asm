// Written for this port (Kunpeng 920B) from the semantics of gmsm's xts_arm64.s:
// the doubling in general registers, without transfers between vector and general
// registers.

#include "textflag.h"

// func mul2(tweak *[blockSize]byte, isGB bool)
TEXT ·mul2(SB), NOSPLIT, $0-9
	MOVD  tweak+0(FP), R0
	MOVBU isGB+8(FP), R1
	LDP   (R0), (R2, R3)          // little-endian words lo, hi
	CBNZ  R1, gb
	ASR   $63, R3, R4
	EXTR  $63, R2, R3, R3         // hi<<1 | lo>>63
	AND   $0x87, R4, R4
	EOR   R2<<1, R4, R2           // lo<<1 ^ (0x87 if the top bit was set)
	STP   (R2, R3), (R0)
	RET

gb:	// GB/T 17964: the block is a big-endian number, halved, 0xE1<<120 if bit 0 was set
	REV   R2, R2                  // high half
	REV   R3, R3                  // low half
	MOVD  $0xE100000000000000, R5
	LSL   $63, R3, R4
	ASR   $63, R4, R4
	EXTR  $1, R3, R2, R3          // low>>1 | high<<63
	AND   R5, R4, R4
	EOR   R2>>1, R4, R2
	REV   R2, R2
	REV   R3, R3
	STP   (R2, R3), (R0)
	RET
