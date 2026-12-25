#include <arm_neon.h>
#include <arm_sve.h>

/* dst[i] = alpha*x[i] + y[i] for i < min of the lengths; product and sum are
 * rounded separately, as MULPS/MULPD and ADDPS/ADDPD do, so no fmla.
 * -DF64 selects double, -DTO a separate destination. */
#ifdef F64
typedef double T;
typedef float64x2_t V;
#define ld vld1q_f64
#define st vst1q_f64
#define add vaddq_f64
#define mul vmulq_n_f64
#define all svptrue_b64()
#define while_ svwhilelt_b64
#define VL svcntd()
#else
typedef float T;
typedef float32x4_t V;
#define ld vld1q_f32
#define st vst1q_f32
#define add vaddq_f32
#define mul vmulq_n_f32
#define all svptrue_b32()
#define while_ svwhilelt_b32
#define VL svcntw()
#endif
#define W ((long)(sizeof(V) / sizeof(T)))

static inline __attribute__((always_inline)) void run(T *d, T a, const T *x, const T *y, long n) {
  for (; n >= 4 * W; n -= 4 * W) {
    V r[4];
#pragma unroll
    for (int j = 0; j < 4; j++) r[j] = add(ld(y + W * j), mul(ld(x + W * j), a));
#pragma unroll
    for (int j = 0; j < 4; j++) st(d + W * j, r[j]);
    d += 4 * W;
    x += 4 * W;
    y += 4 * W;
  }
  long i = 0;
  svbool_t g = while_(i, n);
  while (svptest_first(all, g)) {
    svst1(g, d + i, svadd_x(all, svld1(g, y + i), svmul_x(all, svld1(g, x + i), a)));
    i += VL;
    g = while_(i, n);
  }
}

#ifdef TO
void axpy_to(T *dst, long nd, T a, const T *x, long nx, const T *y, long ny) {
  long n = nx < ny ? nx : ny;
  run(dst, a, x, y, n < nd ? n : nd);
}
#else
void axpy(T a, const T *x, long nx, T *y, long ny) {
  run(y, a, x, y, nx < ny ? nx : ny);
}
#endif
