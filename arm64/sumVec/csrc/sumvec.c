#include <arm_neon.h>
#include <stdint.h>

/* Two sets of accumulators, because an addition takes two cycles and four start per
 * cycle. An odd block goes first. */
void sum_vec(uint64_t *t, const uint64_t *a, uint64_t n) {
  uint64x2_t s0 = vld1q_u64(t), s1 = vld1q_u64(t + 2), s2 = vld1q_u64(t + 4), s3 = vld1q_u64(t + 6);
  if (n & 1) {
    s0 = vaddq_u64(s0, vld1q_u64(a));
    s1 = vaddq_u64(s1, vld1q_u64(a + 2));
    s2 = vaddq_u64(s2, vld1q_u64(a + 4));
    s3 = vaddq_u64(s3, vld1q_u64(a + 6));
    a += 8;
  }
  n >>= 1;
  if (n) {
    uint64x2_t r0 = vdupq_n_u64(0), r1 = r0, r2 = r0, r3 = r0;
#pragma clang loop unroll(disable)
    do {
      s0 = vaddq_u64(s0, vld1q_u64(a));
      s1 = vaddq_u64(s1, vld1q_u64(a + 2));
      s2 = vaddq_u64(s2, vld1q_u64(a + 4));
      s3 = vaddq_u64(s3, vld1q_u64(a + 6));
      r0 = vaddq_u64(r0, vld1q_u64(a + 8));
      r1 = vaddq_u64(r1, vld1q_u64(a + 10));
      r2 = vaddq_u64(r2, vld1q_u64(a + 12));
      r3 = vaddq_u64(r3, vld1q_u64(a + 14));
      a += 16;
    } while (--n);
    s0 = vaddq_u64(s0, r0);
    s1 = vaddq_u64(s1, r1);
    s2 = vaddq_u64(s2, r2);
    s3 = vaddq_u64(s3, r3);
  }
  vst1q_u64(t, s0);
  vst1q_u64(t + 2, s1);
  vst1q_u64(t + 4, s2);
  vst1q_u64(t + 6, s3);
}
