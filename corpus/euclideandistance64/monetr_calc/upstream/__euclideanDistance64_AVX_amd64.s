#include "textflag.h"

// func __euclideanDistance64_AVX(a, b []float64) float64
TEXT ·__euclideanDistance64_AVX(SB), NOSPLIT, $48-56
  MOVQ a_len+8(FP),   DX // Load the length of a into the DX register.
  MOVQ a_base+0(FP),  AX // Load the pointer of the first array.
  MOVQ b_base+24(FP), BX // Load the pointer of the second array.

  // We use two accumulator registers here because this loop now processes two
  // independent vector chunks per iteration.
  // Keeping two running sums reduces the dependency chain on a single
  // accumulator register, which gives the CPU more instruction-level
  // parallelism and better hides the latency of the multiply/add work before we
  // combine the partial sums at the end.
  VXORPD Y0, Y0, Y0 // Clear the first accumulator register so it can store the first running partial sum.
  VXORPD Y3, Y3, Y3 // Clear the second accumulator register so it can store the second running partial sum.

  LOOP:
    VMOVUPD 0(AX), Y1  // Load the current 4 float64s from a into the 256-bit register Y1.
    VMOVUPD 0(BX), Y2  // Load the current 4 float64s from b into the 256-bit register Y2.
    VSUBPD  Y1, Y2, Y1 // Subtract the 4 from a from the 4 from b and store the result in Y1.
    VMULPD  Y1, Y1, Y2 // Then square Y1 (the result of the subtraction) and store it in Y2.
    VADDPD  Y2, Y0, Y0 // Then add the result of Y2 into the first accumulator register.
    VMOVUPD 32(AX), Y4 // Load the next 4 float64s from a into the 256-bit register Y4.
    VMOVUPD 32(BX), Y5 // Load the next 4 float64s from b into the 256-bit register Y5.
    VSUBPD  Y4, Y5, Y4 // Subtract the next 4 from a from the next 4 from b and store the result in Y4.
    VMULPD  Y4, Y4, Y5 // Then square Y4 (the result of the subtraction) and store it in Y5.
    VADDPD  Y5, Y3, Y3 // Then add the result of Y5 into the second accumulator register.

    ADDQ $64, AX       // Add 64 (8 * 8) to AX. This moves the pointer forward in a by 8 items for the next SIMD operation to take place.
    ADDQ $64, BX       // Add 64 (8 * 8) to BX. This moves the pointer forward in b by 8 items for the next SIMD operation to take place.

    SUBQ $8, DX        // Subtract 8 from the DX length register since we are now going 8 at a time.
    JNZ LOOP           // If the DX register is not zero then jump to the beginning of the loop again.

  VADDPD Y3, Y0, Y0   // Add the second accumulator register into the first so we have one final accumulated vector.

  // Now we have an accumulator register that looks like [1, 2, 3, 4] and we need to get the sum of those 4 values.
  VHADDPD Y0, Y0, Y0        // Add 1 + 2 and 3 + 4, now we have [3, 3, 7, 7].
  VPERM2F128 $1, Y0, Y0, Y1 // Take the 7, 7 and move them into the lower 128 bits of the Y1 register.
  VADDPD Y0, Y1, Y0         // Add Y0 and Y1 (really just 3, 3 + 7, 7) and output to the Y0 register.
  MOVQ X0, ret+48(FP)       // Extract the lowest 64 bits of the Y0 register via the low X0 register.
  VZEROUPPER                // Clear the upper bits of the YMM/ZMM registers to avoid AVX-SSE transition penalties.
  RET                       // Return the euclidean distance.
