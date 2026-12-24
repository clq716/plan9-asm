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

// func swizzleOpaqueAVX2NT(dst, src []byte)
//
// dst must be 32-byte aligned; the Go caller splits any unaligned head off
// first. SFENCE orders the weakly ordered stores before the frame is handed to
// another goroutine.
TEXT ·swizzleOpaqueAVX2NT(SB), NOSPLIT, $0-48
	MOVQ    dst_base+0(FP), DI
	MOVQ    dst_len+8(FP), BX
	MOVQ    src_base+24(FP), SI
	MOVQ    src_len+32(FP), CX
	CMPQ    CX, BX
	CMOVQLT CX, BX
	ANDQ    $-32, BX
	JZ      opaqueNTDone

	VMOVDQU  shuffleBGRA<>(SB), Y2
	VPCMPEQD Y3, Y3, Y3
	VPSLLD   $24, Y3, Y3
	XORQ     AX, AX

	MOVQ BX, DX
	ANDQ $-128, DX
	JZ   opaqueNTTail

opaqueNTBlock:
	VMOVDQU  (SI)(AX*1), Y0
	VMOVDQU  32(SI)(AX*1), Y1
	VMOVDQU  64(SI)(AX*1), Y4
	VMOVDQU  96(SI)(AX*1), Y5
	VPSHUFB  Y2, Y0, Y0
	VPSHUFB  Y2, Y1, Y1
	VPSHUFB  Y2, Y4, Y4
	VPSHUFB  Y2, Y5, Y5
	VPOR     Y3, Y0, Y0
	VPOR     Y3, Y1, Y1
	VPOR     Y3, Y4, Y4
	VPOR     Y3, Y5, Y5
	VMOVNTDQ Y0, (DI)(AX*1)
	VMOVNTDQ Y1, 32(DI)(AX*1)
	VMOVNTDQ Y4, 64(DI)(AX*1)
	VMOVNTDQ Y5, 96(DI)(AX*1)
	ADDQ     $128, AX
	CMPQ     AX, DX
	JLT      opaqueNTBlock

opaqueNTTail:
	CMPQ AX, BX
	JGE  opaqueNTEnd

opaqueNTTailLoop:
	VMOVDQU  (SI)(AX*1), Y0
	VPSHUFB  Y2, Y0, Y0
	VPOR     Y3, Y0, Y0
	VMOVNTDQ Y0, (DI)(AX*1)
	ADDQ     $32, AX
	CMPQ     AX, BX
	JLT      opaqueNTTailLoop

opaqueNTEnd:
	SFENCE
	VZEROUPPER

opaqueNTDone:
	RET
