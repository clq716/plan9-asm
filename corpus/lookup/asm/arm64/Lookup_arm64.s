#include "textflag.h"

// func Lookup(keyset []byte, key []byte) int
//
// keyset holds keys of up to 16 bytes, filled up with zeros. The result is the
// index of key, or the number of keys if it is not one of them.
//
// The predicated load of key fills it up with zeros and never reads behind it, so
// no masks are needed, and no check for the end of a page. LD2 separates the
// first and the second halves of the keys: two comparisons test one key for every
// 64 bits of an SVE vector, 4 keys on Kunpeng 920B, and set the flags.
//
// R0 position in keyset, R4 number of keys, R5 index, R7 last index with a full
// vector, R8 keys per step, Z1 and Z2 first and second half of key
TEXT ·Lookup(SB), NOSPLIT|NOFRAME, $0-56
	MOVD	keyset_base+0(FP), R0
	MOVD	keyset_len+8(FP), R1
	MOVD	key_base+24(FP), R2
	MOVD	key_len+32(FP), R3
	LSR	$4, R1, R4
	CMP	$16, R3
	BHI	notfound
	WORD $0x25d8e3e0 // ptrue p0.d
	WORD $0x25231fe1 // whilelo p1.b, xzr, x3
	WORD $0xa400a440 // ld1b {z0.b}, p1/z, [x2]
	WORD $0x05282001 // dup z1.d, z0.d[0]
	WORD $0x05382002 // dup z2.d, z0.d[1]
	MOVD	ZR, R5
	WORD $0x04e0e3e8 // cntd x8
	SUBS	R8, R4, R7
	BLO	tail
	PCALIGN	$32

loop:
	WORD $0xa5a0e004 // ld2d {z4.d, z5.d}, p0/z, [x0]
	WORD $0x24c1a082 // cmpeq p2.d, p0/z, z4.d, z1.d
	WORD $0x24c2a8a2 // cmpeq p2.d, p2/z, z5.d, z2.d
	BNE	found
	ADD	R8, R5, R5
	WORD $0x04205040 // addvl x0, x0, #2
	CMP	R7, R5
	BLS	loop

tail:
	WORD $0x25e41ca1 // whilelo p1.d, x5, x4
	BEQ	notfound
	WORD $0xa5a0e404 // ld2d {z4.d, z5.d}, p1/z, [x0]
	WORD $0x24c1a482 // cmpeq p2.d, p1/z, z4.d, z1.d
	WORD $0x24c2a8a2 // cmpeq p2.d, p2/z, z5.d, z2.d
	BNE	found

notfound:
	MOVD	R4, ret+48(FP)
	RET

found:	// add the number of keys in front of the first match
	WORD $0x25904042 // brkb p2.b, p0/z, p2.b
	WORD $0x25ec8845 // incp x5, p2.d
	MOVD	R5, ret+48(FP)
	RET
