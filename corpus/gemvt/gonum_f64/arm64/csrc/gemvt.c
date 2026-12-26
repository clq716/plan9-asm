/* y = alpha*A'*x + beta*y for a row-major matrix of m rows and n columns.

   Every y[j] is beta*y[j] + (alpha*x[0])*a[0][j] + (alpha*x[1])*a[1][j] + ...,
   added in this order without fused operations, which gives the bits of the
   original. Four rows are added at a time, after the one to four rows
   at the beginning. A strided y is processed piecewise in
   a buffer on the stack. */
#include <arm_neon.h>
#include <arm_sve.h>

typedef float64x2_t V;

#define INLINE static inline __attribute__((always_inline))
#define ONCE _Pragma("clang loop unroll(disable) vectorize(disable)")
#define CHUNK 24

/* Strides are in bytes, because registers are scarce and R29 must stay free. */
#define NEXT(p, stride) p = (void *)((char *)(p) + (stride))

/* Adds R rows to y, which is first multiplied by beta if SCALE is set. Returns the next row. */
INLINE const double *rows(const int R, const int SCALE, const double *a, long lda, V f0, V f1, long n, double *y, double beta) {
  __asm__("" : "+r"(n)); /* n/8 and n%8 are computed here */
  const double *p[4];
  for (int r = 0; r < R; r++) {
    p[r] = a;
    NEXT(a, lda);
    __asm__("" : "+r"(a));
  }
  ONCE for (long k = n >> 3; k; k--) {
    V v[4];
    for (int k = 0; k < 4; k++) {
      v[k] = vld1q_f64(y + 2 * k);
      if (SCALE) v[k] = vmulq_n_f64(v[k], beta);
    }
    for (int r = 0; r < R; r++) {
      for (int k = 0; k < 4; k++) {
        V u = vld1q_f64(p[r] + 2 * k);
        switch (r) {
          case 0: u = vmulq_laneq_f64(u, f0, 0); break;
          case 1: u = vmulq_laneq_f64(u, f0, 1); break;
          case 2: u = vmulq_laneq_f64(u, f1, 0); break;
          case 3: u = vmulq_laneq_f64(u, f1, 1); break;
        }
        v[k] = vaddq_f64(v[k], u);
      }
      p[r] += 8;
      __asm__("" : "+r"(p[r])); /* one pointer per row, not sums of an index */
    }
    for (int k = 0; k < 4; k++) vst1q_f64(y + 2 * k, v[k]);
    y += 8;
    __asm__("" : "+r"(y));
  }
  long i = 0;
  n &= 7;
  svfloat64_t z0 = svdup_f64(f0[0]), z1 = svdup_f64(f0[1]), z2 = svdup_f64(f1[0]), z3 = svdup_f64(f1[1]);
  svbool_t pg = svwhilelt_b64(i, n);
  while (svptest_first(svptrue_b64(), pg)) {
    svfloat64_t v = svld1(pg, y + i);
    if (SCALE) v = svmul_x(svptrue_b64(), v, beta);
    for (int r = 0; r < R; r++) v = svadd_x(svptrue_b64(), v, svmul_x(svptrue_b64(), svld1(pg, p[r] + i), r == 0 ? z0 : r == 1 ? z1 : r == 2 ? z2 : z3));
    svst1(pg, y + i, v);
    __asm__("incd %0" : "+r"(i)); /* no register for the vector length */
    pg = svwhilelt_b64(i, n);
  }
  return a;
}

/* Loads r elements of x, times alpha. */
INLINE const double *factors(long r, const double *x, long incx, double alpha, V *f0, V *f1) {
  double f[4];
  for (int k = 0; k < 4; k++) {
    f[k] = k < r ? *x * alpha : 0;
    if (k < r) NEXT(x, incx);
    __asm__("" : "+r"(x));
  }
  *f0 = (V){f[0], f[1]};
  *f1 = (V){f[2], f[3]};
  return x;
}

INLINE void block(long m, long n, double alpha, const double *a, long lda, const double *x, long incx, double *y, double beta) {
  V f0, f1;
#define ROWS(R, SCALE) x = factors(R, x, incx, alpha, &f0, &f1), a = rows(R, SCALE, a, lda, f0, f1, n, y, beta)
  switch (m & 3) { /* the first one to four rows also scale y */
    case 0: ROWS(4, 1); m -= 4; break;
    case 1: ROWS(1, 1); break;
    case 2: ROWS(2, 1); break;
    case 3: ROWS(3, 1); break;
  }
  ONCE for (m >>= 2; m; m--) ROWS(4, 0);
}

void gemvt(long m, long n, double alpha, const double *a, long na, long lda, const double *x, long nx, long incx, double beta, double *y, long ny, long incy) {
  if (m == 0 || n == 0) return;
  if (incx < 0) x -= (m - 1) * incx;
  if (incy < 0) y -= (n - 1) * incy;
  lda *= 8, incx *= 8, incy *= 8;
  __asm__("" : "+r"(lda), "+r"(incx), "+r"(incy));
  if (beta == 0) {
    beta = 0; /* not -0 */
    double *p = y;
    ONCE for (long j = 0; j < n; j++, NEXT(p, incy)) *p = 0;
  }
  double buf[CHUNK];
  while (1) {
    __asm__("" : "+r"(m), "+r"(x));
    double *v = y;
    long c = n;
    if (incy != 8) {
      if (c > CHUNK) c = CHUNK;
      v = buf;
      const double *p = y;
      long j = 0; /* c > 0 */
      ONCE do buf[j] = *p, NEXT(p, incy); while (++j < c);
    }
    block(m, c, alpha, a, lda, x, incx, v, beta);
    if (incy == 8) return;
    long j = 0;
    ONCE do *y = buf[j], NEXT(y, incy); while (++j < c);
    n -= c;
    if (n == 0) return;
    a += c;
  }
}
