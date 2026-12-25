#include <arm_neon.h>
#include <stdint.h>

/* Subtracts value from 128 int64 in place. The stores limit the loop, so
 * unrolling beyond four vectors gains nothing. */
void sub64_neon(int64_t *b, int64_t value) {
  int64x2_t v = vdupq_n_s64(value);
  int64_t *end = b + 128;
#pragma clang loop unroll(disable)
  do {
    int64x2_t x0 = vld1q_s64(b), x1 = vld1q_s64(b + 2), x2 = vld1q_s64(b + 4), x3 = vld1q_s64(b + 6);
    vst1q_s64(b, vsubq_s64(x0, v));
    vst1q_s64(b + 2, vsubq_s64(x1, v));
    vst1q_s64(b + 4, vsubq_s64(x2, v));
    vst1q_s64(b + 6, vsubq_s64(x3, v));
    b += 8;
  } while (b != end);
}
