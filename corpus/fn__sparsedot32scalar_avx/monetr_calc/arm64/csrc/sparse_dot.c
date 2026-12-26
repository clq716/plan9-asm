/* Sum of dense[indices[k]]*values[k], bit-exact with two running sums, one for
   even and one for odd k. Build with -ffp-contract=off. */
#include <arm_neon.h>
#include <arm_neon_sve_bridge.h>
#include <arm_sve.h>
#include <stdint.h>

/* Up to eight entries are gathered under a predicate, so inactive products are
   zero and adding them changes nothing. The time does not depend on the exact
   count, and short vectors of varying length cause no mispredicted branch. */
float sparse_dot(const float *dense, long nd, const int32_t *idx, const float *val, long n) {
  svbool_t p = svwhilelt_b32(0L, n);
  float32x2_t s = vdup_n_f32(0);
  long i = 0;
  while (svptest_first(svptrue_b32(), p)) {
    svfloat32_t d = svld1_gather_index(p, dense, svld1(p, idx + i));
    svfloat32_t z = svmul_x(svptrue_b32(), d, svld1(p, val + i));
    /* elements 4 to 7; zero if vectors have only 128 bits */
    float32x4_t m = svget_neonq(z), h = svget_neonq(svdupq_lane(z, 1));
    s = vadd_f32(vadd_f32(s, vget_low_f32(m)), vget_high_f32(m));
    s = vadd_f32(vadd_f32(s, vget_low_f32(h)), vget_high_f32(h));
    /* Only elements 0 to 7 were added: i += 4 with 128-bit vectors, otherwise 8. */
    __asm__("incd %0, vl4" : "+r"(i));
    i += 4;
    p = svwhilelt_b32(i, n);
  }
  return vaddv_f32(s);
}
