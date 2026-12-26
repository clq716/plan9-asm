#include "textflag.h"

// The odd multipliers of the split block Bloom filter of Parquet.
DATA salt<>+0(SB)/8, $0x44974d9147b6137b
DATA salt<>+8(SB)/8, $0xa2b7289d8824ad5b
DATA salt<>+16(SB)/8, $0x2df1424b705495c7
DATA salt<>+24(SB)/8, $0x5c6bfb319efc4947
GLOBL salt<>(SB), RODATA|NOPTR, $32

// func filterCheck(f []Block, x uint64) bool
TEXT ·filterCheck(SB), NOSPLIT, $0-33
	MOVD    f_base+0(FP), R0
	MOVD    f_len+8(FP), R1
	MOVD    x+24(FP), R2
	FMOVS   x+24(FP), F0
	MOVD    $salt<>(SB), R3
	AND     $0xffffffff00000000, R2, R2
	UMULH   R1, R2, R2 // block (x>>32)*len(f) >> 32
	ADD     R2<<5, R0, R0
	FLDPQ   (R3), (F2, F3)
	FLDPQ   (R0), (F6, F7)
	// The bit y>>27 with y = x*salt moves to the sign position when the word is
	// shifted left by 31 - y>>27, which are the top five bits of ^y = -1 - y.
	WORD    $0x6f000404 // mvni v4.4s, #0
	WORD    $0x6f000405 // mvni v5.4s, #0
	WORD    $0x6f804044 // mls v4.4s, v2.4s, v0.s[0]
	WORD    $0x6f804065 // mls v5.4s, v3.4s, v0.s[0]
	VUSHR   $27, V4.S4, V4.S4
	VUSHR   $27, V5.S4, V5.S4
	WORD    $0x6ea444c4 // ushl v4.4s, v6.4s, v4.4s
	WORD    $0x6ea544e5 // ushl v5.4s, v7.4s, v5.4s
	VAND    V5.B16, V4.B16, V4.B16
	WORD    $0x6eb1a884 // uminv s4, v4.4s
	VUSHR   $31, V4.S4, V4.S4 // 1 if all eight sign bits are set
	MOVD    $ret+32(FP), R4
	VST1    V4.B[0], (R4)
	RET
