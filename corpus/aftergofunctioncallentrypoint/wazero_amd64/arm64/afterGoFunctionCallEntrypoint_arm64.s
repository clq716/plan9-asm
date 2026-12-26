// Origin: wazero/wazero, internal/engine/wazevo/backend/isa/arm64/abi_entry_arm64.s (Apache-2.0).

#include "textflag.h"

// func afterGoFunctionCallEntrypoint(executable *byte, executionContextPtr uintptr, stackPointer, framePointer uintptr)
TEXT ·afterGoFunctionCallEntrypoint(SB), NOSPLIT|NOFRAME, $0-32
	MOVD	executable+0(FP), R17
	MOVD	executionContextPtr+8(FP), R0
	MOVD	stackPointer+16(FP), R1

	// Save what the machine code needs to return to Go.
	MOVD	RSP, R2
	MOVD	R29, 16(R0) // ExecutionContextOffsetOriginalFramePointer
	MOVD	R2, 24(R0)  // ExecutionContextOffsetOriginalStackPointer
	MOVD	R30, 32(R0) // ExecutionContextOffsetGoReturnAddress

	// From here on (FP) does not find the arguments any more.
	MOVD	R1, RSP
	JMP	(R17)
