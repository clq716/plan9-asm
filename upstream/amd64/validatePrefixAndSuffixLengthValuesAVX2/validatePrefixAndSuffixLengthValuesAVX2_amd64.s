//go:build !purego && (!goexperiment.simd || go1.27)

#include "funcdata.h"
#include "textflag.h"

// func validatePrefixAndSuffixLengthValuesAVX2(prefix, suffix []int32, maxLength int) (totalPrefixLength, totalSuffixLength int, ok bool)
TEXT ·validatePrefixAndSuffixLengthValuesAVX2(SB), NOSPLIT, $0-73
    MOVQ prefix_base+0(FP), AX
    MOVQ suffix_base+24(FP), BX
    MOVQ suffix_len+32(FP), CX
    MOVQ maxLength+48(FP), DX

    XORQ SI, SI
    XORQ DI, DI // lastValueLength
    XORQ R8, R8
    XORQ R9, R9
    XORQ R10, R10 // totalPrefixLength
    XORQ R11, R11 // totalSuffixLength
    XORQ R12, R12 // ok

    CMPQ CX, $8
    JB test

    MOVQ CX, R13
    SHRQ $3, R13
    SHLQ $3, R13

    VPXOR X0, X0, X0 // lastValueLengths
    VPXOR X1, X1, X1 // totalPrefixLengths
    VPXOR X2, X2, X2 // totalSuffixLengths
    VPXOR X3, X3, X3 // negative prefix length sentinels
    VPXOR X4, X4, X4 // negative suffix length sentinels
    VPXOR X5, X5, X5 // prefix length overflow sentinels
    VPXOR X11, X11, X11 // sticky sign bits of the lane sums
    VMOVDQU ·rotateLeft32(SB), Y6

loopAVX2:
    VMOVDQU (AX)(SI*4), Y7 // p
    VMOVDQU (BX)(SI*4), Y8 // n

    VPADDD Y7, Y1, Y1
    VPADDD Y8, Y2, Y2
    // Lane totals are int32. Reaching 2^31 sets the sign bit, and a later
    // add can clear that bit, so retain every intermediate sign bit. A set
    // bit means the lanes no longer hold the full total.
    VPOR Y1, Y11, Y11
    VPOR Y2, Y11, Y11

    VPOR Y7, Y3, Y3
    VPOR Y8, Y4, Y4

    VPADDD Y7, Y8, Y9 // p + n
    // prefix[i] must be <= the length of value i-1. Rotate the current
    // lengths left by one lane, then put the previous block's last length
    // in lane 0. Y0 holds that block (zero before the first block); its
    // lane 7 is the last length.
    VPERMD Y9, Y6, Y10
    VPERMD Y0, Y6, Y12
    VPBLENDD $1, Y12, Y10, Y10
    VPCMPGTD Y10, Y7, Y10 // prefix > previous length?
    VPOR Y10, Y5, Y5

    VMOVDQU Y9, Y0
    ADDQ $8, SI
    CMPQ SI, R13
    JNE loopAVX2

    // If any of the sentinel values has its most significant bit set then one
    // of the values was negative or one of the prefixes was greater than the
    // length of the previous value, return false.
    VPOR Y4, Y3, Y3
    VPOR Y5, Y3, Y3
    VMOVMSKPS Y3, R13
    CMPQ R13, $0
    JNE done

    // A lane sum reached 2^31. Leave ok unset so the scalar check adds the
    // lengths in 64-bit registers. This also covers a lane that wraps past
    // 2^32 back to 0: the sign bit was set on the way through 2^31.
    VMOVMSKPS Y11, R13
    CMPQ R13, $0
    JNE done

    // Last value length for the scalar tail. Nonnegative int32 lengths add
    // to less than 2^32, so the zero-extended bit pattern is the full length.
    VEXTRACTI128 $1, Y0, X12
    VPEXTRD $3, X12, DI

    // Each lane is in [0, 2^31). Sum the eight lanes in 64-bit registers so
    // a total at or above 2^31 is preserved.
    VEXTRACTI128 $1, Y1, X10
    VPMOVZXDQ X1, Y12
    VPMOVZXDQ X10, Y13
    VPADDQ Y13, Y12, Y12
    VPERM2I128 $1, Y12, Y12, Y13
    VPADDQ Y13, Y12, Y12
    VPSHUFD $0x4E, X12, X13
    VPADDQ X13, X12, X12
    MOVQ X12, R10

    VEXTRACTI128 $1, Y2, X10
    VPMOVZXDQ X2, Y12
    VPMOVZXDQ X10, Y13
    VPADDQ Y13, Y12, Y12
    VPERM2I128 $1, Y12, Y12, Y13
    VPADDQ Y13, Y12, Y12
    VPSHUFD $0x4E, X12, X13
    VPADDQ X13, X12, X12
    MOVQ X12, R11

    JMP test
loop:
    MOVLQSX (AX)(SI*4), R8
    MOVLQSX (BX)(SI*4), R9

    CMPQ R8, $0 // p < 0 ?
    JL done

    CMPQ R9, $0 // n < 0 ?
    JL done

    CMPQ R8, DI // p > lastValueLength ?
    JG done

    ADDQ R8, R10
    ADDQ R9, R11
    // Previous length for the next value is this value's length, not the
    // sum of every length seen so far.
    MOVQ R8, DI
    ADDQ R9, DI

    INCQ SI
test:
    CMPQ SI, CX
    JNE loop

    CMPQ R11, DX // totalSuffixLength > maxLength ?
    JG done

    MOVB $1, R12
done:
    MOVQ R10, totalPrefixLength+56(FP)
    MOVQ R11, totalSuffixLength+64(FP)
    MOVB R12, ok+72(FP)
    RET
