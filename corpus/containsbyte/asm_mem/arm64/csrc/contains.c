#include <arm_sve.h>
#include <stdint.h>

/* Reports whether c occurs among the n bytes at a. */
#define LD(k) svld1_vnum_u8(t, a + i, k)
uint8_t contains(const uint8_t *a, long n, uint8_t c) {
  long i = 0, vl = svcntb();
  svbool_t t = svptrue_b8();
  /* Each comparison is governed by the result of an earlier one: a lane stays set
   * while none of its bytes is c. That saves the predicate ORs. */
  for (; i + 8 * vl <= n; i += 8 * vl) {
    svbool_t x = svcmpne(t, LD(0), c), y = svcmpne(t, LD(1), c);
    x = svcmpne(x, LD(2), c);
    y = svcmpne(y, LD(3), c);
    x = svcmpne(x, LD(4), c);
    y = svcmpne(y, LD(5), c);
    x = svcmpne(x, LD(6), c);
    y = svcmpne(y, LD(7), c);
    if (svptest_any(t, svnand_z(t, x, y))) return 1;
  }
  for (; i < n; i += vl) {
    t = svwhilelt_b8_s64(i, n);
    if (svptest_any(t, svcmpeq(t, LD(0), c))) return 1;
  }
  return 0;
}
