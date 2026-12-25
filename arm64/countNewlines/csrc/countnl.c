#include <arm_sve.h>
#include <stdint.h>

/* Counts the newlines among the first n bytes at a. len, the length of the slice,
 * is not used. One predicate population count per vector, so no byte-wide counter can overflow. */
long count_newlines(const uint8_t *a, long len, long n) {
  long i = 0, vl = svcntb();
  uint64_t r0 = 0, r1 = 0, r2 = 0, r3 = 0;
  svbool_t t = svptrue_b8();
  for (; i + 4 * vl <= n; i += 4 * vl) {
    r0 += svcntp_b8(t, svcmpeq(t, svld1(t, a + i), (uint8_t)'\n'));
    r1 += svcntp_b8(t, svcmpeq(t, svld1_vnum(t, a + i, 1), (uint8_t)'\n'));
    r2 += svcntp_b8(t, svcmpeq(t, svld1_vnum(t, a + i, 2), (uint8_t)'\n'));
    r3 += svcntp_b8(t, svcmpeq(t, svld1_vnum(t, a + i, 3), (uint8_t)'\n'));
  }
  for (; i < n; i += vl) {
    svbool_t p = svwhilelt_b8_s64(i, n);
    r0 += svcntp_b8(p, svcmpeq(p, svld1(p, a + i), (uint8_t)'\n'));
  }
  return r0 + r1 + r2 + r3;
}
