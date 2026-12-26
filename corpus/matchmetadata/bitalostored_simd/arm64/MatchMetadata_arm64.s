#include "textflag.h"

DATA bits<>+0(SB)/8, $0x8040201008040201
DATA bits<>+8(SB)/8, $0x8040201008040201
GLOBL bits<>(SB), RODATA|NOPTR, $16

// func MatchMetadata(metadata *[16]int8, hash int8) uint16
//
// The hash goes straight from the stack into the vector and the mask straight
// back, without general registers in between. Every matching byte keeps the
// weight of its position; pairing bytes i and i+8 to one halfword and adding the
// halfwords gives the mask.
TEXT ·MatchMetadata(SB), NOSPLIT, $0-18
	MOVD  metadata+0(FP), R0
	MOVD  $hash+8(FP), R1
	MOVD  $bits<>(SB), R2
	VLD1R (R1), [V1.B16]
	VLD1  (R0), [V0.B16]
	VLD1  (R2), [V2.B16]
	VCMEQ V1.B16, V0.B16, V0.B16
	VAND  V2.B16, V0.B16, V0.B16
	VEXT  $8, V0.B16, V0.B16, V1.B16
	VZIP1 V1.B16, V0.B16, V0.B16
	VADDV V0.H8, V0
	MOVD  $ret+16(FP), R1
	VST1  V0.H[0], (R1)
	RET
