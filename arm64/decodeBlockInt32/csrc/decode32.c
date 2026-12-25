#include "scan32.h"

/* d[i] = last + sum of (d[k] + min) for k <= i, in place. */
int32_t decode32_neon(uint32_t *d, long n, uint32_t min, uint32_t last) {
  V m = vdupq_n_u32(min), c = vdupq_n_u32(last), seen = m;
  for (; n >= 16; n -= 16, d += 16)
    c = scan16(d, vaddq_u32(vld1q_u32(d), m), vaddq_u32(vld1q_u32(d + 4), m),
               vaddq_u32(vld1q_u32(d + 8), m), vaddq_u32(vld1q_u32(d + 12), m), c, &seen);
  for (; n >= 4; n -= 4, d += 4) {
    V s = scan4(vaddq_u32(vld1q_u32(d), m));
    KEEP(s);
    s = vaddq_u32(s, c);
    vst1q_u32(d, s);
    c = vdupq_laneq_u32(s, 3);
  }
  if (n <= 0) return vgetq_lane_u32(c, 0);
  last = vgetq_lane_u32(c, 0);
#pragma clang loop unroll(disable) vectorize(disable)
  for (long i = 0; i < n; i++) {
    uint32_t t = d[i] + min;
    KEEPW(t);
    d[i] = last += t;
  }
  return last;
}
