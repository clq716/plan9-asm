//go:build linux && amd64

#include "textflag.h"

// callSignalHandler(sig int32, info *byte, uctx *byte) int
TEXT ·callSignalHandler(SB), NOSPLIT, $0-32
	MOVL	sig+0(FP), DI
	MOVQ	info+8(FP), SI
	MOVQ	uctx+16(FP), DX
	CALL	·signalHandler(SB)
	MOVQ	$0, ret+24(FP)
	RET

TEXT ·initSupport(SB), NOSPLIT, $0-0
	LEAQ	handleMemcpyFault(SB), AX
	MOVQ	AX, ·faultMemcpy(SB)
	LEAQ	handleMemclrFault(SB), AX
	MOVQ	AX, ·faultMemclr(SB)
	LEAQ	handleSwapUint32Fault(SB), AX
	MOVQ	AX, ·faultSwapUint32(SB)
	LEAQ	handleSwapUint64Fault(SB), AX
	MOVQ	AX, ·faultSwapUint64(SB)
	LEAQ	handleCompareAndSwapUint32Fault(SB), AX
	MOVQ	AX, ·faultCASUint32(SB)
	LEAQ	handleLoadUint32Fault(SB), AX
	MOVQ	AX, ·faultLoadUint32(SB)
	LEAQ	handleCheckXstateFault(SB), AX
	MOVQ	AX, ·faultCheckXstate(SB)
	LEAQ	testSavedSegv(SB), AX
	MOVQ	AX, ·savedSigSegVHandler(SB)
	LEAQ	testSavedBus(SB), AX
	MOVQ	AX, ·savedSigBusHandler(SB)
	RET

// Fault-handler stubs whose addresses signalHandler writes into REG_IP.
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

// Saved-handler stubs reached by JMP from the original_handler branch.
TEXT testSavedSegv(SB), NOSPLIT, $0-0
	MOVQ	$1, ·dispatchResult(SB)
	RET
TEXT testSavedBus(SB), NOSPLIT, $0-0
	MOVQ	$2, ·dispatchResult(SB)
	RET
