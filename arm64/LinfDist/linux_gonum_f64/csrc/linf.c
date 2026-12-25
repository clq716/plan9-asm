/* Largest |s[i]-t[i]|. Without NaN every grouping gives the same result. FMAX
   keeps a NaN, so a NaN result selects the second loop, which has the lanes
   and the NaN rule of the amd64 original. */
#include <arm_neon.h>
#include <arm_sve.h>
#include <arm_neon_sve_bridge.h>

#define D(j) vabdq_f64(vld1q_f64(x + (j)), vld1q_f64(y + (j)))

double linf(const double *x, long n, const double *y, long ny) {
  if (ny < n) n = ny;
  if (n <= 0) return 0;
  svbool_t t = svptrue_b64();
  svfloat64_t r = svdup_f64(0);
  long i = 0;
  if (n >= 16) {
    float64x2_t m0 = vdupq_n_f64(0), m1 = m0, m2 = m0, m3 = m0, m4 = m0, m5 = m0, m6 = m0, m7 = m0;
    for (; i + 16 <= n; i += 16) {
#define S(k) m##k = vmaxq_f64(m##k, D(i + 2 * k));
      S(0) S(1) S(2) S(3) S(4) S(5) S(6) S(7)
    }
    m0 = vmaxq_f64(vmaxq_f64(vmaxq_f64(m0, m1), vmaxq_f64(m2, m3)), vmaxq_f64(vmaxq_f64(m4, m5), vmaxq_f64(m6, m7)));
    r = svdupq_lane(svset_neonq(svundef_f64(), m0), 0);
  }
  if (i < n) {
    svbool_t p = svwhilelt_b64(i, n);
    do {
      r = svmax_m(p, r, svabd_x(p, svld1(p, x + i), svld1(p, y + i)));
      i += svcntd();
      p = svwhilelt_b64(i, n);
    } while (svptest_first(t, p));
  }
  double m = svmaxv(t, r);
  if (__builtin_expect(m == m, 1)) return m;

  /* A NaN replaces the maximum of its lane and is replaced by the next value.
     Sixteen elements without NaN count as one pair of their maxima. */
  float64x2_t a = vdupq_n_f64(0);
  while (n >= 2) {
    long k = 2;
    if (n >= 16) {
      float64x2_t d = vmaxq_f64(vmaxq_f64(vmaxq_f64(D(0), D(2)), vmaxq_f64(D(4), D(6))),
                                vmaxq_f64(vmaxq_f64(D(8), D(10)), vmaxq_f64(D(12), D(14))));
      k = 16;
      if (vminvq_u32(vreinterpretq_u32_u64(vceqq_f64(d, d)))) {
        a = vbslq_f64(vcgtq_f64(a, d), a, d);
        n -= 16, x += 16, y += 16;
        continue;
      }
    }
    n -= k;
    do {
      float64x2_t d = D(0);
      a = vbslq_f64(vcgtq_f64(a, d), a, d);
      x += 2, y += 2;
    } while (k -= 2);
  }
  double lo = a[0], hi = a[1];
  if (n) {
    double d = vabdd_f64(*x, *y);
    lo = lo > d ? lo : d;
  }
  return hi > lo ? hi : lo;
}
