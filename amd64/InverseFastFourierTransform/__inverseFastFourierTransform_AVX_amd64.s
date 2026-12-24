#include "textflag.h"

// const_negate_imaginary_y is const_negate_imaginary for a YMM register, so 2
// complex numbers instead of 4
DATA const_negate_imaginary_y<>+0(SB)/8,  $0x0000000000000000
DATA const_negate_imaginary_y<>+8(SB)/8,  $0x8000000000000000
DATA const_negate_imaginary_y<>+16(SB)/8, $0x0000000000000000
DATA const_negate_imaginary_y<>+24(SB)/8, $0x8000000000000000
GLOBL const_negate_imaginary_y<>(SB), (RODATA+NOPTR), $32

// const_negate_all_y is const_negate_all for a YMM register
DATA const_negate_all_y<>+0(SB)/8,  $0x8000000000000000
DATA const_negate_all_y<>+8(SB)/8,  $0x8000000000000000
DATA const_negate_all_y<>+16(SB)/8, $0x8000000000000000
DATA const_negate_all_y<>+24(SB)/8, $0x8000000000000000
GLOBL const_negate_all_y<>(SB), (RODATA+NOPTR), $32

// const_one_over_4096_y is const_one_over_4096 for a YMM register
DATA const_one_over_4096_y<>+0(SB)/8,  $0x3F30000000000000
DATA const_one_over_4096_y<>+8(SB)/8,  $0x3F30000000000000
DATA const_one_over_4096_y<>+16(SB)/8, $0x3F30000000000000
DATA const_one_over_4096_y<>+24(SB)/8, $0x3F30000000000000
GLOBL const_one_over_4096_y<>(SB), (RODATA+NOPTR), $32

