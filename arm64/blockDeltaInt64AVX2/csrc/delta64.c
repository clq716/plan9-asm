#include <arm_neon.h>
#include <stdint.h>

/* In-place delta of 128 int64. p always holds the ORIGINAL previous vector, so
 * the lane-shifted predecessor comes from EXT and never from stored results. */
int64_t delta64_neon(int64_t *b, int64_t last) {
  int64x2_t p = vdupq_n_s64(last);
  int64_t *end = b + 128;
#pragma clang loop unroll(disable)
  do {
    int64x2_t x0 = vld1q_s64(b), x1 = vld1q_s64(b + 2), x2 = vld1q_s64(b + 4), x3 = vld1q_s64(b + 6);
    vst1q_s64(b, vsubq_s64(x0, vextq_s64(p, x0, 1)));
    vst1q_s64(b + 2, vsubq_s64(x1, vextq_s64(x0, x1, 1)));
    vst1q_s64(b + 4, vsubq_s64(x2, vextq_s64(x1, x2, 1)));
    vst1q_s64(b + 6, vsubq_s64(x3, vextq_s64(x2, x3, 1)));
    p = x3;
    b += 8;
  } while (b != end);
  return vgetq_lane_s64(p, 1);
}
