#include "scan32.h"

/* out[0] = 0, out[i + 1] = out[i] + p[i] + s[i]; n = len(suffix) decides. */
void offsets_neon(uint32_t *out, long no, const uint32_t *p, long np, const uint32_t *s, long n) {
  V c = vdupq_n_u32(0), seen = c;
  uint32_t last;
  *out++ = 0;
#define X(k) vaddq_u32(vld1q_u32(p + k), vld1q_u32(s + k))
  for (; n >= 16; n -= 16, p += 16, s += 16, out += 16)
    c = scan16(out, X(0), X(4), X(8), X(12), c, &seen);
  for (; n >= 4; n -= 4, p += 4, s += 4, out += 4) {
    V t = scan4(X(0));
    KEEP(t);
    t = vaddq_u32(t, c);
    vst1q_u32(out, t);
    c = vdupq_laneq_u32(t, 3);
  }
  if (n <= 0) return;
  last = vgetq_lane_u32(c, 0);
#pragma clang loop unroll(disable) vectorize(disable)
  for (long i = 0; i < n; i++) {
    uint32_t t = p[i] + s[i];
    KEEPW(t);
    out[i] = last += t;
  }
}
