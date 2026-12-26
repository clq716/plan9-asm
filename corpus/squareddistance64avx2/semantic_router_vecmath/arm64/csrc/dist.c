/* Sum of x[i]*y[i], or with -DDIST of (x[i]-y[i])^2, with free grouping and
   fused multiply-add. Build with -DF32 for float, without it for double. */
#include <arm_neon.h>
#include <arm_sve.h>

#ifdef F32
typedef float T;
typedef float32x4_t V;
typedef svfloat32_t Z;
#define W 4
#define ld vld1q_f32
#define zero vdupq_n_f32(0)
#define fma vfmaq_f32
#define sub vsubq_f32
#define add vaddq_f32
#define hadd vaddvq_f32
#define zdup svdup_f32
#define while_ svwhilelt_b32
#define all svptrue_b32()
#define cnt svcntw()
#else
typedef double T;
typedef float64x2_t V;
typedef svfloat64_t Z;
#define W 2
#define ld vld1q_f64
#define zero vdupq_n_f64(0)
#define fma vfmaq_f64
#define sub vsubq_f64
#define add vaddq_f64
#define hadd vaddvq_f64
#define zdup svdup_f64
#define while_ svwhilelt_b64
#define all svptrue_b64()
#define cnt svcntd()
#endif

static inline V step(V s, V a, V b) {
#ifdef DIST
  V d = sub(a, b);
  return fma(s, d, d);
#else
  return fma(s, a, b);
#endif
}

static inline Z zstep(svbool_t p, Z s, Z a, Z b) {
#ifdef DIST
  Z d = svsub_x(p, a, b);
  return svmla_m(p, s, d, d);
#else
  return svmla_m(p, s, a, b);
#endif
}

/* Eight 128-bit accumulators, then up to 8*W-1 elements under a predicate. */
T dist(const T *x, long n, const T *y, long ny) {
  T head = 0;
  if (n >= 8 * W) {
    V s0 = zero, s1 = s0, s2 = s0, s3 = s0, s4 = s0, s5 = s0, s6 = s0, s7 = s0;
    do {
#define S(k) s##k = step(s##k, ld(x + k * W), ld(y + k * W));
      S(0) S(1) S(2) S(3) S(4) S(5) S(6) S(7)
      x += 8 * W;
      y += 8 * W;
      n -= 8 * W;
    } while (n >= 8 * W);
    head = hadd(add(add(add(s0, s1), add(s2, s3)), add(add(s4, s5), add(s6, s7))));
  }
  long i = 0;
  svbool_t p = while_(i, n);
  if (!svptest_first(all, p)) return head;
  Z s = zdup(0);
  do {
    s = zstep(p, s, svld1(p, x + i), svld1(p, y + i));
    i += cnt;
    p = while_(i, n);
  } while (svptest_first(all, p));
  return head + svaddv(all, s);
}
