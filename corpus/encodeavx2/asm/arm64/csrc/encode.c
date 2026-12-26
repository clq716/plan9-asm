#include <arm_neon.h>
#include <stdint.h>
#include "pass.h"

/* Encodes blocks of 24 bytes to 32 characters: the first one always, further ones
 * while 32 bytes remain. lut holds the distances from a value to its character: entry
 * 0 for A-Z, 1 for a-z, then one entry for each value from 52 on. */
typedef struct {
  long written, consumed;
} result;
#define INLINE static inline __attribute__((always_inline))
#define UNROLL _Pragma("clang loop unroll(full)")

static const uint8_t iota[64] = {
#define ROW(x) x, x + 1, x + 2, x + 3, x + 4, x + 5, x + 6, x + 7
    ROW(0), ROW(8), ROW(16), ROW(24), ROW(32), ROW(40), ROW(48), ROW(56)};
/* spreads three bytes b0 b1 b2 to the halfwords b0:b1 and b1:b2; the second row
 * starts at offset 4 */
static const uint8_t spread[32] = {1, 0, 2, 1, 4, 3, 5,  4,  7,  6,  8,  7,  10, 9,  11, 10,
                                   5, 4, 6, 5, 8, 7, 9, 8, 11, 10, 12, 11, 14, 13, 15, 14};

INLINE uint8x16_t chars(uint8x16_t v, uint8x16_t lut) {
  uint8x16_t i = vqsubq_u8(v, vdupq_n_u8(51));
  i = vsubq_u8(i, vcgtq_u8(v, vdupq_n_u8(25)));
  return vaddq_u8(v, vqtbl1q_u8(lut, i));
}

/* One shift moves fields 0 and 2 into the low bytes, another one fields 1 and 3 into
 * the high bytes. */
INLINE uint8x16_t fields(uint8x16_t x, int16x8_t down, int16x8_t up, uint8x16_t low, uint8x16_t m) {
  uint16x8_t h = vreinterpretq_u16_u8(x);
  uint8x16_t a = vreinterpretq_u8_u16(vshlq_u16(h, down)), b = vreinterpretq_u8_u16(vshlq_u16(h, up));
  __asm__("bif %0.16b, %1.16b, %2.16b" : "+w"(a) : "w"(b), "w"(low));
  return vandq_u8(a, m);
}

result encode(uint8_t *dst, long nd, const uint8_t *src, long n, const uint8_t *lutp) {
  uint8x16_t lut = vld1q_u8(lutp);
  uint8_t *d = dst;
  const uint8_t *s = src;
  register uint8x16_t p __asm__("v4") = vld1q_u8(spread), q __asm__("v5") = vld1q_u8(spread + 16);
  register int16x8_t down __asm__("v6") = vreinterpretq_s16_u32(vdupq_n_u32(0xfffafff6)); /* -10, -6 */
  register int16x8_t up __asm__("v7") = vreinterpretq_s16_u32(vdupq_n_u32(0x00080004));
  register uint8x16_t low __asm__("v16") = vreinterpretq_u8_u16(vdupq_n_u16(0xff));
  register uint8x16_t m __asm__("v17") = vdupq_n_u8(63);
  if (n >= 56) {
    /* the whole alphabet in four registers */
    register uint8x16_t t0 __asm__("v0") = chars(vld1q_u8(iota), lut);
    register uint8x16_t t1 __asm__("v1") = chars(vld1q_u8(iota + 16), lut);
    register uint8x16_t t2 __asm__("v2") = chars(vld1q_u8(iota + 32), lut);
    register uint8x16_t t3 __asm__("v3") = chars(vld1q_u8(iota + 48), lut);
    register uint8x16_t x0 __asm__("v24") = vqtbl1q_u8(vld1q_u8(s), p);
    register uint8x16_t x1 __asm__("v25") = vqtbl1q_u8(vld1q_u8(s + 12), p);
    register uint8x16_t x2 __asm__("v26") = vqtbl1q_u8(vld1q_u8(s + 24), p);
    register uint8x16_t x3 __asm__("v27") = vqtbl1q_u8(vld1q_u8(s + 32), q);
    s += 48;
    n -= 48;
#pragma clang loop unroll(disable)
    for (; n >= 56; n -= 48, s += 48, d += 64)
      __asm__ volatile(ENCODE_PASS
                       : "+w"(x0), "+w"(x1), "+w"(x2), "+w"(x3)
                       : [d] "r"(d), [s] "r"(s), "w"(p), "w"(q), "w"(down), "w"(up), "w"(low), "w"(m), "w"(t0),
                         "w"(t1), "w"(t2), "w"(t3)
                       : "memory", "v18", "v19", "v20", "v21", "v22", "v23", "v28", "v29", "v30", "v31");
    uint8x16x4_t t = {{t0, t1, t2, t3}};
    vst1q_u8(d, vqtbl4q_u8(t, fields(x0, down, up, low, m)));
    vst1q_u8(d + 16, vqtbl4q_u8(t, fields(x1, down, up, low, m)));
    vst1q_u8(d + 32, vqtbl4q_u8(t, fields(x2, down, up, low, m)));
    vst1q_u8(d + 48, vqtbl4q_u8(t, fields(x3, down, up, low, m)));
    d += 64;
    if (n < 32) goto done;
  }
  if (n >= 24) { /* here less than 32 only for the first block */
    vst1q_u8(d, chars(fields(vqtbl1q_u8(vld1q_u8(s), p), down, up, low, m), lut));
    vst1q_u8(d + 16, chars(fields(vqtbl1q_u8(vld1q_u8(s + 8), q), down, up, low, m), lut));
    d += 32;
    s += 24;
  }
done:
  return (result){d - dst, s - src};
}
