//go:build amd64

#include "go_asm.h"
#include "textflag.h"

// Test helper exposing the Go runtime's internal/cpu.X86 HasAVX byte, so the
// test can verify the offset constant used by secretEraseRegistersMcall
// matches the toolchain's actual internal/cpu layout. Test support only.
TEXT ·cpuAVXFlag(SB), NOSPLIT, $0-1
	CMPB internal∕cpu·X86+const_offsetX86HasAVX(SB), $0
	SETNE ret+0(FP)
	RET

TEXT ·cpuAVX512Flag(SB), NOSPLIT, $0-1
	CMPB internal∕cpu·X86+const_offsetX86HasAVX512(SB), $0
	SETNE ret+0(FP)
	RET
