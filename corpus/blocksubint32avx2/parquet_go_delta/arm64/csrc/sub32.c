#include <arm_neon.h>
#include <stdint.h>

/* Subtracts value from 128 int32 in place. The stores limit the loop, so
 * unrolling beyond four vectors gains nothing. */
void sub32_neon(int32_t *b, int32_t value) {
  int32x4_t v = vdupq_n_s32(value);
  int32_t *end = b + 128;
#pragma clang loop unroll(disable)
  do {
    int32x4_t x0 = vld1q_s32(b), x1 = vld1q_s32(b + 4), x2 = vld1q_s32(b + 8), x3 = vld1q_s32(b + 12);
    vst1q_s32(b, vsubq_s32(x0, v));
    vst1q_s32(b + 4, vsubq_s32(x1, v));
    vst1q_s32(b + 8, vsubq_s32(x2, v));
    vst1q_s32(b + 12, vsubq_s32(x3, v));
    b += 16;
  } while (b != end);
}