// func __inverseFastFourierTransform_AVX(dst, src []complex128)
//
// The inverse of __fastFourierTransform_AVX, for CPUs that have AVX but not
// FMA3. PASS1 is exactly the same as PASS1_INVERSE_AVXFMA since there is no
// FMA in it
//
// PASS4 is where this one is different. Without FMA there is no
// VFMSUBADD231PD, and VADDSUBPD only goes the one way (subtract on the real
// half, add on the imaginary half). So instead we conjugate the twiddle
// factors in registers by flipping the sign of their imaginary halves, and
// then do the exact same multiply as the forward AVX version
//
// For w1 that takes one more VXORPD than the forward version. For w2 and w3 it
// doesn't cost anything extra:
//
//   conj(w2) = (w2.real, -w2.imag)
//   conj(w3) = conj(-i * w2) = i * conj(w2) = (w2.imag, w2.real)
//
// So conj(w3) is just the two halves of w2 the other way around, with no sign
// flip at all. The forward version flips the sign of w2.real to get w3, and
// this flips the sign of w2.imag to get conj(w2) instead
TEXT ·__inverseFastFourierTransform_AVX(SB), NOSPLIT, $0-48
  MOVQ dst_base+0(FP),  DI // Load the pointer of dst into DI
  MOVQ src_base+24(FP), SI // Load the pointer of src into SI
  MOVQ dst_len+8(FP),   AX // Load the length of dst into AX, this is n

  VMOVUPD const_negate_imaginary_y<>(SB), Y12 // Load the imaginary sign mask into Y12
  VMOVUPD const_one_over_4096_y<>(SB),    Y13 // Load 1/n into every float64 of Y13, PASS1 scales src by it

  LEAQ ·fourierScatter4096(SB), BX // Point BX at the start of the bit reversal table

  MOVQ AX, R9  // Copy n into R9
  SHLQ $2, R9  // R9 = n*4, the byte distance to a quarter of the way through src
  MOVQ R9, R8  // Copy n*4 into R8
  ADDQ R9, R8  // R8 = n*8, the byte distance to halfway through src
  MOVQ R8, R10 // Copy n*8 into R10
  ADDQ R9, R10 // R10 = n*12, the byte distance to three quarters of the way through src

  MOVQ AX, CX  // Copy n into CX, this is our loop counter
  SHRQ $3, CX  // Shift right by 3 to divide by 8, so n/8 loops (512)

  // PASS1 is exactly the same as PASS1_INVERSE_AVXFMA
  PASS1_INVERSE_AVX:
    VMULPD (SI),        Y13, Y0 // Load a0 for q0 and q1 and multiply it by 1/n, stored in Y0
    VMULPD (SI)(R8*1),  Y13, Y1 // Load a1 times 1/n into Y1, from halfway through src
    VMULPD (SI)(R9*1),  Y13, Y2 // Load a2 times 1/n into Y2, from a quarter of the way through src
    VMULPD (SI)(R10*1), Y13, Y3 // Load a3 times 1/n into Y3, from three quarters of the way through src

    VADDPD Y1, Y0, Y4 // b0 = a0 + a1, stored in Y4
    VSUBPD Y1, Y0, Y5 // b1 = a0 - a1, stored in Y5
    VADDPD Y3, Y2, Y6 // b2 = a2 + a3, stored in Y6
    VSUBPD Y3, Y2, Y7 // b3 = a2 - a3, stored in Y7

    VPERMILPD $0x5, Y7, Y7 // Swap the halves of b3
    VXORPD    Y12,  Y7, Y7 // Flip the sign of the new imaginary half. Y7 is now -i * b3

    VADDPD Y6, Y4, Y8  // c0 = b0 + b2, stored in Y8
    VSUBPD Y7, Y5, Y9  // c1 = b1 - (-i * b3), which is b1 + i*b3, stored in Y9
    VSUBPD Y6, Y4, Y10 // c2 = b0 - b2, stored in Y10
    VADDPD Y7, Y5, Y11 // c3 = b1 + (-i * b3), which is b1 - i*b3, stored in Y11

    VPERM2F128 $0x20, Y9,  Y8,  Y0 // Y0 = [c0(q0), c1(q0)]
    VPERM2F128 $0x20, Y11, Y10, Y1 // Y1 = [c2(q0), c3(q0)]
    VPERM2F128 $0x31, Y9,  Y8,  Y2 // Y2 = [c0(q1), c1(q1)]
    VPERM2F128 $0x31, Y11, Y10, Y3 // Y3 = [c2(q1), c3(q1)]

    MOVL 0(BX), R11           // Load the dst byte offset for q0 into R11
    MOVL 4(BX), R12           // Load the dst byte offset for q1 into R12
    VMOVUPD Y0, (DI)(R11*1)   // Store the first half of q0 at dst + R11
    VMOVUPD Y1, 32(DI)(R11*1) // Store the second half of q0 32 bytes after that
    VMOVUPD Y2, (DI)(R12*1)   // Store the first half of q1 at dst + R12
    VMOVUPD Y3, 32(DI)(R12*1) // Store the second half of q1 32 bytes after that

    ADDQ $32, SI           // Add 32 (2 * 16) to SI. This moves src forward by 2 complex numbers
    ADDQ $8,  BX           // Add 8 (2 * 4) to BX. This moves the scatter table forward by 2 entries
    SUBQ $1,  CX           // Subtract 1 from the CX loop counter
    JNZ  PASS1_INVERSE_AVX // If CX is not zero then jump back to the start of PASS1_INVERSE_AVX

  LEAQ    ·fourierTwiddles4096(SB), BX  // Point BX at the start of the twiddle table
  VMOVUPD const_negate_all_y<>(SB),  Y15 // Load the sign mask for every float64 into Y15, used to conjugate the twiddles

  MOVQ dst_len+8(FP), DX  // Load n into DX again
  SHLQ $4,            DX  // DX = n*16, the size of dst in bytes
  LEAQ (DI)(DX*1),    AX  // AX = the address right after the end of dst
  SHRQ $2,            DX  // DX = n*4, which is h in bytes on the last pass
  MOVQ $64,           R12 // R12 is h in bytes, starting at 4 * 16 = 64

  PASS4_INVERSE_AVX:
    LEAQ (R12)(R12*2), R13 // R13 = 3h in bytes, the distance from a to d
    MOVQ DI,           R8  // R8 is the start of the current block, start at the beginning of dst

    BLOCK_INVERSE_AVX:
      MOVQ R8,  R10 // R10 points at a, start at the beginning of the block
      MOVQ BX,  R9  // R9 points at w1, start over at the top of this pass in the twiddle table
      MOVQ R12, SI  // SI counts down the bytes of j left in this block, starting at h

      BUTTERFLY_INVERSE_AVX:
        VMOVUPD   (R9),         Y0 // Load w1 for j and j+1 into Y0
        VMOVDDUP  Y0,           Y4 // Y4 = (w1.real, w1.real), the real half of conj(w1)
        VPERMILPD $0xF,     Y0, Y5 // Y5 = (w1.imag, w1.imag)
        VXORPD    Y15,      Y5, Y5 // Y5 = (-w1.imag, -w1.imag), the imaginary half of conj(w1)
        VMOVUPD   (R9)(R12*1),  Y0 // Load w2 for j and j+1 into Y0
        VMOVDDUP  Y0,           Y6 // Y6 = (w2.real, w2.real), the real half of conj(w2) and the imaginary half of conj(w3)
        VPERMILPD $0xF,     Y0, Y7 // Y7 = (w2.imag, w2.imag), the real half of conj(w3)
        VXORPD    Y15,      Y7, Y8 // Y8 = (-w2.imag, -w2.imag), the imaginary half of conj(w2)

        VMOVUPD (R10),        Y0 // Load a for j and j+1 into Y0
        VMOVUPD (R10)(R12*1), Y1 // Load b into Y1, h bytes after a
        VMOVUPD (R10)(R12*2), Y2 // Load c into Y2, 2h bytes after a
        VMOVUPD (R10)(R13*1), Y3 // Load d into Y3, 3h bytes after a

        // Same multiply as BUTTERFLY_AVX, with conj(w1) split across Y4 and Y5
        VPERMILPD $0x5, Y1,  Y9  // Y9 = b swapped
        VPERMILPD $0x5, Y3,  Y10 // Y10 = d swapped
        VMULPD    Y5,   Y9,  Y9  // Y9 = swapped b * -w1.imag
        VMULPD    Y5,   Y10, Y10 // Y10 = swapped d * -w1.imag
        VMULPD    Y4,   Y1,  Y1  // Y1 = b * w1.real, overwriting b
        VMULPD    Y4,   Y3,  Y3  // Y3 = d * w1.real, overwriting d
        VADDSUBPD Y9,   Y1,  Y9  // Y9 = Y1 -/+ Y9, which is conj(w1)*b
        VADDSUBPD Y10,  Y3,  Y10 // Y10 = Y3 -/+ Y10, which is conj(w1)*d

        VADDPD Y9,  Y0, Y11 // Y11 = a' = a + conj(w1)*b
        VSUBPD Y9,  Y0, Y12 // Y12 = b' = a - conj(w1)*b
        VADDPD Y10, Y2, Y13 // Y13 = c' = c + conj(w1)*d
        VSUBPD Y10, Y2, Y14 // Y14 = d' = c - conj(w1)*d

        VPERMILPD $0x5, Y13, Y0  // Y0 = c' swapped
        VPERMILPD $0x5, Y14, Y1  // Y1 = d' swapped
        VMULPD    Y8,   Y0,  Y0  // Y0 = swapped c' * -w2.imag, the imaginary half of conj(w2)
        VMULPD    Y6,   Y1,  Y1  // Y1 = swapped d' * w2.real, the imaginary half of conj(w3)
        VMULPD    Y6,   Y13, Y13 // Y13 = c' * w2.real, overwriting c'. w2.real is the real half of conj(w2)
        VMULPD    Y7,   Y14, Y14 // Y14 = d' * w2.imag, overwriting d'. w2.imag is the real half of conj(w3)
        VADDSUBPD Y0,   Y13, Y0  // Y0 = Y13 -/+ Y0, which is conj(w2)*c'
        VADDSUBPD Y1,   Y14, Y1  // Y1 = Y14 -/+ Y1, which is conj(w3)*d'

        VADDPD Y0, Y11, Y2  // Y2 = A = a' + conj(w2)*c'
        VADDPD Y1, Y12, Y3  // Y3 = B = b' + conj(w3)*d'
        VSUBPD Y0, Y11, Y9  // Y9 = C = a' - conj(w2)*c'
        VSUBPD Y1, Y12, Y10 // Y10 = D = b' - conj(w3)*d'

        VMOVUPD Y2,  (R10)        // Store A where a came from
        VMOVUPD Y3,  (R10)(R12*1) // Store B where b came from
        VMOVUPD Y9,  (R10)(R12*2) // Store C where c came from
        VMOVUPD Y10, (R10)(R13*1) // Store D where d came from

        ADDQ $32, R9               // Add 32 (2 * 16) to R9. This moves the twiddle pointer forward by 2 entries
        ADDQ $32, R10              // Add 32 (2 * 16) to R10. This moves forward by 2 points
        SUBQ $32, SI               // Subtract 32 from SI since we just did 2 values of j
        JNZ  BUTTERFLY_INVERSE_AVX // If SI is not zero then jump back to BUTTERFLY_INVERSE_AVX

      LEAQ (R8)(R12*4), R8   // Move R8 forward by 4h to the start of the next block
      CMPQ R8,          AX   // Compare R8 against the end of dst
      JCS  BLOCK_INVERSE_AVX // If R8 is below the end of dst then jump back to BLOCK_INVERSE_AVX

    LEAQ (BX)(R12*2), BX   // Move BX forward by 2h entries to where the next pass's twiddles start
    SHLQ $2,          R12  // Multiply h by 4 for the next pass
    CMPQ R12,         DX   // Compare the new h against h for the last pass
    JLS  PASS4_INVERSE_AVX // If it is less than or the same then jump back to PASS4_INVERSE_AVX

  VZEROUPPER // Zero the upper bits of the vector registers before going back to Go, see the forward AVX512 version
  RET        // We are done, return
