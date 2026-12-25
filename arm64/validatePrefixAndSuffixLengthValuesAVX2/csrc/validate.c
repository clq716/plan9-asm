#include <arm_neon.h>
#include <stdint.h>

/* Totals; prefix is ~total when a length is invalid. */
struct totals {
  int64_t prefix, suffix;
};

typedef uint32x4_t V;

/* Checks one vector: prefix p must not exceed the previous value's length.
 * Lengths below 2^31 add up to less than 2^32, hence the unsigned compare. A
 * negative p or n leaves the sign bit in bad. */
static inline __attribute__((always_inline)) V check(V *bad, V last, V p, V n) {
  V len = vaddq_u32(p, n);
  *bad = vorrq_u32(vorrq_u32(*bad, vorrq_u32(p, n)), vcgtq_u32(p, vextq_u32(last, len, 3)));
  return len;
}

struct totals validate_neon(const uint32_t *p, long np, const uint32_t *s, long n) {
  uint64_t tp = 0, ts = 0, len = 0;
  long i = 0;
  if (n >= 8) {
    V bad = vdupq_n_u32(0), bad2 = bad, last = bad;
    uint64x2_t p0 = vdupq_n_u64(0), p1 = p0, s0 = p0, s1 = p0;
    if (n & 8) {
      V a = vld1q_u32(p), b = vld1q_u32(p + 4), e = vld1q_u32(s), f = vld1q_u32(s + 4);
      last = check(&bad, last, a, e);
      last = check(&bad2, last, b, f);
      p0 = vpadalq_u32(p0, vaddq_u32(a, b));
      s0 = vpadalq_u32(s0, vaddq_u32(e, f));
      i = 8;
    }
    for (; i + 16 <= n; i += 16) {
      V a = vld1q_u32(p + i), b = vld1q_u32(p + i + 4), c = vld1q_u32(p + i + 8), d = vld1q_u32(p + i + 12);
      V e = vld1q_u32(s + i), f = vld1q_u32(s + i + 4), g = vld1q_u32(s + i + 8), h = vld1q_u32(s + i + 12);
      last = check(&bad, last, a, e);
      last = check(&bad2, last, b, f);
      last = check(&bad, last, c, g);
      last = check(&bad2, last, d, h);
      /* Two lengths fit in 32 unsigned bits. */
      p0 = vpadalq_u32(p0, vaddq_u32(a, b));
      p1 = vpadalq_u32(p1, vaddq_u32(c, d));
      s0 = vpadalq_u32(s0, vaddq_u32(e, f));
      s1 = vpadalq_u32(s1, vaddq_u32(g, h));
    }
    if (vmaxvq_u32(vorrq_u32(bad, bad2)) >> 31) return (struct totals){~0L, 0};
    uint64x2_t t = vpaddq_u64(vaddq_u64(p0, p1), vaddq_u64(s0, s1));
    tp = vgetq_lane_u64(t, 0);
    ts = vgetq_lane_u64(t, 1);
    len = vgetq_lane_u32(last, 3);
  }
#pragma clang loop unroll(disable) vectorize(disable)
  for (; i < n; i++) {
    uint64_t a = p[i], b = s[i];
    if (((a | b) >> 31) != 0 || a > len) return (struct totals){~tp, ts};
    tp += a;
    ts += b;
    len = a + b;
  }
  return (struct totals){tp, ts};
}
