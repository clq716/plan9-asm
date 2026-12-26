//go:build linux && arm64

#include "textflag.h"

// callSignalHandler(sig int32, info *byte, uctx *byte) int
TEXT ·callSignalHandler(SB), NOSPLIT, $0-32
	MOVW	sig+0(FP), R0
	MOVD	info+8(FP), R1
	MOVD	uctx+16(FP), R2
	CALL	·signalHandler(SB)
	MOVD	$0, R3
	MOVD	R3, ret+24(FP)
	RET

TEXT ·initSupport(SB), NOSPLIT, $0-0
	MOVD	$handleMemcpyFault(SB), R1
	MOVD	R1, ·faultMemcpy(SB)
	MOVD	$handleMemclrFault(SB), R1
	MOVD	R1, ·faultMemclr(SB)
	MOVD	$handleSwapUint32Fault(SB), R1
	MOVD	R1, ·faultSwapUint32(SB)
	MOVD	$handleSwapUint64Fault(SB), R1
	MOVD	R1, ·faultSwapUint64(SB)
	MOVD	$handleCompareAndSwapUint32Fault(SB), R1
	MOVD	R1, ·faultCASUint32(SB)
	MOVD	$handleLoadUint32Fault(SB), R1
	MOVD	R1, ·faultLoadUint32(SB)
	MOVD	$handleCheckXstateFault(SB), R1
	MOVD	R1, ·faultCheckXstate(SB)
	MOVD	$testSavedSegv(SB), R1
	MOVD	R1, ·savedSigSegVHandler(SB)
	MOVD	$testSavedBus(SB), R1
	MOVD	R1, ·savedSigBusHandler(SB)
	RET

// Fault-handler stubs whose addresses signalHandler writes into REG_PC.
TEXT handleMemcpyFault(SB), NOSPLIT, $0-0
	RET
TEXT handleMemclrFault(SB), NOSPLIT, $0-0
	RET
TEXT handleSwapUint32Fault(SB), NOSPLIT, $0-0
	RET
TEXT handleSwapUint64Fault(SB), NOSPLIT, $0-0
	RET
TEXT handleCompareAndSwapUint32Fault(SB), NOSPLIT, $0-0
	RET
TEXT handleLoadUint32Fault(SB), NOSPLIT, $0-0
	RET
TEXT handleCheckXstateFault(SB), NOSPLIT, $0-0
	RET

// Saved-handler stubs reached by B (R7) from the original_handler branch.
TEXT testSavedSegv(SB), NOSPLIT, $0-0
	MOVD	$1, R1
	MOVD	R1, ·dispatchResult(SB)
	RET
TEXT testSavedBus(SB), NOSPLIT, $0-0
	MOVD	$2, R1
	MOVD	R1, ·dispatchResult(SB)
	RET
