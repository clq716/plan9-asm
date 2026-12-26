#include <arm_neon.h>

/* Running sum, or with -DPROD product, of s in the grouping of the amd64
 * original: with the carry c each block of four gives
 * c+s0, c+(s0+s1), d+s2, d+(s2+s3), where d = c+(s0+s1).
 * The carry is kept in both lanes, so the critical path is two operations per
 * block. n > 0. */
#ifdef PROD
#define op vmulq_f64
#define OP *
#else
#define op vaddq_f64
#define OP +
#endif

void cum(double *d, const double *s, long n) {
#ifdef PROD
  float64x2_t c = vld1q_dup_f64(s++);
  *d++ = vgetq_lane_f64(c, 0);
  n--;
#else
  float64x2_t c = vdupq_n_f64(0);
#endif
  for (; n >= 4; n -= 4) {
    float64x2_t v0 = vld1q_f64(s), v1 = vld1q_f64(s + 2);
    float64x2_t p0 = op(v0, vextq_f64(v0, v0, 1)), p1 = op(v1, vextq_f64(v1, v1, 1));
    float64x2_t e = op(c, p0);
    vst1q_f64(d, op(c, vtrn1q_f64(v0, p0)));
    vst1q_f64(d + 2, op(e, vtrn1q_f64(v1, p1)));
    c = op(e, p1);
    s += 4;
    d += 4;
  }
  double t = vgetq_lane_f64(c, 0);
#pragma clang loop unroll(disable) vectorize(disable)
  while (n > 0) {
    t = t OP *s++;
    *d++ = t;
    n--;
  }
}
