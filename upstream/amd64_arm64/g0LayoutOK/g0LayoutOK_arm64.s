//go:build linux && go1.25 && !go1.28

#include "textflag.h"

// CLOCK_REALTIME vDSO read on the g0 stack; the design notes, the reason the
// read must run on g0, and why m.vdsoPC/m.vdsoSP are not set live with the Go
// declarations in fasttime.go. The amd64 twin is fasttime_amd64.s;
// the two are separate files because vet's asmdecl check does not understand
// #ifdef GOARCH guards and would check each block under the other's semantics.
//
// Runtime offsets used below, validated by g0LayoutOK at init:
//
//	g.m        = 48
//	m.g0       = 0
//	m.curg     = 184
//	m.gsignal  = 72
//	g.sched.sp = 56
//	g.stack.lo = 0
//	g.stack.hi = 8

// func g0LayoutOK(m uintptr) bool
TEXT ·g0LayoutOK(SB), NOSPLIT, $0-9
	MOVD	48(g), R21	// m = g.m
	CBZ	R21, bad
	MOVD	m+0(FP), R0
	CMP	R0, R21
	BNE	bad
	MOVD	184(R21), R0	// m.curg
	CMP	g, R0
	BNE	bad
	MOVD	0(R21), R3	// g0 = m.g0
	CBZ	R3, bad
	CMP	g, R3
	BEQ	bad
	MOVD	0(R3), R4	// g0.stack.lo
	MOVD	8(R3), R5	// g0.stack.hi
	MOVD	56(R3), R6	// g0.sched.sp
	// The saved SP of a parked g0 lies inside g0's own stack. Testing that
	// is stronger than testing the alignment of the saved SP, which is not
	// an invariant of the runtime (amd64 saves it 8 mod 16).
	CBZ	R4, bad
	CBZ	R5, bad
	CMP	R4, R6
	BLS	bad		// sched.sp <= stack.lo
	CMP	R5, R6
	BHI	bad		// sched.sp > stack.hi
	MOVD	$1, R0
	MOVB	R0, ret+8(FP)
	RET
bad:
	MOVD	ZR, R0
	MOVB	R0, ret+8(FP)
	RET
