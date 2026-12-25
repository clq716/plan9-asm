/* Dot product with free grouping and fused multiply-add. Build with
   -DF32 for float, without it for double. */
#include <arm_neon.h>
#include <arm_sve.h>

#ifdef F32
typedef float T;
typedef float32x4_t V;
#define W 4
#define ld vld1q_f32
#define zero vdupq_n_f32(0)
#define fma vfmaq_f32
#define add vaddq_f32
#define hadd vaddvq_f32
#define while_ svwhilelt_b32
#define all svptrue_b32()
#define cnt svcntw()
typedef svfloat32_t Z;
#else
typedef double T;
typedef float64x2_t V;
#define W 2
#define ld vld1q_f64
#define zero vdupq_n_f64(0)
#define fma vfmaq_f64
#define add vaddq_f64
#define hadd vaddvq_f64
#define while_ svwhilelt_b64
#define all svptrue_b64()
#define cnt svcntd()
typedef svfloat64_t Z;
#endif

static inline Z zdup(T v) {
#ifdef F32
  return svdup_f32(v);
#else
  return svdup_f64(v);
#endif
}

/* Eight 128-bit accumulators, then up to 8*W-1 elements under a predicate. */
T dot(const T *x, long n, const T *y, long ny) {
  T head = 0;
  long i = 0;
  if (n >= 8 * W) {
    V s0 = zero, s1 = s0, s2 = s0, s3 = s0, s4 = s0, s5 = s0, s6 = s0, s7 = s0;
    for (; i + 8 * W <= n; i += 8 * W) {
#define S(k) s##k = fma(s##k, ld(x + i + k * W), ld(y + i + k * W));
      S(0) S(1) S(2) S(3) S(4) S(5) S(6) S(7)
    }
    head = hadd(add(add(add(s0, s1), add(s2, s3)), add(add(s4, s5), add(s6, s7))));
  }
  if (i >= n) return head;
  Z s = zdup(0);
  svbool_t p = while_(i, n);
  while (svptest_first(all, p)) {
    s = svmla_m(p, s, svld1(p, x + i), svld1(p, y + i));
    i += cnt;
    p = while_(i, n);
  }
  return head + svaddv(all, s);
}
