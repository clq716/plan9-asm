#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* Returns 1 if lo[b & 15] & hi[b >> 4] is not zero for some byte b. The lookups
 * of a block are collected and tested once; the tail is predicated. */
static inline uint8x16_t hit(uint8x16_t x, uint8x16_t lo, uint8x16_t hi, uint8x16_t k15) {
  return vandq_u8(vqtbl1q_u8(lo, vandq_u8(x, k15)), vqtbl1q_u8(hi, vshrq_n_u8(x, 4)));
}
#define H(k) hit(vld1q_u8(p + 16 * (k)), lo, hi, k15)

long scan_string(const uint8_t *p, long n, const uint8_t *tables) {
  svbool_t all = svptrue_b8();
  if (n >= 128) {
    uint8x16_t lo = vld1q_u8(tables), hi = vld1q_u8(tables + 16), k15 = vdupq_n_u8(15);
    do {
      uint8x16_t a = vorrq_u8(H(0), H(1)), b = vorrq_u8(H(2), H(3));
      uint8x16_t c = vorrq_u8(H(4), H(5)), d = vorrq_u8(H(6), H(7));
      if (vmaxvq_u8(vorrq_u8(vorrq_u8(a, b), vorrq_u8(c, d)))) return 1;
      n -= 128;
      p += 128;
    } while (n >= 128);
  }
  svbool_t t = svwhilelt_b8(0L, n);
  if (!svptest_first(all, t)) return 0;
  svuint8_t lo = svld1rq(all, tables), hi = svld1rq(all, tables + 16);
  svuint8_t acc = svdup_u8(0);
  do {
    svuint8_t x = svld1(t, p);
    svuint8_t l = svtbl(lo, svand_x(all, x, 15)), h = svtbl(hi, svlsr_x(all, x, 4));
    acc = svorr_m(t, acc, svand_x(all, l, h));
    p += svcntb();
    n -= svcntb();
    t = svwhilelt_b8(0L, n);
  } while (svptest_first(all, t));
  return svptest_any(all, svcmpne(all, acc, 0));
}
