// Written for this port; the nibble tables are those of the original.
// Original: minio/simdjson-go, find_whitespace_and_structurals_amd64.s, (C) 2020 MinIO, Inc., Apache-2.0.

#include "textflag.h"

// Character classes: 1, 2, 4 = structural, 8, 16 = whitespace. A byte belongs to
// the classes that both tables give, the first one indexed by its low nibble and
// the second one by its high nibble.

// INIT_WHITESPACE_AND_STRUCTURALS loads the constants of
// FIND_WHITESPACE_AND_STRUCTURALS into V17-V22.
#define INIT_WHITESPACE_AND_STRUCTURALS \
	VMOVQ $0x0000000000000010, $0x00000902010c0800, V17; \ // classes by low nibble
	VMOVQ $0x0100010004120008, $0x0000000000000000, V18; \ // classes by high nibble
	VMOVI $0x0f, V19.B16;                                \
	VMOVI $0x07, V20.B16;                                \ // structural classes
	VMOVI $0x18, V21.B16;                                \ // whitespace classes
	VMOVQ $0x8040201008040201, $0x8040201008040201, V22  // bit weights

#define CLASSIFY(B, L, H) \
	VAND  V19.B16, B.B16, L.B16;    \
	VUSHR $4, B.B16, H.B16;         \
	VTBL  L.B16, [V17.B16], L.B16;  \
	VTBL  H.B16, [V18.B16], H.B16;  \
	VAND  L.B16, H.B16, L.B16;      \
	VCMTST V20.B16, L.B16, H.B16;   \
	VCMTST V21.B16, L.B16, L.B16;   \
	VAND  V22.B16, H.B16, H.B16;    \
	VAND  V22.B16, L.B16, L.B16

// FIND_WHITESPACE_AND_STRUCTURALS takes 64 bytes in B0-B3 and leaves the mask of
// whitespace in L0.D[0] and the mask of structural characters in L0.D[1]. B0-B3
// and V17-V22 survive.
#define FIND_WHITESPACE_AND_STRUCTURALS(B0, B1, B2, B3, L0, L1, L2, L3, H0, H1, H2, H3) \
	CLASSIFY(B0, L0, H0);        \
	CLASSIFY(B1, L1, H1);        \
	CLASSIFY(B2, L2, H2);        \
	CLASSIFY(B3, L3, H3);        \
	VADDP L1.B16, L0.B16, L0.B16; \
	VADDP L3.B16, L2.B16, L2.B16; \
	VADDP H1.B16, H0.B16, H0.B16; \
	VADDP H3.B16, H2.B16, H2.B16; \
	VADDP L2.B16, L0.B16, L0.B16; \
	VADDP H2.B16, H0.B16, H0.B16; \
	VADDP H0.B16, L0.B16, L0.B16

// func _find_whitespace_and_structurals(input, whitespace, structurals unsafe.Pointer)
TEXT ·_find_whitespace_and_structurals(SB), NOSPLIT, $0-24
	MOVD  input+0(FP), R0
	LDP   whitespace+8(FP), (R1, R2)
	INIT_WHITESPACE_AND_STRUCTURALS
	FLDPQ (R0), (F0, F1)
	FLDPQ 32(R0), (F2, F3)
	FIND_WHITESPACE_AND_STRUCTURALS(V0, V1, V2, V3, V4, V5, V6, V7, V23, V24, V25, V26)
	VST1  V4.D[0], (R1)
	VST1  V4.D[1], (R2)
	RET
