/* Euclidean norm of x, or with -DDIST of x-y, that neither overflows nor
   underflows unless the result does. The first pass adds plain squares. Its
   sum is accurate unless it overflowed or is tiny; only then a second pass
   multiplies every element by a power of two first. */
#include <arm_neon.h>
#include <arm_sve.h>

#ifdef DIST
#define TERM(k) vsubq_f64(vld1q_f64(x + i + 2 * k), vld1q_f64(y + i + 2 * k))
#define ZTERM svsub_x(p, svld1(p, x + i), svld1(p, y + i))
#else
#define TERM(k) vld1q_f64(x + i + 2 * k)
#define ZTERM svld1(p, x + i)
#endif

#ifdef DIST
double norm(const double *x, long n, const double *y, long ny) {
  if (ny < n) n = ny;
#else
double norm(const double *x, long n) {
#endif
  if (n <= 0) return 0;
  svbool_t t = svptrue_b64(), p;
  double sum = 0;
  long i = 0;
  if (n >= 16) {
    float64x2_t s0 = vdupq_n_f64(0), s1 = s0, s2 = s0, s3 = s0, s4 = s0, s5 = s0, s6 = s0, s7 = s0;
    for (; i + 16 <= n; i += 16) {
#define S(k) { float64x2_t v = TERM(k); s##k = vfmaq_f64(s##k, v, v); }
      S(0) S(1) S(2) S(3) S(4) S(5) S(6) S(7)
    }
    s0 = vaddq_f64(vaddq_f64(vaddq_f64(s0, s1), vaddq_f64(s2, s3)), vaddq_f64(vaddq_f64(s4, s5), vaddq_f64(s6, s7)));
    sum = vaddvq_f64(s0);
  }
  if (i < n) {
    svfloat64_t s = svdup_f64(0);
    p = svwhilelt_b64(i, n);
    do {
      svfloat64_t v = ZTERM;
      s = svmla_m(p, s, v, v);
      i += svcntd();
      p = svwhilelt_b64(i, n);
    } while (svptest_first(t, p));
    sum += svaddv(t, s);
  }
  if (__builtin_expect(sum >= 0x1p-900 && sum <= 0x1.fffffffffffffp1023, 1)) return __builtin_sqrt(sum);

  /* Too large, too small, zero, infinite or NaN. */
  double k = sum < 0x1p-900 ? 0x1p600 : 0x1p-600;
  svfloat64_t s = svdup_f64(0);
  i = 0;
  p = svwhilelt_b64(i, n);
  do {
    svfloat64_t v = svmul_x(t, ZTERM, k);
    s = svmla_m(p, s, v, v);
    i += svcntd();
    p = svwhilelt_b64(i, n);
  } while (svptest_first(t, p));
  return __builtin_sqrt(svaddv(t, s)) / k;
}
