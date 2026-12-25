#include <arm_neon.h>
#include <arm_sve.h>

/* y[i] += alpha*x[i] for i < min(nx, ny); product and sum are rounded
 * separately, as MULPS and ADDPS do, so no fmla. */

static inline __attribute__((always_inline)) void tail(float a, const float *x, float *y,
                                                       long i, long n) {
  for (; i < n; i += svcntw()) {
    svbool_t g = svwhilelt_b32(i, n);
    svfloat32_t p = svmul_x(svptrue_b32(), svld1(g, x + i), a);
    svst1(g, y + i, svadd_x(svptrue_b32(), svld1(g, y + i), p));
  }
}

void axpy_neon(float a, const float *x, long nx, float *y, long ny) {
  long n = nx < ny ? nx : ny, i = 0;
  for (; i + 16 <= n; i += 16) {
    float32x4_t r[4];
#pragma unroll
    for (int j = 0; j < 4; j++)
      r[j] = vaddq_f32(vld1q_f32(y + i + 4 * j), vmulq_n_f32(vld1q_f32(x + i + 4 * j), a));
#pragma unroll
    for (int j = 0; j < 4; j++)
      vst1q_f32(y + i + 4 * j, r[j]);
  }
  tail(a, x, y, i, n);
}
