// +build amd64,!appengine

//go:build amd64 && !appengine

#include "textflag.h"

// func _hasAVX2() bool
// Reports whether the CPU supports AVX2 and the OS has enabled the wide (YMM)
// register state. All three checks must pass; otherwise the Go wrappers fall
// back to the scalar implementation. Note CPUID clobbers AX/BX/CX/DX.
//
// Each check complements the feature word and then TESTs the bits of interest:
// ZF is set exactly when every required bit was set in the original value. That
// needs only one large immediate instead of the two an AND/CMP pair would
// encode, and it lets all three checks converge on a single SETEQ, which stores
// the final ZF straight into the bool result. Since this runs once per process,
// code size matters more here than the (negligible) speed difference.
TEXT ·_hasAVX2(SB), NOSPLIT, $0-1
	// CPUID leaf 1: require OSXSAVE (ECX bit 27) and AVX (ECX bit 28).
	MOVL $1, AX
	XORL CX, CX
	CPUID
	NOTL CX
	TESTL $0x18000000, CX
	JNE noavx2
	// XGETBV(0): the OS must have enabled saving of SSE and AVX/YMM state, i.e.
	// XCR0 bits 1 and 2. Without this the YMM registers would be corrupted
	// across a context switch even though the CPU supports the instructions.
	XORL CX, CX
	XGETBV
	NOTL AX
	TESTL $0x6, AX
	JNE noavx2
	// CPUID leaf 7, sub-leaf 0: require AVX2 itself (EBX bit 5). The sub-leaf is
	// selected via ECX, which must be 0.
	MOVL $7, AX
	XORL CX, CX
	CPUID
	NOTL BX
	TESTL $0x20, BX
noavx2:
	SETEQ ret+0(FP)          // ZF is still set by whichever TESTL ran last
	RET
