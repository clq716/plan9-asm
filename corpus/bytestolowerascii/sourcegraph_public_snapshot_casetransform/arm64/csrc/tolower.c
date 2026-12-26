#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* Copies n bytes and adds 0x20 to the letters A-Z. dst may be src.
 * TBL gives the amount to add: a letter becomes an index of 1 to 26 when bit 6 is flipped,
 * all other bytes become 0, 27 to 31 or an index outside the table, which reads 0. */
#define C 0x20
static const uint8_t add[32] = {0, C, C, C, C, C, C, C, C, C, C, C, C, C,
                                C, C, C, C, C, C, C, C, C, C, C, C, C};
#undef C
#define L(k) uint8x16_t x##k = vld1q_u8(src + 16 * (k))
#define T(k) x##k = vaddq_u8(x##k, vqtbl2q_u8(tab, veorq_u8(x##k, flip)))
#define P(k) vst1q_u8(dst + 16 * (k), x##k)

void lower(uint8_t *dst, long m, const uint8_t *src, long n) {
  if (m < n) n = m;
  if (n >= 64) {
    uint8x16x2_t tab = vld1q_u8_x2(add);
    uint8x16_t flip = vdupq_n_u8(0x40);
#pragma clang loop unroll(disable)
    for (; n >= 128; n -= 128, src += 128, dst += 128) {
      L(0); L(1); L(2); L(3); L(4); L(5); L(6); L(7);
      T(0); T(1); T(2); T(3); T(4); T(5); T(6); T(7);
      P(0); P(1); P(2); P(3); P(4); P(5); P(6); P(7);
    }
#pragma clang loop unroll(disable)
    for (; n >= 32; n -= 32, src += 32, dst += 32) {
      L(0); L(1);
      T(0); T(1);
      P(0); P(1);
    }
  }
  svbool_t all = svptrue_b8();
  long vl = svcntb();
  svbool_t t = svwhilelt_b8(0L, n);
  while (svptest_first(all, t)) {
    svuint8_t x = svld1(t, src);
    svst1(t, dst, svorr_m(svcmplt(all, svsub_x(all, x, 'A'), 26), x, 0x20));
    src += vl;
    dst += vl;
    n -= vl;
    t = svwhilelt_b8(0L, n);
  }
}
