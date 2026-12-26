#include <arm_sve.h>
#include <stdint.h>

/* The first i with xs[2*i] >= k, or n/2. Position without branches: the hits of
 * four vectors are packed into one predicate, whose leading false lanes are
 * counted; without a hit the sum is at least n/2. */
static inline long finish(const uint64_t *xs, long i, long n, uint64_t k) {
  long w = svcntd();
  svbool_t p0 = svwhilelt_b64(i, n), p1 = svwhilelt_b64(i + w, n);
  svbool_t p2 = svwhilelt_b64(i + 2 * w, n), p3 = svwhilelt_b64(i + 3 * w, n);
  const uint64_t *x = xs + i;
  p0 = svcmpge(p0, svld1(p0, x), k);
  p1 = svcmpge(p1, svld1_vnum(p1, x, 1), k);
  p2 = svcmpge(p2, svld1_vnum(p2, x, 2), k);
  p3 = svcmpge(p3, svld1_vnum(p3, x, 3), k);
  p0 = svuzp1_b32(svuzp1_b64(p0, p1), svuzp1_b64(p2, p3));
  svbool_t t = svptrue_b32();
  long r = (i >> 1) + svcntp_b32(t, svbrkb_z(t, p0));
  n >>= 1;
  return r < n ? r : n;
}

/* Only the lanes of the even words take part, so the predicates also skip the
 * values. Each comparison is governed by the result of an earlier one: a lane
 * stays set while all its keys are below k. */
int16_t search_sve(const uint64_t *xs, long n, uint64_t k) {
  long i = 0, w = svcntd();
  svbool_t t = svtrn1_b64(svptrue_b64(), svpfalse_b());
  svbool_t a = svptrue_b64();
  for (; i + 4 * w <= n; i += 4 * w) {
    const uint64_t *p = xs + i;
    svbool_t x = svcmplt(t, svld1(a, p), k);
    svbool_t y = svcmplt(t, svld1_vnum(a, p, 1), k);
    x = svcmplt(x, svld1_vnum(a, p, 2), k);
    y = svcmplt(y, svld1_vnum(a, p, 3), k);
    if (svptest_any(t, svnand_z(t, x, y))) break;
  }
  return finish(xs, i, n, k);
}
