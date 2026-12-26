#include "textflag.h"

// func convertGray(dst *float64, src *byte, n int)
TEXT ·convertGray(SB), NOSPLIT, $0-24
	MOVQ  dst+0(FP), DI
	MOVQ  src+8(FP), SI
	MOVQ  n+16(FP), CX
	TESTQ CX, CX
	JZ    grayDone

grayLoop:
	MOVBLZX      (SI), AX
	IMULL        $0x101, AX
	VCVTSI2SDL   AX, X0, X0
	VBROADCASTSD X0, Y0
	VMOVUPD      Y0, (DI)
	INCQ         SI
	ADDQ         $32, DI
	DECQ         CX
	JNZ          grayLoop

grayDone:
	VZEROUPPER
	RET
