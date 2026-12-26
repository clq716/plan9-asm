//go:build amd64

#include "textflag.h"

// Upstream caller wrapper extracted verbatim from
// minio/simdjson-go finalize_structurals_amd64.s (before the target TEXTs).
TEXT ·_finalize_structurals(SB), $0-48

	MOVQ structurals_in+0(FP), DI
	MOVQ whitespace+8(FP), SI
	MOVQ quote_mask+16(FP), DX
	MOVQ quote_bits+24(FP), CX
	MOVQ prev_iter_ends_pseudo_pred+32(FP), R8

	CALL ·__finalize_structurals(SB)

	MOVQ AX, structurals+40(FP)
	RET

// Test-only register loader for __finalize_structurals_avx512. Upstream
// loads K5/K6/K7 in the preceding find_* helpers before calling the target;
// this trampoline reproduces that call-site register state from Go arguments
// so the target can be executed in isolation. It only loads registers and
// executes the same CALL instruction.
TEXT ·_finalize_structurals_avx512(SB), $0-48
	MOVQ structurals_in+0(FP), DI
	MOVQ whitespace+8(FP), SI
	MOVQ quote_mask+16(FP), DX
	MOVQ quote_bits+24(FP), CX
	MOVQ prev_iter_ends_pseudo_pred+32(FP), R8
	KMOVQ DI, K5  // K_STRUCTURALS
	KMOVQ SI, K7  // K_WHITESPACE
	KMOVQ CX, K6  // K_QUOTEBITS
	CALL ·__finalize_structurals_avx512(SB)
	MOVQ AX, structurals+40(FP)
	RET
