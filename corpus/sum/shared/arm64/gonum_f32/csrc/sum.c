/* Sums with free grouping. Build with -DF32 for float (default double) and
   -DABS for the sum of magnitudes or -DDIST for the sum of |x[i]-y[i]|. */
#include <arm_neon.h>
#include <arm_sve.h>

#ifdef F32
typedef float T;
typedef float32x4_t V;
typedef svfloat32_t Z;
#define W 4
#define N(op) op##_f32
#define while_ svwhilelt_b32
#define all svptrue_b32()
#define cnt svcntw()
#else
typedef double T;
typedef float64x2_t V;
typedef svfloat64_t Z;
#define W 2
#define N(op) op##_f64
#define while_ svwhilelt_b64
#define all svptrue_b64()
#define cnt svcntd()
#endif
#define add N(vaddq)

#if defined(DIST)
#define TERM(k) N(vabdq)(N(vld1q)(x + i + k * W), N(vld1q)(y + i + k * W))
#define ZTERM svabd_x(p, svld1(p, x + i), svld1(p, y + i))
#elif defined(ABS)
#define TERM(k) N(vabsq)(N(vld1q)(x + i + k * W))
#define ZTERM svabs_x(p, svld1(p, x + i))
#else
#define TERM(k) N(vld1q)(x + i + k * W)
#define ZTERM svld1(p, x + i)
#endif

/* Eight 128-bit accumulators, then up to 8*W-1 elements under a predicate. */
#ifdef DIST
T sum(const T *x, long n, const T *y, long ny) {
  if (ny < n) n = ny;
#else
T sum(const T *x, long n) {
#endif
  T head = 0;
  long i = 0;
  if (n >= 8 * W) {
    V s0 = N(vdupq_n)(0), s1 = s0, s2 = s0, s3 = s0, s4 = s0, s5 = s0, s6 = s0, s7 = s0;
    for (; i + 8 * W <= n; i += 8 * W) {
#define S(k) s##k = add(s##k, TERM(k));
      S(0) S(1) S(2) S(3) S(4) S(5) S(6) S(7)
    }
    head = N(vaddvq)(add(add(add(s0, s1), add(s2, s3)), add(add(s4, s5), add(s6, s7))));
  }
  if (i >= n) return head;  /* also for n <= 0 */
  Z s = N(svdup)(0);
  svbool_t p = while_(i, n);
  do {
    s = svadd_m(p, s, ZTERM);
    i += cnt;
    p = while_(i, n);
  } while (svptest_first(all, p));
  return head + svaddv(all, s);
}
