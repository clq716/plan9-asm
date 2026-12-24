//go:build amd64

#include "textflag.h"

// Test helper exposing the Go runtime's internal/cpu.X86.HasAVX2 byte that
// cmpbody<> tests, so the test can verify the offset constant matches the
// toolchain's actual internal/cpu layout. Test support only.
TEXT ·cpuAVX2Flag(SB), NOSPLIT, $0-1
	CMPB internal∕cpu·X86+68(SB), $0
	SETNE ret+0(FP)
	RET
