#include "scan32.h"

/* invalid:last packed in one word, and whether any sum reached 2^31. */
struct result {
  uint64_t packed;
  uint64_t large;
};

/* out[0] = 0, out[i + 1] = out[i] + v[i]. Like the original it reports -1 for a
 * negative value among the first n & ~3 and the last negative value itself
 * among the rest. */
struct result lengths_neon(uint32_t *out, long no, const uint32_t *v, long n) {
  V c = vdupq_n_u32(0), seen = c, in = c;
  uint32_t last = 0, invalid = 0, all = 0;
  *out++ = 0;
  const uint32_t *start = out;
  if (n >= 4) {
    for (; n >= 16; n -= 16, v += 16, out += 16) {
      V x0 = vld1q_u32(v), x1 = vld1q_u32(v + 4), x2 = vld1q_u32(v + 8), x3 = vld1q_u32(v + 12);
      in = vorrq_u32(in, vorrq_u32(vorrq_u32(x0, x1), vorrq_u32(x2, x3)));
      c = scan16(out, x0, x1, x2, x3, c, &seen);
    }
    /* seen holds every fourth sum. That is enough while four lengths add up to
     * less than 2^31: the sums then cannot step over [2^31, 2^32). For longer
     * or negative lengths look at all the sums again. */
    if (vmaxvq_u32(in) >> 29)
      for (const uint32_t *o = out; o != start; o -= 4) seen = vorrq_u32(seen, vld1q_u32(o - 4));
    for (; n >= 4; n -= 4, v += 4, out += 4) {
      V x = vld1q_u32(v), s = scan4(x);
      KEEP(s);
      s = vaddq_u32(s, c);
      vst1q_u32(out, s);
      in = vorrq_u32(in, x);
      seen = vorrq_u32(seen, s);
      c = vdupq_laneq_u32(s, 3);
    }
    /* Sign bits of both ORs: lanes 0-1 inputs, lanes 2-3 sums. */
    uint64x2_t f = vreinterpretq_u64_u32(vpmaxq_u32(in, seen));
    uint64_t fi = vgetq_lane_u64(f, 0), fs = vgetq_lane_u64(f, 1);
    if (((fi | fi << 32) >> 63) != 0) invalid = -1;
    all = (uint32_t)(fs | fs >> 32);
    last = vgetq_lane_u32(c, 0);
  }
#pragma clang loop unroll(disable) vectorize(disable)
  for (long i = 0; i < n; i++) {
    uint32_t t = v[i];
    if ((int32_t)t < 0) invalid = t;
    out[i] = last += t;
    all |= last;
  }
  return (struct result){last | (uint64_t)invalid << 32, all >> 31};
}
