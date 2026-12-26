// Written for this port.
// Original: minio/simdjson-go, find_newline_delimiters_amd64.s, (C) 2020 MinIO, Inc., Apache-2.0.

#include "textflag.h"

// INIT_NEWLINE_DELIMITERS loads the constants of FIND_NEWLINE_DELIMITERS:
// NL = 16 x '\n', W = the bit weights 1, 2, 4 ... 128, twice.
#define INIT_NEWLINE_DELIMITERS(NL, W) \
	VMOVI $0x0a, NL.B16; \
	VMOVQ $0x8040201008040201, $0x8040201008040201, W

// FIND_NEWLINE_DELIMITERS sets the low 64 bits of V4 to the mask of newlines
// in the 64 bytes B0-B3, without the positions set in the low 64 bits of V16
// (the quote mask). The result register is V4; B0-B3, NL, W and V16 survive.
#define FIND_NEWLINE_DELIMITERS(B0, B1, B2, B3, NL, W, M1, M2, M3) \
	VCMEQ NL.B16, B0.B16, V4.B16; \
	VCMEQ NL.B16, B1.B16, M1.B16; \
	VCMEQ NL.B16, B2.B16, M2.B16; \
	VCMEQ NL.B16, B3.B16, M3.B16; \
	VAND  W.B16, V4.B16, V4.B16; \
	VAND  W.B16, M1.B16, M1.B16; \
	VAND  W.B16, M2.B16, M2.B16; \
	VAND  W.B16, M3.B16, M3.B16; \
	VADDP M1.B16, V4.B16, V4.B16; \
	VADDP M3.B16, M2.B16, M2.B16; \
	VADDP M2.B16, V4.B16, V4.B16; \
	VADDP V4.B16, V4.B16, V4.B16; \
	WORD  $0x0e701c84 // bic v4.8b, v4.8b, v16.8b

// func _find_newline_delimiters(raw []byte, quoteMask uint64) (mask uint64)
TEXT ·_find_newline_delimiters(SB), NOSPLIT, $0-40
	MOVD  raw_base+0(FP), R0
	FMOVD quoteMask+24(FP), F16
	INIT_NEWLINE_DELIMITERS(V17, V18)
	FLDPQ (R0), (F0, F1)
	FLDPQ 32(R0), (F2, F3)
	FIND_NEWLINE_DELIMITERS(V0, V1, V2, V3, V17, V18, V5, V6, V7)
	FMOVD F4, mask+32(FP)
	RET
