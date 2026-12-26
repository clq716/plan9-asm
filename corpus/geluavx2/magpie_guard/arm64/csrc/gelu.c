#include <arm_sve.h>
#include <stdint.h>

/* row[i] = gelu(row[i]+bias[i])*smooth[i], every product and sum rounded on
 * its own as in the amd64 original. The rewrites below keep every bit:
 *  - expf is evaluated for -s with s = z*z >= 0, so the reduced argument is
 *    kept negated (r = -x) and the additions of expf turn into subtractions;
 *  - s is clamped at 87.3 instead of zeroing expf below -87.3: the product with
 *    expf is then so small that 1 - product rounds to 1 either way;
 *  - expf(x > 88.7) = +Inf cannot happen for -s, that test is left out;
 *  - the sign of x is copied into e, which differs from "z < 0" only for -0,
 *    where the final product is -0 in both cases, and for NaN.
 * k holds one constant per row, repeated in all eight lanes. Factors sit four
 * to a register and are used by lane (c0, c1), which leaves enough registers
 * to interleave three vectors; the two long dependency chains (y and q) would
 * otherwise limit the speed. */

#define V(i) svdup_f32(k[8 * (i)])
#define LOAD(j)                                                                         \
  svfloat32_t x##j = svadd_x(t, svld1_vnum(g, row + i, j), svld1_vnum(g, bias + i, j)); \
  svfloat32_t u##j = svmul_lane(x##j, c1, 0); /* z = x/sqrt(2) */                       \
  svfloat32_t r##j = svmul_x(t, u##j, u##j);
#define S1(j) u##j = svmul_lane(svabs_x(t, u##j), c1, 1);
#define S2(j) u##j = svadd_x(t, u##j, 1.0f);
#define S3(j) r##j = svmin_x(t, r##j, lim);
#define S4(j) u##j = svdivr_x(t, u##j, one);
#define S5(j) svfloat32_t m##j = svsubr_x(t, svmul_lane(r##j, c0, 0), 0.5f);
#define S6(j) m##j = svrintm_x(t, m##j);
#define S7(j) r##j = svadd_x(t, r##j, svmul_lane(m##j, c0, 1));
#define S8(j)                                       \
  r##j = svadd_x(t, r##j, svmul_lane(m##j, c0, 2)); \
  svint32_t n##j = svcvt_s32_x(t, m##j);
#define P0(j)                                                 \
  svfloat32_t y##j = svsub_x(t, p1, svmul_lane(r##j, c0, 3)); \
  svfloat32_t q##j = svsub_x(t, svmul_lane(u##j, c1, 2), a4);
#define P1(j)                                    \
  y##j = svsub_x(t, p2, svmul_x(t, y##j, r##j)); \
  q##j = svadd_x(t, a3, svmul_x(t, q##j, u##j));
#define P2(j)                                    \
  y##j = svsub_x(t, p3, svmul_x(t, y##j, r##j)); \
  q##j = svsub_x(t, svmul_x(t, q##j, u##j), a2);
#define P3(j)                                    \
  y##j = svsub_x(t, p4, svmul_x(t, y##j, r##j)); \
  q##j = svadd_x(t, a1, svmul_x(t, q##j, u##j));
#define P4(j)                                    \
  y##j = svsub_x(t, p5, svmul_x(t, y##j, r##j)); \
  q##j = svmul_x(t, q##j, u##j);
#define E0(j) y##j = svmul_x(t, y##j, svmul_x(t, r##j, r##j));
#define E1(j) y##j = svadd_x(t, svsub_x(t, y##j, r##j), 1.0f);
#define E2(j) q##j = svmul_x(t, q##j, svscale_x(t, y##j, n##j));
#define E3(j)                                                                                 \
  q##j = svsubr_x(t, q##j, 1.0f);                                                             \
  q##j = svreinterpret_f32(sveor_x(t, svreinterpret_u32(q##j),                                \
                                   svand_x(t, svreinterpret_u32(x##j), 0x80000000u)));        \
  q##j = svadd_x(t, q##j, 1.0f);
#define E4(j) x##j = svmul_x(t, svmul_x(t, x##j, 0.5f), q##j);
#define E5(j) svst1_vnum(g, row + i, j, svmul_x(t, x##j, svld1_vnum(g, smooth + i, j)));
#define ALL(E)                                                               \
  E(LOAD) E(S1) E(S2) E(S3) E(S4) E(S5) E(S6) E(S7) E(S8) E(P0) E(P1) E(P2)  \
  E(P3) E(P4) E(E0) E(E1) E(E2) E(E3) E(E4) E(E5)
#define X1(S) S(0)
#define X3(S) S(0) S(1) S(2)

void gelu_sve(float *row, const float *bias, const float *smooth, long n, const float *k) {
  svbool_t t = svptrue_b32();
  svfloat32_t c0 = svdupq_f32(k[0], k[16], k[24], k[32]), c1 = svdupq_f32(k[120], k[128], k[136], 0);
  svfloat32_t p1 = V(5), p2 = V(6), p3 = V(7), p4 = V(8), p5 = V(9), one = V(10),
              lim = svneg_x(t, V(11)), a4 = V(18), a3 = V(19), a2 = V(20), a1 = V(21);
  long i = 0, vl = svcntw();
  for (; i + 3 * vl <= n; i += 3 * vl) {
    svbool_t g = t;
    ALL(X3)
  }
  for (; i < n; i += vl) {
    svbool_t g = svwhilelt_b32(i, n);
    ALL(X1)
  }
}
