//go:build amd64

#include "textflag.h"

// shuffleBGRA maps every 4-byte group to out[0]=in[2], out[1]=in[1],
// out[2]=in[0], out[3]=in[3]. No index has its high bit set, so the constant
// stays inside the signed range the assembler accepts for an 8-byte DATA word.
// It is duplicated across both 128-bit halves because VPSHUFB shuffles each
// lane independently.
DATA shuffleBGRA<>+0x00(SB)/8, $0x0704050603000102
DATA shuffleBGRA<>+0x08(SB)/8, $0x0F0C0D0E0B08090A
DATA shuffleBGRA<>+0x10(SB)/8, $0x0704050603000102
DATA shuffleBGRA<>+0x18(SB)/8, $0x0F0C0D0E0B08090A
GLOBL shuffleBGRA<>(SB), RODATA|NOPTR, $32

// func swizzleOpaqueSSSE3(dst, src []byte)
TEXT ·swizzleOpaqueSSSE3(SB), NOSPLIT, $0-48
	MOVQ    dst_base+0(FP), DI
	MOVQ    dst_len+8(FP), BX
	MOVQ    src_base+24(FP), SI
	MOVQ    src_len+32(FP), CX
	CMPQ    CX, BX
	CMOVQLT CX, BX
	ANDQ    $-16, BX
	JZ      opaqueSSSE3Done

	MOVOU   shuffleBGRA<>(SB), X2
	PCMPEQL X3, X3
	PSLLL   $24, X3
	XORQ    AX, AX

	MOVQ BX, DX
	ANDQ $-64, DX
	JZ   opaqueSSSE3Tail

opaqueSSSE3Block:
	MOVOU  (SI)(AX*1), X0
	MOVOU  16(SI)(AX*1), X1
	MOVOU  32(SI)(AX*1), X4
	MOVOU  48(SI)(AX*1), X5
	PSHUFB X2, X0
	PSHUFB X2, X1
	PSHUFB X2, X4
	PSHUFB X2, X5
	POR    X3, X0
	POR    X3, X1
	POR    X3, X4
	POR    X3, X5
	MOVOU  X0, (DI)(AX*1)
	MOVOU  X1, 16(DI)(AX*1)
	MOVOU  X4, 32(DI)(AX*1)
	MOVOU  X5, 48(DI)(AX*1)
	ADDQ   $64, AX
	CMPQ   AX, DX
	JLT    opaqueSSSE3Block

opaqueSSSE3Tail:
	CMPQ AX, BX
	JGE  opaqueSSSE3Done

opaqueSSSE3TailLoop:
	MOVOU  (SI)(AX*1), X0
	PSHUFB X2, X0
	POR    X3, X0
	MOVOU  X0, (DI)(AX*1)
	ADDQ   $16, AX
	CMPQ   AX, BX
	JLT    opaqueSSSE3TailLoop

opaqueSSSE3Done:
	RET
