#include "textflag.h"

// func __euclideanDistance32_AVX(a, b []float32) float32
TEXT ·__euclideanDistance32_AVX(SB), NOSPLIT, $48-52
  MOVQ a_len+8(FP),   DX // Load the length of a into the DX register.
  MOVQ a_base+0(FP),  AX // Load the pointer of the first array.
  MOVQ b_base+24(FP), BX // Load the pointer of the second array.

  // We use two accumulator registers here because this loop now processes two
  // independent vector chunks per iteration.
  // Keeping two running sums reduces the dependency chain on a single
  // accumulator register, which gives the CPU more instruction-level
  // parallelism and better hides the latency of the multiply/add work before we
  // combine the partial sums at the end.
  VXORPS Y0, Y0, Y0 // Clear the first accumulator register so it can store the first running partial sum.
  VXORPS Y3, Y3, Y3 // Clear the second accumulator register so it can store the second running partial sum.

  LOOP:
    VMOVUPS 0(AX), Y1  // Load the current 8 float32s from a into the 256-bit register Y1.
    VMOVUPS 0(BX), Y2  // Load the current 8 float32s from b into the 256-bit register Y2.
    VSUBPS  Y1, Y2, Y1 // Subtract the 8 from a from the 8 from b and store the result in Y1.
    VMULPS  Y1, Y1, Y2 // Then square Y1 (the result of the subtraction) and store it in Y2.
    VADDPS  Y2, Y0, Y0 // Then add the result of Y2 into the first accumulator register.
    VMOVUPS 32(AX), Y4 // Load the next 8 float32s from a into the 256-bit register Y4.
    VMOVUPS 32(BX), Y5 // Load the next 8 float32s from b into the 256-bit register Y5.
    VSUBPS  Y4, Y5, Y4 // Subtract the next 8 from a from the next 8 from b and store the result in Y4.
    VMULPS  Y4, Y4, Y5 // Then square Y4 (the result of the subtraction) and store it in Y5.
    VADDPS  Y5, Y3, Y3 // Then add the result of Y5 into the second accumulator register.

    ADDQ $64, AX       // Add 64 (16 * 4) to AX. This moves the pointer forward in a by 16 items for the next SIMD operation to take place.
    ADDQ $64, BX       // Add 64 (16 * 4) to BX. This moves the pointer forward in b by 16 items for the next SIMD operation to take place.

    SUBQ $16, DX       // Subtract 16 from the DX length register since we are now going 16 at a time.
    JNZ LOOP           // If the DX register is not zero then jump to the beginning of the loop again.

  VADDPS Y3, Y0, Y0   // Add the second accumulator register into the first so we have one final accumulated vector.

  // Now we have an accumulator register that looks like [1, 2, 3, 4, 5, 6, 7, 8] and we need to get the sum of those 8 values.
  VHADDPS    Y0, Y0, Y0     // Add pairs, now we have [3, 7, 3, 7, 11, 15, 11, 15].
  VPERM2F128 $1, Y0, Y0, Y1 // Take the high 128 bits and store them in XMM1
  VADDPS     X0, X1, X0     // Add the low 128 bits and the high 128 bits as pairs.
  HADDPS     X0, X0         // Add the horizontal pairs together to get 4 equal values.
  MOVL       X0, ret+48(FP) // Extract the lowest 32 bits of the Y0 register via the low X0 register.
  VZEROUPPER                // Clear the upper bits of the YMM/ZMM registers to avoid AVX-SSE transition penalties.
  RET                       // Return the euclidean distance.
