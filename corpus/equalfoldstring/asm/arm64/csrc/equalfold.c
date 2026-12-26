#include <arm_sve.h>
#include <stdint.h>

/* Compares two byte strings of n bytes, ignoring the case of A-Z only. With
 * d = a ^ b a pair is equal if d is 0, or if d is 0x20 and a is a letter. So d
 * without bit 5 of the letters must be zero; the differences of a block are
 * collected and tested once. The tail is predicated. */
static inline svuint8_t diff(svuint8_t a, svuint8_t b) {
  svbool_t all = svptrue_b8();
  svbool_t letter = svcmplt(all, svsub_x(all, svorr_x(all, a, 0x20), 'a'), 26);
  return svand_m(letter, sveor_x(all, a, b), 0xdf);
}
#define D(k) diff(svld1_vnum(all, a, k), svld1_vnum(all, b, k))

_Bool equal_fold(const uint8_t *a, long n, const uint8_t *b, long m) {
  if (n != m) return 0;
  svbool_t all = svptrue_b8();
  long vl = svcntb();
  for (; n >= 4 * vl; n -= 4 * vl, a += 4 * vl, b += 4 * vl) {
    svuint8_t d = svorr_x(all, svorr_x(all, D(0), D(1)), svorr_x(all, D(2), D(3)));
    if (svptest_any(all, svcmpne(all, d, 0))) return 0;
  }
  svbool_t t = svwhilelt_b8(0L, n);
  if (!svptest_first(all, t)) return 1;
  svuint8_t acc = svdup_u8(0);
  do {
    acc = svorr_x(all, acc, diff(svld1(t, a), svld1(t, b)));
    a += vl;
    b += vl;
    n -= vl;
    t = svwhilelt_b8(0L, n);
  } while (svptest_first(all, t));
  return !svptest_any(all, svcmpne(all, acc, 0));
}
