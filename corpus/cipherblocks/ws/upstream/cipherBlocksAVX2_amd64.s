//go:build !purego

#include "textflag.h"

// func cipherBlocksAVX2(p []byte, key uint32)
//
// Same as above with two 32-byte vectors per iteration; the 16-byte remainder
// uses the low half of the broadcast register.
TEXT ·cipherBlocksAVX2(SB), NOSPLIT, $0-28
	MOVQ         p_base+0(FP), AX
	MOVQ         p_len+8(FP), BX
	MOVL         key+24(FP), DX
	MOVD         DX, X2
	VPBROADCASTD X2, Y2
	MOVQ         BX, CX
	SHRQ         $6, CX
	JZ           tail

loop64:
	VMOVDQU (AX), Y0
	VMOVDQU 32(AX), Y1
	VPXOR   Y2, Y0, Y0
	VPXOR   Y2, Y1, Y1
	VMOVDQU Y0, (AX)
	VMOVDQU Y1, 32(AX)
	ADDQ    $64, AX
	DECQ    CX
	JNZ     loop64

tail:
	ANDQ $63, BX
	JZ   done

loop16:
	VMOVDQU (AX), X0
	VPXOR   X2, X0, X0
	VMOVDQU X0, (AX)
	ADDQ    $16, AX
	SUBQ    $16, BX
	JNZ     loop16

done:
	VZEROUPPER
	RET
