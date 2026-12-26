// Origin: the backslash scan after simdjson/simdjson, include/simdjson/generic/ondemand/json_escape_scanner.h (Apache-2.0).

// Written for this port; the bit arithmetic of ODD_ENDS follows the escape scanner
// of simdjson (Apache-2.0). Original: minio/simdjson-go, find_odd_backslash_sequences_amd64.s, (C) 2020 MinIO, Inc., Apache-2.0.

#include "textflag.h"

// INIT_ODD_BACKSLASH_SEQUENCES loads the constants of BACKSLASH_MASK:
// BS = 16 x '\\', W = the bit weights 1, 2, 4 ... 128, twice.
#define INIT_ODD_BACKSLASH_SEQUENCES(BS, W) \
	VMOVI $0x5c, BS.B16; \
	VMOVQ $0x8040201008040201, $0x8040201008040201, W

// BACKSLASH_MASK sets R to the mask of backslashes in the 64 bytes B0-B3, which survive.
#define BACKSLASH_MASK(B0, B1, B2, B3, BS, W, M0, M1, M2, M3, R) \
	VCMEQ BS.B16, B0.B16, M0.B16; \
	VCMEQ BS.B16, B1.B16, M1.B16; \
	VCMEQ BS.B16, B2.B16, M2.B16; \
	VCMEQ BS.B16, B3.B16, M3.B16; \
	VAND  W.B16, M0.B16, M0.B16;  \
	VAND  W.B16, M1.B16, M1.B16;  \
	VAND  W.B16, M2.B16, M2.B16;  \
	VAND  W.B16, M3.B16, M3.B16;  \
	VADDP M1.B16, M0.B16, M0.B16; \
	VADDP M3.B16, M2.B16, M2.B16; \
	VADDP M2.B16, M0.B16, M0.B16; \
	VADDP M0.B16, M0.B16, M0.B16; \
	VMOV  M0.D[0], R

// ODD_ENDS sets R to the positions after a backslash sequence of odd length, given
// the mask of backslashes B. P = 1 if the previous block ended in such a sequence;
// it is updated for the next block. B survives. A subtraction from the odd bit
// positions borrows through each sequence, so no carry flag is needed.
#define ODD_ENDS(B, P, R, T) \
	BIC P, B, R;                       \ // backslashes that may start a sequence
	ADD R, R, T;                       \
	ORR $0xaaaaaaaaaaaaaaaa, T, T;     \
	SUB R, T, T;                       \
	EOR $0xaaaaaaaaaaaaaaaa, T, T;     \ // escaping backslashes and what follows them
	EOR P, T, R;                       \
	AND B, T, P;                       \
	BIC B, R, R;                       \
	LSR $63, P, P

// func _find_odd_backslash_sequences(p1, p3 unsafe.Pointer) (result uint64)
TEXT ·_find_odd_backslash_sequences(SB), NOSPLIT, $0-24
	MOVD  p1+0(FP), R0
	MOVD  p3+8(FP), R1
	INIT_ODD_BACKSLASH_SEQUENCES(V16, V17)
	FLDPQ (R0), (F0, F1)
	FLDPQ 32(R0), (F2, F3)
	MOVD  (R1), R2
	BACKSLASH_MASK(V0, V1, V2, V3, V16, V17, V4, V5, V6, V7, R3)
	ODD_ENDS(R3, R2, R4, R5)
	MOVD  R2, (R1)
	MOVD  R4, result+16(FP)
	RET
