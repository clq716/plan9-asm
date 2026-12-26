// Written for this port.
// Original: minio/simdjson-go, find_quote_mask_and_bits_amd64.s, (C) 2020 MinIO, Inc., Apache-2.0.

#include "textflag.h"

// INIT_QUOTE_MASK_AND_BITS loads the constants of FIND_QUOTE_MASK_AND_BITS into V17-V20.
#define INIT_QUOTE_MASK_AND_BITS \
	VMOVI $0x22, V17.B16;                               \ // quote
	VMOVI $0xe0, V18.B16;                               \ // set bits of everything but control characters
	VMOVQ $0x8040201008040201, $0x8040201008040201, V19; \ // bit weights
	VMOVI $0xff, V20.B16                                // multiplier of the prefix XOR

// FIND_QUOTE_MASK_AND_BITS takes 64 bytes in V0-V3 and, in the low 64 bits of the
// vector registers, odd_ends in V28, the previous state (0 or all ones) in V29 and
// the error mask in V30. It leaves the quote bits in V4, the quote mask in V5 and
// updates V29 and V30. V0-V3, V17-V20 and V28 survive; V6, V7, V21-V24 are clobbered.
#define FIND_QUOTE_MASK_AND_BITS \
	VCMEQ  V17.B16, V0.B16, V4.B16;   \
	VCMEQ  V17.B16, V1.B16, V5.B16;   \
	VCMEQ  V17.B16, V2.B16, V6.B16;   \
	VCMEQ  V17.B16, V3.B16, V7.B16;   \
	VCMTST V18.B16, V0.B16, V21.B16;  \
	VCMTST V18.B16, V1.B16, V22.B16;  \
	VCMTST V18.B16, V2.B16, V23.B16;  \
	VCMTST V18.B16, V3.B16, V24.B16;  \
	VAND   V19.B16, V4.B16, V4.B16;   \
	VAND   V19.B16, V5.B16, V5.B16;   \
	VAND   V19.B16, V6.B16, V6.B16;   \
	VAND   V19.B16, V7.B16, V7.B16;   \
	VAND   V19.B16, V21.B16, V21.B16; \
	VAND   V19.B16, V22.B16, V22.B16; \
	VAND   V19.B16, V23.B16, V23.B16; \
	VAND   V19.B16, V24.B16, V24.B16; \
	VADDP  V5.B16, V4.B16, V4.B16;    \
	VADDP  V7.B16, V6.B16, V6.B16;    \
	VADDP  V22.B16, V21.B16, V21.B16; \
	VADDP  V24.B16, V23.B16, V23.B16; \
	VADDP  V6.B16, V4.B16, V4.B16;    \
	VADDP  V23.B16, V21.B16, V21.B16; \
	VADDP  V4.B16, V4.B16, V4.B16;    \
	VADDP  V21.B16, V21.B16, V21.B16; \
	WORD   $0x0e7c1c84;               \ // bic v4.8b, v4.8b, v28.8b
	VPMULL V20.D1, V4.D1, V5.Q1;      \
	VEOR   V29.B8, V5.B8, V5.B8;      \
	VORR   V5.B8, V30.B8, V22.B8;     \
	WORD   $0x5f4104bd;               \ // sshr d29, d5, #63
	VBIF   V21.B8, V22.B8, V30.B8     // add quote mask &^ printable

// func _find_quote_mask_and_bits(input unsafe.Pointer, odd_ends uint64, prev_iter_inside_quote, quote_bits, error_mask unsafe.Pointer) (quote_mask uint64)
TEXT ·_find_quote_mask_and_bits(SB), NOSPLIT, $0-48
	MOVD  input+0(FP), R0
	FMOVD odd_ends+8(FP), F28
	MOVD  prev_iter_inside_quote+16(FP), R1
	LDP   quote_bits+24(FP), (R2, R3)
	INIT_QUOTE_MASK_AND_BITS
	FLDPQ (R0), (F0, F1)
	FLDPQ 32(R0), (F2, F3)
	FMOVD (R1), F29
	FMOVD (R3), F30
	FIND_QUOTE_MASK_AND_BITS
	FMOVD F29, (R1)
	FMOVD F4, (R2)
	FMOVD F30, (R3)
	FMOVD F5, quote_mask+40(FP)
	RET
