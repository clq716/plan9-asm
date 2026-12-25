#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* Checks that every byte is in 0x20-0x7e: the maximum of byte-0x20 may be up to 0x5e.
 * Blocks of up to eight rounds of 128 bytes collect eight maxima, which are tested once
 * per block. The tail is predicated, so nothing outside the string is read. */
#define VAL(k) vsubq_u8(vld1q_u8(p + 16 * (k)), sp)
#define LIMIT 0x5e

_Bool valid(const uint8_t *p, long n) {
  uint8x16_t sp = vdupq_n_u8(0x20);
  while (n >= 128) {
    long k = n >> 7;
    if (k > 8) k = 8;
    n -= k << 7;
    uint8x16_t a0 = VAL(0), a1 = VAL(1), a2 = VAL(2), a3 = VAL(3);
    uint8x16_t a4 = VAL(4), a5 = VAL(5), a6 = VAL(6), a7 = VAL(7);
    p += 128;
#pragma clang loop unroll(disable)
    while (--k) {
      a0 = vmaxq_u8(a0, VAL(0)), a1 = vmaxq_u8(a1, VAL(1));
      a2 = vmaxq_u8(a2, VAL(2)), a3 = vmaxq_u8(a3, VAL(3));
      a4 = vmaxq_u8(a4, VAL(4)), a5 = vmaxq_u8(a5, VAL(5));
      a6 = vmaxq_u8(a6, VAL(6)), a7 = vmaxq_u8(a7, VAL(7));
      p += 128;
    }
    a0 = vmaxq_u8(vmaxq_u8(a0, a1), vmaxq_u8(a2, a3));
    a4 = vmaxq_u8(vmaxq_u8(a4, a5), vmaxq_u8(a6, a7));
    if (vmaxvq_u8(vmaxq_u8(a0, a4)) > LIMIT) return 0;
  }
  svbool_t all = svptrue_b8(), t = svwhilelt_b8(0L, n);
  svuint8_t acc = svdup_u8(0);
  if (!svptest_first(all, t)) return 1;
  do {
    svuint8_t x = svld1_u8(t, p);
    acc = svmax_m(t, acc, svsub_x(all, x, 0x20));
    p += svcntb();
    n -= svcntb();
    t = svwhilelt_b8(0L, n);
  } while (svptest_first(all, t));
  return !svptest_any(all, svcmpgt_n_u8(all, acc, LIMIT));
}
