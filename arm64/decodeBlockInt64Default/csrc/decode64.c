#include <arm_neon.h>
#include <stdint.h>

typedef uint64x2_t V;

/* Keeps the carry out of the scan: only one ADD and one DUP depend on it. */
#define KEEP(v) __asm__("" : "+w"(v))

/* Only the sums of 4 elements are scanned, the others follow by subtracting the
 * element after them. ST2 interleaves even and odd positions.
 * dst[i] = last + sum of (dst[k] + min) for k <= i, in place. */
int64_t decode64_neon(uint64_t *d, long n, uint64_t min, uint64_t last) {
  V m = vdupq_n_u64(min), c = vdupq_n_u64(last), z = vdupq_n_u64(0);
  for (; n >= 8; n -= 8, d += 8) {
    V x0 = vaddq_u64(vld1q_u64(d), m), x1 = vaddq_u64(vld1q_u64(d + 2), m);
    V x2 = vaddq_u64(vld1q_u64(d + 4), m), x3 = vaddq_u64(vld1q_u64(d + 6), m);
    V p0 = vpaddq_u64(x0, x1), p1 = vpaddq_u64(x2, x3);
    V s4 = vpaddq_u64(p0, p1);
    s4 = vaddq_u64(s4, vextq_u64(z, s4, 1));
    KEEP(s4);
    s4 = vaddq_u64(s4, c);                    /* sums ending at 3, 7 */
    V s2 = vsubq_u64(s4, vzip2q_u64(p0, p1)); /* 1, 5 */
    uint64x2x2_t a, b;                        /* even and odd positions */
    a.val[1] = vzip1q_u64(s2, s4);
    b.val[1] = vzip2q_u64(s2, s4);
    a.val[0] = vsubq_u64(a.val[1], vzip2q_u64(x0, x1));
    b.val[0] = vsubq_u64(b.val[1], vzip2q_u64(x2, x3));
    vst2q_u64(d, a);
    vst2q_u64(d + 4, b);
    c = vdupq_laneq_u64(s4, 1);
  }
  last = vgetq_lane_u64(c, 0);
#pragma clang loop unroll(disable) vectorize(disable)
  for (long i = 0; i < n; i++) {
    uint64_t t = d[i] + min;
    __asm__("" : "+r"(t)); /* one add per element depends on last */
    d[i] = last += t;
  }
  return last;
}
