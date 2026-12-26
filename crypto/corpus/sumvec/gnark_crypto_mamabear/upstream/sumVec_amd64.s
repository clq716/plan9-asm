//go:build !purego

// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

// This file is hand-written and is NOT produced by go generate, unlike the rest
// of this package. The asm generator has no regime for a single-word field with
// a sub-word Montgomery radix; see config.Field.HandwrittenVectorASMAMD64.

// AVX-512IFMA vectorized arithmetic for MamaBear: p = 2^49 − 2^34 + 1, R = 2^52.
//
// Corrected Montgomery multiply (Algorithm 1, MamaBearZKP paper):
//   c₀   = a·b mod 2^52            (VPMADD52LUQ into zeroed acc)
//   t    = ⌊a·b / 2^52⌋            (VPMADD52HUQ into acc pre-loaded with p)
//   c₁   = p + t
//   m₀   = c₀·(-p⁻¹) mod 2^52     (VPMADD52LUQ into zeroed acc)
//   Z2  += low52(m₀·p)             (Z2 = c₀ + low52(m₀·p) ∈ {0, R})
//   c₁  += ⌊m₀·p / 2^52⌋          (VPMADD52HUQ into c₁)
//   carry= Z2 >> 52 ∈ {0,1}
//   r    = c₁ + carry - p          (lazy result ∈ [0, 9p/8))
//   r   -= p if r >= p              (canonical result ∈ [0, p))
//
// All vector functions process blockSize=8 elements per 512-bit ZMM register.
// Constants const_q and const_qInvNeg come from go_asm.h (auto-generated from
// the package constants q and qInvNeg in element.go).

#include "textflag.h"
#include "funcdata.h"


// sumVec(t *uint64, a *Element, n uint64)
// Accumulates into t[0..7]: t[i] += sum of a[j] for j≡i (mod 8), j in [0, 8*n).
// Caller must ensure accumulated values do not exceed 2^64 (use chunk-and-reduce).
TEXT ·sumVec(SB), NOSPLIT, $0-24
	MOVQ      t+0(FP), R14
	MOVQ      a+8(FP), R13
	MOVQ      n+16(FP), CX
	VMOVDQU64 0(R14), Z0   // load existing accumulator

loop_9:
	TESTQ     CX, CX
	JEQ       done_10
	DECQ      CX
	VMOVDQU64 0(R13), Z1
	VPADDQ    Z1, Z0, Z0

	ADDQ $64, R13
	JMP  loop_9

done_10:
	VMOVDQU64 Z0, 0(R14)
	VZEROUPPER
	RET
