/* Minimum and maximum in one pass, NaN-free data. */
#include <arm_neon.h>
#include <arm_sve.h>

typedef struct { float min, max; } pair;

/* NEON for whole blocks of 32 (it sustains more loads plus operations per cycle
   than SVE on this CPU), predicated SVE for the rest. */
pair bounds(const float *a, long n) {
  if (n <= 0) return (pair){0, 0};
  svbool_t t = svptrue_b32();
  svfloat32_t lo = svdup_f32(a[0]), hi = lo;
  long i = 0;
  if (n >= 32) {
    float32x4_t m0 = vld1q_dup_f32(a), m1 = m0, m2 = m0, m3 = m0, m4 = m0, m5 = m0, m6 = m0, m7 = m0;
    float32x4_t M0 = m0, M1 = m0, M2 = m0, M3 = m0, M4 = m0, M5 = m0, M6 = m0, M7 = m0;
    do {
#define S(k) { float32x4_t x = vld1q_f32(a + i + 4 * k); m##k = vminnmq_f32(m##k, x); M##k = vmaxnmq_f32(M##k, x); }
      S(0) S(1) S(2) S(3) S(4) S(5) S(6) S(7)
      i += 32;
    } while (i + 32 <= n);
    m0 = vminnmq_f32(vminnmq_f32(vminnmq_f32(m0, m1), vminnmq_f32(m2, m3)), vminnmq_f32(vminnmq_f32(m4, m5), vminnmq_f32(m6, m7)));
    M0 = vmaxnmq_f32(vmaxnmq_f32(vmaxnmq_f32(M0, M1), vmaxnmq_f32(M2, M3)), vmaxnmq_f32(vmaxnmq_f32(M4, M5), vmaxnmq_f32(M6, M7)));
    lo = svdup_f32(vminnmvq_f32(m0));
    hi = svdup_f32(vmaxnmvq_f32(M0));
  }
  svbool_t p = svwhilelt_b32(i, n);
  while (svptest_first(t, p)) {
    svfloat32_t x = svld1(p, a + i);
    lo = svminnm_m(p, lo, x);
    hi = svmaxnm_m(p, hi, x);
    i += svcntw();
    p = svwhilelt_b32(i, n);
  }
  return (pair){svminnmv(t, lo), svmaxnmv(t, hi)};
}
