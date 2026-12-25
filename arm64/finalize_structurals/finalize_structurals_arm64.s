// Written for this port.
// Original: minio/simdjson-go, finalize_structurals_amd64.s, (C) 2020 MinIO, Inc., Apache-2.0.

#include "textflag.h"

// FINALIZE_STRUCTURALS replaces __finalize_structurals: S = structurals (receives
// the result), W = whitespace, M = quote mask, Q = quote bits, P = previous value
// (receives the new one). W, M and Q survive; T1 and T2 are clobbered.
#define FINALIZE_STRUCTURALS(S, W, M, Q, P, T1, T2) \
	BIC M, S, S;           \ // structurals outside quotes
	ORR Q, S, S;           \
	ORR W, S, T1;          \ // positions after which a pseudo-structural may start
	ORR T1<<1, P, T2;      \
	LSR $63, T1, P;        \
	ORR M, W, T1;          \
	BIC T1, T2, T2;        \ // neither whitespace nor inside quotes
	ORR T2, S, S;          \
	ORN Q, M, T1;          \
	AND T1, S, S           // without closing quotes

// func _finalize_structurals(structurals_in, whitespace, quote_mask, quote_bits uint64, prev_iter_ends_pseudo_pred unsafe.Pointer) (structurals uint64)
TEXT ·_finalize_structurals(SB), NOSPLIT, $0-48
	MOVD structurals_in+0(FP), R0
	LDP  whitespace+8(FP), (R1, R2)
	LDP  quote_bits+24(FP), (R3, R4)
	MOVD (R4), R5
	FINALIZE_STRUCTURALS(R0, R1, R2, R3, R5, R6, R7)
	MOVD R5, (R4)
	MOVD R0, structurals+40(FP)
	RET
