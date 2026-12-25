#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* Checks that every byte is in a range. All vectors are folded into one
 * accumulator that is tested once per block:
 *   default  OR of the bytes, good while the top bit is clear (0x00-0x7f)
 *   -DPRINT  maximum of byte-0x20, good up to 0x5e (0x20-0x7e)
 * The tail is predicated, so nothing outside the string is read. */
#ifdef PRINT
#define VAL(k) vsubq_u8(vld1q_u8(p + 16 * (k)), sp)
#define FOLD vmaxq_u8
#define LIMIT 0x5e
#else
#define VAL(k) vld1q_u8(p + 16 * (k))
#define FOLD vorrq_u8
#define LIMIT 0x7f
#endif

_Bool valid(const uint8_t *p, long n) {
#ifdef PRINT
  uint8x16_t sp = vdupq_n_u8(0x20);
#endif
  for (; n >= 256; n -= 256, p += 256) {
    uint8x16_t a = FOLD(VAL(0), VAL(1)), b = FOLD(VAL(2), VAL(3));
    uint8x16_t c = FOLD(VAL(4), VAL(5)), d = FOLD(VAL(6), VAL(7));
    a = FOLD(a, FOLD(VAL(8), VAL(9))), b = FOLD(b, FOLD(VAL(10), VAL(11)));
    c = FOLD(c, FOLD(VAL(12), VAL(13))), d = FOLD(d, FOLD(VAL(14), VAL(15)));
    if (vmaxvq_u8(FOLD(FOLD(a, b), FOLD(c, d))) > LIMIT) return 0;
  }
  if (n >= 128) {
    uint8x16_t a = FOLD(VAL(0), VAL(1)), b = FOLD(VAL(2), VAL(3));
    uint8x16_t c = FOLD(VAL(4), VAL(5)), d = FOLD(VAL(6), VAL(7));
    if (vmaxvq_u8(FOLD(FOLD(a, b), FOLD(c, d))) > LIMIT) return 0;
    n -= 128;
    p += 128;
  }
  svbool_t all = svptrue_b8(), t = svwhilelt_b8(0L, n);
  svuint8_t acc = svdup_u8(0);
  if (!svptest_first(all, t)) return 1;
  do {
    svuint8_t x = svld1_u8(t, p);
#ifdef PRINT
    acc = svmax_m(t, acc, svsub_x(all, x, 0x20));
#else
    acc = svorr_x(all, acc, x);
#endif
    p += svcntb();
    n -= svcntb();
    t = svwhilelt_b8(0L, n);
  } while (svptest_first(all, t));
  return !svptest_any(all, svcmpgt_n_u8(all, acc, LIMIT));
}
