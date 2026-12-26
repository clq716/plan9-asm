/* Sum of a[i]*b[i] over signed bytes, wrapping int32. STEP is the granularity of
   the length (16 or 64), the remainder of n is ignored. SDOT needs two cycles
   from accumulator to accumulator, so four accumulators suffice. */
#include <arm_neon.h>
#include <stdint.h>

int32_t dot(const int8_t *a, long n, const int8_t *b, long nb) {
  int32x4_t s0 = vdupq_n_s32(0), s1 = s0, s2 = s0, s3 = s0;
#define S(k, i) s##k = vdotq_s32(s##k, vld1q_s8(a + 16 * (i)), vld1q_s8(b + 16 * (i)));
  for (; n >= 128; n -= 128) {
    S(0, 0) S(1, 1) S(2, 2) S(3, 3) S(0, 4) S(1, 5) S(2, 6) S(3, 7)
    a += 128;
    b += 128;
  }
  if (n & 64) {
    S(0, 0) S(1, 1) S(2, 2) S(3, 3)
    a += 64;
    b += 64;
  }
#if STEP < 64
  if (n & 32) {
    S(0, 0) S(1, 1)
    a += 32;
    b += 32;
  }
  if (n & 16) S(2, 0)
#endif
  return vaddvq_s32(vaddq_s32(vaddq_s32(s0, s1), vaddq_s32(s2, s3)));
}
