//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

#define subInt64AVX2x32(baseAddr, offset) \
    VMOVDQU offset+0(baseAddr), Y1      \
    VMOVDQU offset+32(baseAddr), Y2     \
    VMOVDQU offset+64(baseAddr), Y3     \
    VMOVDQU offset+96(baseAddr), Y4     \
    VMOVDQU offset+128(baseAddr), Y5    \
    VMOVDQU offset+160(baseAddr), Y6    \
    VMOVDQU offset+192(baseAddr), Y7    \
    VMOVDQU offset+224(baseAddr), Y8    \
    VPSUBQ Y0, Y1, Y1                   \
    VPSUBQ Y0, Y2, Y2                   \
    VPSUBQ Y0, Y3, Y3                   \
    VPSUBQ Y0, Y4, Y4                   \
    VPSUBQ Y0, Y5, Y5                   \
    VPSUBQ Y0, Y6, Y6                   \
    VPSUBQ Y0, Y7, Y7                   \
    VPSUBQ Y0, Y8, Y8                   \
    VMOVDQU Y1, offset+0(baseAddr)      \
    VMOVDQU Y2, offset+32(baseAddr)     \
    VMOVDQU Y3, offset+64(baseAddr)     \
    VMOVDQU Y4, offset+96(baseAddr)     \
    VMOVDQU Y5, offset+128(baseAddr)    \
    VMOVDQU Y6, offset+160(baseAddr)    \
    VMOVDQU Y7, offset+192(baseAddr)    \
    VMOVDQU Y8, offset+224(baseAddr)

// func blockSubInt64AVX2(block *[blockSize]int64, value int64)
TEXT ·blockSubInt64AVX2(SB), NOSPLIT, $0-16
    MOVQ block+0(FP), AX
    VPBROADCASTQ value+8(FP), Y0
    subInt64AVX2x32(AX, 0)
    subInt64AVX2x32(AX, 256)
    subInt64AVX2x32(AX, 512)
    subInt64AVX2x32(AX, 768)
    VZEROUPPER
    RET
