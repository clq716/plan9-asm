//go:build amd64

#include "textflag.h"

// Hand-written AVX2 kernels for the packed 4-bit code dot products of the
// 4-bit rotational quantizer. The nibbles are unpacked in registers (VPAND /
// VPSRLW+VPAND) and fed into VPMADDUBSW + VPMADDWD accumulation, so the
// packed codes never round-trip through a scratch buffer.
//
// VPMADDUBSW multiplies unsigned by signed bytes with saturating pair sums.
// The query codes (<= 255) go in the unsigned operand and the nibbles
// (<= 15) in the signed operand, so pair sums are bounded by 2*255*15 = 7650
// < 32767 and never saturate. Results are exact integer sums, identical to
// the pure Go fallbacks (including uint32 wraparound behavior).

DATA nibbleByteMask<>+0x00(SB)/1, $0x0f
GLOBL nibbleByteMask<>(SB), RODATA|NOPTR, $1

// func dotNibbleNibbleVNNI512Asm(a, b *byte, n int) uint32
TEXT ·dotNibbleNibbleVNNI512Asm(SB), NOSPLIT, $0-28
    MOVQ a+0(FP), SI
    MOVQ b+8(FP), DI
    MOVQ n+16(FP), DX
    VPBROADCASTB nibbleByteMask<>(SB), Z13
    VPXORD Z0, Z0, Z0          // lo-plane accumulator (even block)
    VPXORD Z1, Z1, Z1          // hi-plane accumulator (even block)
    VPXORD Z20, Z20, Z20       // lo-plane accumulator (odd block)
    VPXORD Z21, Z21, Z21       // hi-plane accumulator (odd block)
    MOVQ DX, CX
    SHRQ $7, CX
    JZ nnv_tail64

nnv_loop128:
    VMOVDQU64 (SI), Z2         // a[0:64]
    VMOVDQU64 (DI), Z5         // b[0:64]
    VPANDD Z13, Z2, Z3         // lo(a)
    VPSRLW $4, Z2, Z4
    VPANDD Z13, Z4, Z4         // hi(a)
    VPANDD Z13, Z5, Z6         // lo(b)
    VPSRLW $4, Z5, Z7
    VPANDD Z13, Z7, Z7         // hi(b)
    VPDPBUSD Z6, Z3, Z0        // lo(a) unsigned * lo(b) signed, both <= 15
    VPDPBUSD Z7, Z4, Z1
    VMOVDQU64 64(SI), Z8       // a[64:128]
    VMOVDQU64 64(DI), Z11      // b[64:128]
    VPANDD Z13, Z8, Z9
    VPSRLW $4, Z8, Z10
    VPANDD Z13, Z10, Z10
    VPANDD Z13, Z11, Z12
    VPSRLW $4, Z11, Z14
    VPANDD Z13, Z14, Z14
    VPDPBUSD Z12, Z9, Z20
    VPDPBUSD Z14, Z10, Z21
    ADDQ $128, SI
    ADDQ $128, DI
    DECQ CX
    JNZ nnv_loop128

nnv_tail64:
    TESTQ $64, DX
    JZ nnv_tail_mask
    VMOVDQU64 (SI), Z2
    VMOVDQU64 (DI), Z5
    VPANDD Z13, Z2, Z3
    VPSRLW $4, Z2, Z4
    VPANDD Z13, Z4, Z4
    VPANDD Z13, Z5, Z6
    VPSRLW $4, Z5, Z7
    VPANDD Z13, Z7, Z7
    VPDPBUSD Z6, Z3, Z0
    VPDPBUSD Z7, Z4, Z1
    ADDQ $64, SI
    ADDQ $64, DI

nnv_tail_mask:
    MOVQ DX, CX
    ANDQ $63, CX
    JZ nnv_reduce
    MOVQ $-1, AX
    BZHIQ CX, AX, AX
    KMOVQ AX, K1
    VMOVDQU8.Z (SI), K1, Z2    // masked-off bytes unpack to nibble 0
    VMOVDQU8.Z (DI), K1, Z5
    VPANDD Z13, Z2, Z3
    VPSRLW $4, Z2, Z4
    VPANDD Z13, Z4, Z4
    VPANDD Z13, Z5, Z6
    VPSRLW $4, Z5, Z7
    VPANDD Z13, Z7, Z7
    VPDPBUSD Z6, Z3, Z20
    VPDPBUSD Z7, Z4, Z21

nnv_reduce:
    VPADDD Z1, Z0, Z0
    VPADDD Z21, Z20, Z20
    VPADDD Z20, Z0, Z0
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
