//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

// asmdecl treats a trailing D as an 8-byte operand. VPBROADCASTL is
// VPBROADCASTD, so a 4-byte stack slot still type-checks.
#define VPBROADCASTL(src, dst) VPBROADCASTD src, dst

#define subInt32AVX2x32(baseAddr, offset) \
    VMOVDQU offset+0(baseAddr), Y1      \
    VMOVDQU offset+32(baseAddr), Y2     \
    VMOVDQU offset+64(baseAddr), Y3     \
    VMOVDQU offset+96(baseAddr), Y4     \
    VPSUBD Y0, Y1, Y1                   \
    VPSUBD Y0, Y2, Y2                   \
    VPSUBD Y0, Y3, Y3                   \
    VPSUBD Y0, Y4, Y4                   \
    VMOVDQU Y1, offset+0(baseAddr)      \
    VMOVDQU Y2, offset+32(baseAddr)     \
    VMOVDQU Y3, offset+64(baseAddr)     \
    VMOVDQU Y4, offset+96(baseAddr)

// func blockSubInt32AVX2(block *[blockSize]int32, value int32)
TEXT ·blockSubInt32AVX2(SB), NOSPLIT, $0-12
    MOVQ block+0(FP), AX
    VPBROADCASTL(value+8(FP), Y0)
    subInt32AVX2x32(AX, 0)
    subInt32AVX2x32(AX, 128)
    subInt32AVX2x32(AX, 256)
    subInt32AVX2x32(AX, 384)
    VZEROUPPER
    RET
