//go:build amd64

#include "textflag.h"

// func l2ByteVNNI512Asm(a, b *byte, n int) uint32
TEXT ·l2ByteVNNI512Asm(SB), NOSPLIT, $0-28
    MOVQ a+0(FP), SI
    MOVQ b+8(FP), DI
    MOVQ n+16(FP), DX
    VPXORD Z0, Z0, Z0          // squared-diff accumulators
    VPXORD Z1, Z1, Z1
    VPXORD Z20, Z20, Z20       // correction accumulators (-128*sum d)
    VPXORD Z21, Z21, Z21
    MOVQ $0x8080808080808080, AX
    VPBROADCASTQ AX, Z4
    MOVQ DX, CX
    SHRQ $7, CX
    JZ lv512_tail64

lv512_loop128:
    VMOVDQU64 (SI), Z6         // a[0:64]
    VMOVDQU64 (DI), Z7         // b[0:64]
    VPMAXUB Z7, Z6, Z8
    VPMINUB Z7, Z6, Z9
    VPSUBB Z9, Z8, Z8          // d = |a-b|
    VPXORD Z4, Z8, Z9          // d-128 as s8
    VPDPBUSD Z9, Z8, Z0        // += d * (d-128)
    VPDPBUSD Z4, Z8, Z20       // += d * -128
    VMOVDQU64 64(SI), Z11      // a[64:128]
    VMOVDQU64 64(DI), Z12      // b[64:128]
    VPMAXUB Z12, Z11, Z13
    VPMINUB Z12, Z11, Z14
    VPSUBB Z14, Z13, Z13
    VPXORD Z4, Z13, Z14
    VPDPBUSD Z14, Z13, Z1
    VPDPBUSD Z4, Z13, Z21
    ADDQ $128, SI
    ADDQ $128, DI
    DECQ CX
    JNZ lv512_loop128

lv512_tail64:
    TESTQ $64, DX
    JZ lv512_tail_mask
    VMOVDQU64 (SI), Z6
    VMOVDQU64 (DI), Z7
    VPMAXUB Z7, Z6, Z8
    VPMINUB Z7, Z6, Z9
    VPSUBB Z9, Z8, Z8
    VPXORD Z4, Z8, Z9
    VPDPBUSD Z9, Z8, Z0
    VPDPBUSD Z4, Z8, Z20
    ADDQ $64, SI
    ADDQ $64, DI

lv512_tail_mask:
    MOVQ DX, CX
    ANDQ $63, CX
    JZ lv512_reduce
    MOVQ $-1, AX
    BZHIQ CX, AX, AX
    KMOVQ AX, K1
    VMOVDQU8.Z (SI), K1, Z6    // masked-off bytes: a=b=0 so d=0
    VMOVDQU8.Z (DI), K1, Z7
    VPMAXUB Z7, Z6, Z8
    VPMINUB Z7, Z6, Z9
    VPSUBB Z9, Z8, Z8
    VPXORD Z4, Z8, Z9
    VPDPBUSD Z9, Z8, Z1
    VPDPBUSD Z4, Z8, Z21

lv512_reduce:
    VPADDD Z1, Z0, Z0
    VPADDD Z21, Z20, Z20
    VPSUBD Z20, Z0, Z0         // l2 = acc - corr, per int32 lane
    VEXTRACTI64X4 $1, Z0, Y1
    VPADDD Y1, Y0, Y0
    VEXTRACTI128 $1, Y0, X1
    VPADDD X1, X0, X0
    VPSHUFD $0x4E, X0, X1
    VPADDD X1, X0, X0
    VPSHUFD $0xB1, X0, X1
    VPADDD X1, X0, X0
    VMOVD X0, AX
    VZEROUPPER
    MOVL AX, ret+24(FP)
    RET
