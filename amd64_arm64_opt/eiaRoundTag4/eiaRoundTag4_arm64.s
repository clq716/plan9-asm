//go:build !purego

#include "textflag.h"

// The tag bit b is the XOR over the message bits i of m_i AND k_{i+b} (bits in
// order of significance, keystream words big end first): a correlation, which
// PMULL computes as a product of the bit-reversed message with keystream
// windows of 64 bits. With M = message bytes bit-reversed (M0, M1 its halves)
// and Kw = ks[w]<<32 | ks[w+1], bit 63-b of (M0*K0 ^ M1*K2) holds the part of
// T_b with keystream bits below 64 (half 0) and below 128 (half 1), bit 127-b
// of (M0*K2 ^ M1*K4) the rest: 4 PMULL for all 64 tag bits.

// func eiaRoundTag4(t *uint32, keyStream *uint32, p *byte)
TEXT ·eiaRoundTag4(SB), NOSPLIT, $0-24
	MOVD t+0(FP), R0
	MOVD keyStream+8(FP), R1
	MOVD p+16(FP), R2
	FMOVQ (R2), F0
	FMOVQ (R1), F1			// ks[0..3], as the call before stored them
	MOVWU 16(R1), R7		// ks[4] as gmsm stores it, the value comes from the store
	LSL $32, R7, R7			// K4 (its low half does not reach the 32 tag bits)
	FMOVQ 16(R1), F2
	VRBIT V0.B16, V0.B16		// M0, M1
	FMOVD R7, F3
	VREV64 V1.S4, V1.S4		// K0, K2
	FMOVQ F2, (R1)			// ks[0..3] = ks[4..7]
	VEXT $8, V3.B16, V1.B16, V3.B16	// K2, K4
	VPMULL V0.D1, V1.D1, V4.Q1
	VPMULL2 V0.D2, V1.D2, V5.Q1
	VPMULL V0.D1, V3.D1, V6.Q1
	VPMULL2 V0.D2, V3.D2, V7.Q1
	VEOR V5.B16, V4.B16, V4.B16
	VEOR V7.B16, V6.B16, V6.B16
	VEXT $8, V6.B16, V6.B16, V6.B16
	VEOR V6.B16, V4.B16, V4.B16	// T_0..T_63 from bit 63 down
	VUSHR $32, V4.D2, V4.D2		// T_0..T_31
	FMOVS (R0), F8
	VEOR V4.B16, V8.B16, V8.B16
	FMOVS F8, (R0)
	RET
