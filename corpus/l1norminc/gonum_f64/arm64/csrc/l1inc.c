/* Sum of magnitudes with a stride. Eight partial sums, added in the same order
   as the amd64 original, so that finite results are bit-identical.
   Pairs built with LD1 lane loads were faster than eight scalar sums. */
#include <arm_neon.h>

double l1inc(const double *x, long len, long n, long inc) {
  double s0 = 0;
  if (n <= 0) return 0;
  if (n >= 8) {
    float64x2_t a = vdupq_n_f64(0), b = a, c = a, d = a;
    do {
      const double *y = x + 4 * inc;
#define S(s, j) s = vaddq_f64(s, vabsq_f64(vld1q_lane_f64(y + j * inc, vcombine_f64(vld1_f64(x + j * inc), vdup_n_f64(0)), 1)));
      S(a, 0) S(b, 1) S(c, 2) S(d, 3)
      x = y + 4 * inc;
      n -= 8;
    } while (n >= 8);
    s0 = vaddvq_f64(vaddq_f64(vaddq_f64(a, b), vaddq_f64(c, d)));
  }
  if (n == 0) return s0;
#pragma clang loop unroll(disable) vectorize(disable)
  do {
    s0 += __builtin_fabs(*x);
    x += inc;
  } while (--n);
  return s0;
}
