#include <arm_neon.h>
#include <stdint.h>

/* In-place delta of 128 int32. p always holds the ORIGINAL previous vector, so
 * the lane-shifted predecessor comes from EXT and never from stored results.
 * Unrolling further gains nothing: the stores limit the loop. */
int32_t delta32_neon(int32_t *b, int32_t last) {
  int32x4_t p = vdupq_n_s32(last);
  int32_t *end = b + 128;
#pragma clang loop unroll(disable)
  do {
    int32x4_t x0 = vld1q_s32(b), x1 = vld1q_s32(b + 4), x2 = vld1q_s32(b + 8), x3 = vld1q_s32(b + 12);
    vst1q_s32(b, vsubq_s32(x0, vextq_s32(p, x0, 3)));
    vst1q_s32(b + 4, vsubq_s32(x1, vextq_s32(x0, x1, 3)));
    vst1q_s32(b + 8, vsubq_s32(x2, vextq_s32(x1, x2, 3)));
    vst1q_s32(b + 12, vsubq_s32(x3, vextq_s32(x2, x3, 3)));
    p = x3;
    b += 16;
  } while (b != end);
  return vgetq_lane_s32(p, 3);
}
