#include <arm_neon.h>
#include <stdint.h>

/* d[i] = 16 bytes at s + i*off for i < min(dn, len); returns the minimum. */
long gather128(uint8_t *restrict d, long dn, const uint8_t *restrict s, long len, unsigned long off) {
  long n = len < dn ? len : dn, m = n;
#define G(k) uint8x16_t x##k = vld1q_u8(s); s += off;
  /* A second pointer: a single one, advanced after each load, allows only one load per cycle. */
  const uint8_t *p = s + 2 * off;
  __asm__("" : "+r"(p));
  while (n >= 4) {
    uint8x16_t x0 = vld1q_u8(s), x1 = vld1q_u8(s + off), x2 = vld1q_u8(p), x3 = vld1q_u8(p + off);
    vst1q_u8(d, x0), vst1q_u8(d + 16, x1), vst1q_u8(d + 32, x2), vst1q_u8(d + 48, x3);
    s += 4 * off, p += 4 * off;
    d += 64;
    n -= 4;
  }
  if (n & 2) {
    G(0) G(1)
    vst1q_u8(d, x0), vst1q_u8(d + 16, x1);
    d += 32;
  }
  if (n & 1) vst1q_u8(d, vld1q_u8(s));
  return m;
}
