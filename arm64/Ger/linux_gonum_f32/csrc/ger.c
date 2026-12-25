/* A += alpha*x*y' for a row-major matrix of m rows and n columns; -DF32 selects float.

   Every a[i][j] is a[i][j] + (alpha*x[i])*y[j] with separate rounding of the
   product, which gives the bits of the original. Four rows are updated at a time,
   the last one to three together.
   A strided y is copied piecewise to the stack. */
#include <arm_neon.h>
#include <arm_sve.h>

#ifdef F32
typedef float T;
typedef float32x4_t V;
typedef svfloat32_t Z;
#define W 4
#define ld vld1q_f32
#define st vst1q_f32
#define add vaddq_f32
#define mul vmulq_n_f32
#define dup svdup_f32
#define all svptrue_b32()
#define while_ svwhilelt_b32
#define cnt svcntw()
#else
typedef double T;
typedef float64x2_t V;
typedef svfloat64_t Z;
#define W 2
#define ld vld1q_f64
#define st vst1q_f64
#define add vaddq_f64
#define mul vmulq_n_f64
#define dup svdup_f64
#define all svptrue_b64()
#define while_ svwhilelt_b64
#define cnt svcntd()
#endif

#define INLINE static inline __attribute__((always_inline))
#define ONCE _Pragma("clang loop unroll(disable) vectorize(disable)")
#define CHUNK (12 * W)

/* Strides are in bytes. */
#define NEXT(p, stride) p = (void *)((char *)(p) + (stride))

/* Updates R rows, eight columns per iteration. Returns the next row. */
INLINE T *rows(const int R, T *a, long lda, const T *f, const T *y, long n) {
  __asm__("" : "+r"(n));
  T *p[4];
  for (int r = 0; r < R; r++) {
    p[r] = a;
    NEXT(a, lda);
    __asm__("" : "+r"(a));
  }
  ONCE for (unsigned long c = (unsigned long)n / 8; c; c--) {
    V v[8 / W];
    for (int k = 0; k < 8 / W; k++) v[k] = ld(y + k * W);
    for (int r = 0; r < R; r++) {
      for (int k = 0; k < 8 / W; k++) st(p[r] + k * W, add(ld(p[r] + k * W), mul(v[k], f[r])));
      p[r] += 8;
      __asm__("" : "+r"(p[r])); /* one pointer per row, not sums of an index */
    }
    y += 8;
    __asm__("" : "+r"(y));
  }
  long i = 0;
  n &= 7;
  Z z0 = dup(f[0]), z1 = dup(f[1]), z2 = dup(f[2]), z3 = dup(f[3]);
  svbool_t pg = while_(i, n);
  while (svptest_first(all, pg)) {
    Z v = svld1(pg, y + i);
    for (int r = 0; r < R; r++) svst1(pg, p[r] + i, svadd_x(all, svld1(pg, p[r] + i), svmul_x(all, v, r == 0 ? z0 : r == 1 ? z1 : r == 2 ? z2 : z3)));
    i += cnt;
    pg = while_(i, n);
  }
  return a;
}

/* Loads r elements of x, times alpha. */
INLINE const T *factors(const int r, const T *x, long incx, T alpha, T *f) {
  for (int k = 0; k < 4; k++) {
    f[k] = k < r ? *x * alpha : 0;
    if (k < r) NEXT(x, incx);
    __asm__("" : "+r"(x));
  }
  return x;
}

void ger(long m, long n, T alpha, const T *x, long nx, long incx, const T *y, long ny, long incy, T *a, long na, long lda) {
  if (m == 0 || n == 0) return;
  if (incx < 0) x -= (m - 1) * incx;
  if (incy < 0) y -= (n - 1) * incy;
  lda *= sizeof(T), incx *= sizeof(T), incy *= sizeof(T);
  __asm__("" : "+r"(lda), "+r"(incx), "+r"(incy));
  T buf[CHUNK];
  while (1) {
    const T *v = y;
    long c = n;
    if (incy != sizeof(T)) {
      if (c > CHUNK) c = CHUNK;
      v = buf;
      long j = 0; /* c > 0 */
      ONCE do buf[j] = *y, NEXT(y, incy); while (++j < c);
    }
    __asm__("" : "+r"(m), "+r"(x));
    const T *u = x;
    T *b = a, f[4];
#define ROWS(R) u = factors(R, u, incx, alpha, f), b = rows(R, b, lda, f, v, c)
    ONCE for (long k = m >> 2; k; k--) ROWS(4);
    switch (m & 3) {
      case 1: ROWS(1); break;
      case 2: ROWS(2); break;
      case 3: ROWS(3); break;
    }
    n -= c;
    if (n == 0) return;
    a += c;
  }
}
