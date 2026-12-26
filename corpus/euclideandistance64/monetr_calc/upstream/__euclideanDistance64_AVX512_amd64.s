#include "textflag.h"

// func __euclideanDistance64_AVX512(a, b []float64) float64
TEXT ·__euclideanDistance64_AVX512(SB), NOSPLIT, $48-56
  MOVQ a_len+8(FP),   DX // Load the length of a into the DX register.
  MOVQ a_base+0(FP),  AX // Load the pointer of the first array.
  MOVQ b_base+24(FP), BX // Load the pointer of the second array.

  // We use two accumulator registers here because this loop now processes two
  // independent vector chunks per iteration.
  // Keeping two running sums reduces the dependency chain on a single
  // accumulator register, which gives the CPU more instruction-level
  // parallelism and better hides the latency of the multiply/add work before we
  // combine the partial sums at the end.
  VXORPD Z0, Z0, Z0 // Clear the first accumulator register so it can store the first running partial sum.
  VXORPD Z3, Z3, Z3 // Clear the second accumulator register so it can store the second running partial sum.

  LOOP:
    VMOVUPD 0(AX), Z1  // Load the current 8 float64s from a into the 512-bit register ZMM1.
    VMOVUPD 0(BX), Z2  // Load the current 8 float64s from b into the 512-bit register ZMM2.
    VSUBPD  Z1, Z2, Z1 // Subtract the 8 from a from the 8 from b and store the result in ZMM1.
    VMULPD  Z1, Z1, Z2 // Then square ZMM1 (the result of the subtraction) and store it in ZMM2.
    VADDPD  Z2, Z0, Z0 // Then add the result of ZMM2 into the first accumulator register.
    VMOVUPD 64(AX), Z4 // Load the next 8 float64s from a into the 512-bit register ZMM4.
    VMOVUPD 64(BX), Z5 // Load the next 8 float64s from b into the 512-bit register ZMM5.
    VSUBPD  Z4, Z5, Z4 // Subtract the next 8 from a from the next 8 from b and store the result in ZMM4.
    VMULPD  Z4, Z4, Z5 // Then square ZMM4 (the result of the subtraction) and store it in ZMM5.
    VADDPD  Z5, Z3, Z3 // Then add the result of ZMM5 into the second accumulator register.

    ADDQ $128, AX      // Add 128 (16 * 8) to AX. This moves the pointer forward in a by 16 items for the next SIMD operation to take place.
    ADDQ $128, BX      // Add 128 (16 * 8) to BX. This moves the pointer forward in b by 16 items for the next SIMD operation to take place.

    SUBQ $16, DX       // Subtract 16 from the DX length register since we are now going 16 at a time.
    JNZ LOOP           // If the DX register is not zero then jump to the beginning of the loop again.

  VADDPD Z3, Z0, Z0   // Add the second accumulator register into the first so we have one final accumulated vector.

  VEXTRACTF64X4 $1, Z0, Y1  // Extract the high 256-bits of ZMM0 into YMM1
  VHADDPD Y0, Y0, Y0        // Do horizontal add on YMM0 (the lower 256-bits of ZMM0)
  VPERM2F128 $1, Y0, Y0, Y2 // Extract the high 128 bits of YMM0 to YMM2
  VHADDPD Y1, Y1, Y1        // Do a horizontal add on YMM1 (from the first extract)
  VPERM2F128 $1, Y1, Y1, Y3 // Extract the high 128 bits of YMM1 into YMM3
  VADDPD X0, X1, X0         // XMM0 += XMM1 We only care about the low 64 bits.
  VADDPD X0, X2, X0         // XMM0 += XMM2
  VADDPD X0, X3, X0         // XMM0 += XMM3
  MOVQ X0, ret+48(FP)       // Move the low 64 bits from YMM0 into the return address space.
  VZEROUPPER                // Clear the upper bits of the YMM/ZMM registers to avoid AVX-SSE transition penalties.
  RET                       // Return
