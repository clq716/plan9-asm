#include <arm_sve.h>
#include <stdint.h>

/* Counts equal bytes with one predicate population count per vector, so no
 * byte-wide accumulator can overflow. The tail is predicated. */
long count_sve(const uint8_t *a, long n, uint8_t c) {
  long block = svcntb() * 4;
  uint64_t r0 = 0, r1 = 0, r2 = 0, r3 = 0;
  svbool_t t = svptrue_b8();
  for (; n >= block; n -= block, a += block) {
    r0 += svcntp_b8(t, svcmpeq(t, svld1(t, a), c));
    r1 += svcntp_b8(t, svcmpeq(t, svld1_vnum(t, a, 1), c));
    r2 += svcntp_b8(t, svcmpeq(t, svld1_vnum(t, a, 2), c));
    r3 += svcntp_b8(t, svcmpeq(t, svld1_vnum(t, a, 3), c));
  }
#pragma clang loop unroll(disable)
  for (; n > 0; n -= svcntb(), a += svcntb()) {
    svbool_t p = svwhilelt_b8(0L, n);
    r0 += svcntp_b8(p, svcmpeq(p, svld1(p, a), c));
  }
  return r0 + r1 + r2 + r3;
}
