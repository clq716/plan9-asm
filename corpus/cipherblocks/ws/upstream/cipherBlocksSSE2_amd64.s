//go:build !purego

#include "textflag.h"

// func cipherBlocksSSE2(p []byte, key uint32)
//
// Xors 64 bytes per iteration, four 16-byte vectors against the key broadcast
// to every 32-bit lane, then the remaining 16-byte blocks one at a time. The
// caller guarantees len(p) is a multiple of 16.
TEXT ·cipherBlocksSSE2(SB), NOSPLIT, $0-28
	MOVQ   p_base+0(FP), AX
	MOVQ   p_len+8(FP), BX
	MOVL   key+24(FP), DX
	MOVD   DX, X4
	PSHUFD $0, X4, X4
	MOVQ   BX, CX
	SHRQ   $6, CX
	JZ     tail

loop64:
	MOVOU (AX), X0
	MOVOU 16(AX), X1
	MOVOU 32(AX), X2
	MOVOU 48(AX), X3
	PXOR  X4, X0
	PXOR  X4, X1
	PXOR  X4, X2
	PXOR  X4, X3
	MOVOU X0, (AX)
	MOVOU X1, 16(AX)
	MOVOU X2, 32(AX)
	MOVOU X3, 48(AX)
	ADDQ  $64, AX
	DECQ  CX
	JNZ   loop64

tail:
	ANDQ $63, BX
	JZ   done

loop16:
	MOVOU (AX), X0
	PXOR  X4, X0
	MOVOU X0, (AX)
	ADDQ  $16, AX
	SUBQ  $16, BX
	JNZ   loop16

done:
	RET
