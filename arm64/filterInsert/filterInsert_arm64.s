#include "textflag.h"

// The odd multipliers of the split block Bloom filter of Parquet.
DATA salt<>+0(SB)/8, $0x44974d9147b6137b
DATA salt<>+8(SB)/8, $0xa2b7289d8824ad5b
DATA salt<>+16(SB)/8, $0x2df1424b705495c7
DATA salt<>+24(SB)/8, $0x5c6bfb319efc4947
GLOBL salt<>(SB), RODATA|NOPTR, $32

// func filterInsert(f []Block, x uint64)
TEXT ·filterInsert(SB), NOSPLIT, $0-32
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
	WORD    $0x4f000421 // movi v1.4s, #1
	WORD    $0x4f808042 // mul v2.4s, v2.4s, v0.s[0]
	WORD    $0x4f808063 // mul v3.4s, v3.4s, v0.s[0]
	VUSHR   $27, V2.S4, V2.S4
	VUSHR   $27, V3.S4, V3.S4
	WORD    $0x6ea24422 // ushl v2.4s, v1.4s, v2.4s
	WORD    $0x6ea34423 // ushl v3.4s, v1.4s, v3.4s
	VORR    V2.B16, V6.B16, V6.B16
	VORR    V3.B16, V7.B16, V7.B16
	FSTPQ   (F6, F7), (R0)
	RET
