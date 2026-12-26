/* y = alpha*A*x + beta*y for a row-major matrix of m rows and n columns.

   The rows are computed four at a time (then two, then one), always with eight
   accumulators of two lanes. */
#include <arm_neon.h>

typedef float64x2_t V;

#define INLINE static inline __attribute__((always_inline))
#define ONCE _Pragma("clang loop unroll(disable) vectorize(disable)")

/* Two elements with the given distance. */
INLINE V pair(const double *x, long inc) { return vld1q_lane_f64(x + inc, vld1q_dup_f64(x), 1); }

/* R rows: y = alpha*sum + beta*(y & keep). incx is 1 if UNIT is set. */
INLINE void rows(const int R, const int UNIT, const double *a, long lda, const double *x, long incx, long n, double *y, long incy, V alpha, V beta, uint64x2_t keep) {
  const int A = 8 / R; /* accumulators per row */
  const double *p[4] = {a, a + lda, a + 2 * lda, a + 3 * lda};
  V s[4][8];
  for (int r = 0; r < R; r++)
    for (int k = 0; k < A; k++) s[r][k] = vdupq_n_f64(0);
  ONCE for (; n >= 2 * A; n -= 2 * A) {
    V v[8];
    for (int k = 0; k < A; k++) v[k] = UNIT ? vld1q_f64(x + 2 * k) : pair(x + 2 * k * incx, incx);
    for (int r = 0; r < R; r++) {
      for (int k = 0; k < A; k++) s[r][k] = vfmaq_f64(s[r][k], vld1q_f64(p[r] + 2 * k), v[k]);
      p[r] += 2 * A;
      __asm__("" : "+r"(p[r])); /* one pointer per row, not sums of an index */
    }
    x += 2 * A * incx;
    __asm__("" : "+r"(x));
  }
  for (int r = 0; r < R; r++)
    for (int d = A / 2; d; d /= 2)
      for (int k = 0; k < d; k++) s[r][k] = vaddq_f64(s[r][k], s[r][k + d]);
  ONCE for (; n >= 2; n -= 2) {
    V v = UNIT ? vld1q_f64(x) : pair(x, incx);
    x += 2 * incx;
    for (int r = 0; r < R; r++) {
      s[r][0] = vfmaq_f64(s[r][0], vld1q_f64(p[r]), v);
      p[r] += 2;
    }
  }
  if (R == 1) {
    double t = vaddvq_f64(s[0][0]);
    if (n) t = __builtin_fma(*p[0], *x, t);
    V o = vreinterpretq_f64_u64(vandq_u64(vreinterpretq_u64_f64(vsetq_lane_f64(*y, alpha, 0)), keep));
    *y = __builtin_fma(t, vgetq_lane_f64(alpha, 1), vgetq_lane_f64(o, 0) * vgetq_lane_f64(beta, 0));
    return;
  }
  for (int r = 0; r < R; r += 2) {
    V t = vpaddq_f64(s[r][0], s[r + 1][0]);
    if (n) t = vfmaq_f64(t, vld1q_lane_f64(p[r + 1], vld1q_dup_f64(p[r]), 1), vld1q_dup_f64(x));
    V o = pair(y, incy);
    o = vreinterpretq_f64_u64(vandq_u64(vreinterpretq_u64_f64(o), keep));
    o = vfmaq_f64(vmulq_f64(o, beta), t, alpha);
    vst1q_lane_f64(y, o, 0);
    vst1q_lane_f64(y + incy, o, 1);
    y += 2 * incy;
  }
}

INLINE void block(const int UNIT, long m, long n, const double *a, long lda, const double *x, long incx, double *y, long incy, V alpha, V beta, uint64x2_t keep) {
  ONCE for (; m >= 4; m -= 4) {
    rows(4, UNIT, a, lda, x, incx, n, y, incy, alpha, beta, keep);
    a += 4 * lda;
    y += 4 * incy;
  }
  if (m & 2) {
    rows(2, UNIT, a, lda, x, incx, n, y, incy, alpha, beta, keep);
    a += 2 * lda;
    y += 2 * incy;
  }
  if (m & 1) rows(1, UNIT, a, lda, x, incx, n, y, incy, alpha, beta, keep);
}

void gemvn(long m, long n, double alpha, const double *a, long na, long lda, const double *x, long nx, long incx, double beta, double *y, long ny, long incy) {
  if (m == 0 || n == 0) return;
  V al = vdupq_n_f64(alpha), be = vdupq_n_f64(beta);
  uint64x2_t keep = vdupq_n_u64(beta == 0 ? 0 : -1);
  if (incy < 0) y -= (m - 1) * incy;
  if (incx == 1) {
    block(1, m, n, a, lda, x, 1, y, incy, al, be, keep);
    return;
  }
  if (incx < 0) x -= (n - 1) * incx;
  block(0, m, n, a, lda, x, incx, y, incy, al, be, keep);
}
