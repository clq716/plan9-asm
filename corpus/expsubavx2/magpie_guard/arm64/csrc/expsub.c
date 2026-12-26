/* p[i] = expf(p[i]-mx), every product and sum rounded on its own as in the amd64
   original (build with -ffp-contract=off). k holds one constant per row, repeated
   in all eight lanes; factors sit four to a register and are used by lane. */
#include <arm_sve.h>

#define V(i) svdup_f32(k[8 * (i)])
#define S0(j) svfloat32_t x##j = svsub_x(t, svld1_vnum(g, p + i, j), m);
#define S1(j) svfloat32_t n##j = svadd_x(t, svmul_lane(x##j, c0, 0), 0.5f);
#define S2(j) n##j = svrintm_x(t, n##j);
#define S3(j) svfloat32_t r##j = svsub_x(t, x##j, svmul_lane(n##j, c0, 1));
#define S4(j) r##j = svsub_x(t, r##j, svmul_lane(n##j, c0, 2)); svint32_t e##j = svlsl_x(t, svcvt_s32_x(t, n##j), 23);
#define P0(j) svfloat32_t y##j = svadd_x(t, svmul_lane(r##j, c0, 3), p1);
#define P1(j) y##j = svadd_x(t, svmul_x(t, y##j, r##j), p2);
#define P2(j) y##j = svadd_x(t, svmul_x(t, y##j, r##j), p3);
#define P3(j) y##j = svadd_x(t, svmul_x(t, y##j, r##j), p4);
#define P4(j) y##j = svadd_x(t, svmul_x(t, y##j, r##j), p5);
#define E0(j) y##j = svmul_x(t, y##j, svmul_x(t, r##j, r##j));
#define E1(j) y##j = svadd_x(t, svadd_x(t, y##j, r##j), 1.0f);
#define E2(j) y##j = svreinterpret_f32(svadd_x(t, svreinterpret_s32(y##j), e##j));
/* the comparisons are false for NaN */
#define E3(j) y##j = svsel(svcmpgt(t, x##j, hi), inf, y##j);
#define E4(j) y##j = svreinterpret_f32(svdup_u32_m(svreinterpret_u32(y##j), svcmplt(t, x##j, lo), 0));
#define E5(j) svst1_vnum(g, p + i, j, y##j);
#define ALL(E) E(S0) E(S1) E(S2) E(S3) E(S4) E(P0) E(P1) E(P2) E(P3) E(P4) E(E0) E(E1) E(E2) E(E3) E(E4) E(E5)
#define X1(S) S(0)
#define X2(S) S(0) S(1)
#define X4(S) S(0) S(1) S(2) S(3)

void expsub(float *p, long n, float mx, const float *k) {
  svbool_t t = svptrue_b32();
  svfloat32_t c0 = svdupq_f32(k[0], k[16], k[24], k[32]), m = svdup_f32(mx);
  svfloat32_t p1 = V(5), p2 = V(6), p3 = V(7), p4 = V(8), p5 = V(9), lo = V(11), hi = V(12), inf = V(13);
  long i = 0, vl = svcntw();
  /* long dependency chains: four interleaved vectors are 13% faster than three */
  for (; i + 4 * vl <= n; i += 4 * vl) {
    svbool_t g = t;
    ALL(X4)
  }
  if (i + 2 * vl <= n) {
    svbool_t g = t;
    ALL(X2)
    i += 2 * vl;
  }
  svbool_t g = svwhilelt_b32(i, n);
  while (svptest_first(t, g)) {
    ALL(X1)
    i += vl;
    g = svwhilelt_b32(i, n);
  }
}
