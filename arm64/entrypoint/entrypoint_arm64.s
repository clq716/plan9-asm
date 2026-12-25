// Origin: wazero/wazero, internal/engine/wazevo/backend/isa/arm64/abi_entry_arm64.s (Apache-2.0).

#include "textflag.h"

// func entrypoint(preambleExecutable, functionExecutable *byte, executionContextPtr uintptr, moduleContextPtr *byte, paramResultPtr *uint64, goAllocatedStackSlicePtr uintptr)
//
// The registers are those that wazevo's arm64 backend documents for its preamble
// (CompileEntryPreamble in abi_entry_preamble.go).
TEXT ·entrypoint(SB), NOSPLIT|NOFRAME, $0-48
	MOVD	preambleExecutable+0(FP), R17 // not R27, which the assembler uses itself
	MOVD	functionExecutable+8(FP), R24
	MOVD	executionContextPtr+16(FP), R0
	MOVD	moduleContextPtr+24(FP), R1
	MOVD	paramResultPtr+32(FP), R19
	MOVD	goAllocatedStackSlicePtr+40(FP), R26
	JMP	(R17)
