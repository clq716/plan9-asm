#include "textflag.h"

// rgbshuf 在每个 128 位通道内取出 4 个像素的 RGB
DATA rgbshuf<>+0(SB)/8, $0x0908060504020100
DATA rgbshuf<>+8(SB)/8, $0x808080800e0d0c0a
DATA rgbshuf<>+16(SB)/8, $0x0908060504020100
DATA rgbshuf<>+24(SB)/8, $0x808080800e0d0c0a
GLOBL rgbshuf<>(SB), RODATA|NOPTR, $32

// func rgbFromRGBA(dst, src *byte, n int)
TEXT ·rgbFromRGBA(SB), NOSPLIT, $0-24
	MOVQ    dst+0(FP), DI
	MOVQ    src+8(FP), SI
	MOVQ    n+16(FP), CX
	VMOVDQU rgbshuf<>(SB), Y1

rgbLoop:
	VMOVDQU      (SI), Y0
	VPSHUFB      Y1, Y0, Y0
	VMOVDQU      X0, (DI)
	VEXTRACTI128 $1, Y0, X2
	VMOVDQU      X2, 12(DI)
	ADDQ         $32, SI
	ADDQ         $24, DI
	SUBQ         $8, CX
	JNZ          rgbLoop
	VZEROUPPER
	RET
