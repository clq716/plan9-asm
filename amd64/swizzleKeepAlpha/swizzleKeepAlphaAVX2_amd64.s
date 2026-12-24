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

// func swizzleKeepAlphaAVX2(dst, src []byte)
TEXT ·swizzleKeepAlphaAVX2(SB), NOSPLIT, $0-48
	MOVQ    dst_base+0(FP), DI
	MOVQ    dst_len+8(FP), BX
	MOVQ    src_base+24(FP), SI
	MOVQ    src_len+32(FP), CX
	CMPQ    CX, BX
	CMOVQLT CX, BX
	ANDQ    $-32, BX
	JZ      keepAVX2Done

	VMOVDQU shuffleBGRA<>(SB), Y2
	XORQ    AX, AX

	MOVQ BX, DX
	ANDQ $-128, DX
	JZ   keepAVX2Tail

keepAVX2Block:
	VMOVDQU (SI)(AX*1), Y0
	VMOVDQU 32(SI)(AX*1), Y1
	VMOVDQU 64(SI)(AX*1), Y4
	VMOVDQU 96(SI)(AX*1), Y5
	VPSHUFB Y2, Y0, Y0
	VPSHUFB Y2, Y1, Y1
	VPSHUFB Y2, Y4, Y4
	VPSHUFB Y2, Y5, Y5
	VMOVDQU Y0, (DI)(AX*1)
	VMOVDQU Y1, 32(DI)(AX*1)
	VMOVDQU Y4, 64(DI)(AX*1)
	VMOVDQU Y5, 96(DI)(AX*1)
	ADDQ    $128, AX
	CMPQ    AX, DX
	JLT     keepAVX2Block

keepAVX2Tail:
	CMPQ AX, BX
	JGE  keepAVX2End

keepAVX2TailLoop:
	VMOVDQU (SI)(AX*1), Y0
	VPSHUFB Y2, Y0, Y0
	VMOVDQU Y0, (DI)(AX*1)
	ADDQ    $32, AX
	CMPQ    AX, BX
	JLT     keepAVX2TailLoop

keepAVX2End:
	VZEROUPPER

keepAVX2Done:
	RET
