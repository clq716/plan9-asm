// Written for this port.
// Original: minio/simdjson-go, flatten_bits_amd64.s, (C) 2020 MinIO, Inc., Apache-2.0.

#include "textflag.h"

// GAP sets Z to the number of zeros above the highest bit of M and removes both.
#define GAP(M, Z, T) \
	ADD M, M, T; \
	CLZ M, Z;    \
	LSL Z, T, M

#define UP(M, D, T, OUT) \
	GAP(M, D, T);      \
	ADD    $1, D, D;   \
	MOVW.P D, 4(OUT)

#define DOWN(M, D, T, END) \
	GAP(M, D, T);      \
	ADD    $1, D, D;   \
	MOVW.W D, -4(END)

// func _flatten_bits_incremental(base_ptr, pbase unsafe.Pointer, mask uint64, carried unsafe.Pointer, position unsafe.Pointer)
TEXT ·_flatten_bits_incremental(SB), NOSPLIT, $0-40
	MOVD  mask+16(FP), R5
	FMOVD mask+16(FP), F0
	MOVD  base_ptr+0(FP), R0
	MOVD  pbase+8(FP), R2
	MOVD  carried+24(FP), R7
	MOVD  position+32(FP), R8
	VCNT  V0.B8, V0.B8
	MOVD  (R2), R3
	MOVD  (R7), R9
	MOVD  (R8), R10
	WORD  $0x2e303800          // uaddlv h0, v0.8b
	RBIT  R5, R4
	CLZ   R5, R11              // unused bits: the new carry
	CMP   $0, R5
	CSEL  EQ, R9, ZR, R12      // no bit set: the old one remains
	ADD   R3<<2, R0, R0
	FMOVD F0, R6
	ADD   R11, R12, R12
	ADD   $64, R9, R13
	ADD   R6, R3, R3
	SUB   R12, R13, R13
	MOVD  R12, (R7)
	ADD   R13, R10, R10
	MOVD  R3, (R2)
	MOVD  R10, (R8)

	// the first 8 distances
	GAP(R4, R12, R1)
	GAP(R4, R13, R1)
	GAP(R4, R14, R1)
	GAP(R4, R15, R1)
	GAP(R4, R16, R1)
	GAP(R4, R17, R1)
	GAP(R4, R19, R1)
	GAP(R4, R20, R1)
	ADDW  R9, R12, R12         // only the first one includes the carry
	ORR   R13<<32, R12, R12
	ORR   R15<<32, R14, R14
	ORR   R17<<32, R16, R16
	ORR   R20<<32, R19, R19
	FMOVD R12, F0
	FMOVD R16, F1
	VMOV  R14, V0.D[1]
	VMOV  R19, V1.D[1]
	VMOVQ $0x0000000100000001, $0x0000000100000001, V2
	VADD  V2.S4, V0.S4, V0.S4
	VADD  V2.S4, V1.S4, V1.S4
	MOVD  $4, R14
	ADD   $16, R0, R15
	WORD  $0x25a617e0          // whilelt p0.s, xzr, x6
	WORD  $0x25a615c1          // whilelt p1.s, x14, x6
	WORD  $0xe540e000          // st1w {z0.s}, p0, [x0]
	WORD  $0xe540e5e1          // st1w {z1.s}, p1, [x15]
	CMP   $8, R6
	BLE   done

	// 9 or more: 8 from the end
	ADD    R6<<2, R0, R1
	ADD    $32, R0, R0
	ADD    $1, R11, R11
	LSL    R11, R5, R5
	DOWN(R5, R13, R12, R1)
	DOWN(R5, R13, R12, R1)
	DOWN(R5, R13, R12, R1)
	DOWN(R5, R13, R12, R1)
	DOWN(R5, R13, R12, R1)
	DOWN(R5, R13, R12, R1)
	DOWN(R5, R13, R12, R1)
	DOWN(R5, R13, R12, R1)
	SUBS   $16, R6, R6
	BLE    done
loop:
	UP(R4, R14, R15, R0)
	DOWN(R5, R13, R12, R1)
	UP(R4, R14, R15, R0)
	DOWN(R5, R13, R12, R1)
	UP(R4, R14, R15, R0)
	DOWN(R5, R13, R12, R1)
	UP(R4, R14, R15, R0)
	DOWN(R5, R13, R12, R1)
	SUBS   $8, R6, R6
	BGT    loop
done:
	RET
