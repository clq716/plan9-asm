#include <arm_neon.h>
#include <stdint.h>
#include "pass.h"

/* Decodes blocks of 32 characters to 24 bytes while 45 characters remain, up to the
 * first block with a foreign character.
 *
 * lut holds the distances from a character to its value by high nibble (one less for
 * '/') and 16 flags by low nibble; a character is foreign if they meet the flags of its
 * high nibble. With -DURI '_' is replaced by '/' first. */
typedef struct {
  long written, consumed;
} result;
#define INLINE static inline __attribute__((always_inline))
#define UNROLL _Pragma("clang loop unroll(full)")

/* inputs of at least this length translate through a table of all characters */
#ifndef THRESHOLD
#define THRESHOLD 333
#endif

static const uint8_t high_flags[16] = {0x10, 0x10, 1,    2,    4,    8,    4,    8,
                                       0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x10};
static const uint8_t iota[96] = {
#define ROW(x) x, x + 1, x + 2, x + 3, x + 4, x + 5, x + 6, x + 7
    ROW(32), ROW(40), ROW(48), ROW(56), ROW(64), ROW(72), ROW(80), ROW(88), ROW(96), ROW(104), ROW(112), ROW(120)};
/* the lower three bytes of every word, highest first, from two registers */
static const uint8_t order[48] = {2, 1,  0,  6,  5,  4,  10, 9,  8,  14, 13, 12, 18, 17, 16, 22,
                                  5, 4,  10, 9,  8,  14, 13, 12, 18, 17, 16, 22, 21, 20, 26, 25,
                                  8, 14, 13, 12, 18, 17, 16, 22, 21, 20, 26, 25, 24, 30, 29, 28};

/* otherwise clang reloads the constant in every pass */
#define KEEP(x) __asm__("" : "+w"(x))

typedef struct {
  uint8x16_t distance, low, high;
} tables;

INLINE uint8x16_t normalize(uint8x16_t c) {
#ifdef URI
  uint8x16_t u = vceqq_u8(c, vdupq_n_u8('_'));
  __asm__("bit %0.16b, %1.16b, %2.16b" : "+w"(c) : "w"(vdupq_n_u8('/')), "w"(u));
#endif
  return c;
}

INLINE uint8x16_t value(uint8x16_t c, tables t, uint8x16_t *bad) {
  c = normalize(c);
  uint8x16_t h = vshrq_n_u8(c, 4), l = vandq_u8(c, vdupq_n_u8(15));
  *bad = vandq_u8(vqtbl1q_u8(t.low, l), vqtbl1q_u8(t.high, h));
  h = vaddq_u8(h, vceqq_u8(c, vdupq_n_u8('/')));
  return vaddq_u8(c, vqtbl1q_u8(t.distance, h));
}

#define TABLES {vld1q_u8(lutp), vld1q_u8(lutp + 16), vld1q_u8(high_flags)}

/* Values with bit 6 set for the 16 characters from 16 * HIGH on, 0 for the foreign
 * ones. The distance is the same for a whole row, except for '/' and '_'. */
#define ROW_VALUES(HIGH)                                                                         ({                                                                                               uint8x16_t c = vld1q_u8(iota + 16 * (HIGH - 2)), h = vdupq_laneq_u8(t.distance, HIGH);         uint8x16_t e = vandq_u8(t.low, vdupq_n_u8(high_flags[HIGH])), v;                               if (HIGH == 2) h = vqtbl1q_u8(t.distance, vaddq_u8(vceqq_u8(c, vdupq_n_u8('/')), vdupq_n_u8(2)));     v = vaddq_u8(c, h);                                                                            if (HIGH == LAST) v = value(c, t, &e);                                                         vandq_u8(vorrq_u8(v, vdupq_n_u8(0x40)), vceqzq_u8(e));                                       })
#ifdef URI
#define LAST 5
#else
#define LAST -1
#endif

INLINE uint64_t any(uint8x16_t x) {
  uint32x4_t y = vreinterpretq_u32_u8(x);
  return vgetq_lane_u64(vreinterpretq_u64_u32(vpmaxq_u32(y, y)), 0);
}

/* Four values to the lower 24 bits of a word. The bits above them, and bits 6 and 7
 * of the values, do not matter. */
INLINE uint8x16_t join(uint8x16_t v) {
  uint16x8_t x = vreinterpretq_u16_u8(v);
  uint32x4_t y = vreinterpretq_u32_u16(vsliq_n_u16(vshrq_n_u16(x, 8), x, 6));
  return vreinterpretq_u8_u32(vsliq_n_u32(vshrq_n_u32(y, 16), y, 12));
}

INLINE void store48(uint8_t *d, uint8x16_t v0, uint8x16_t v1, uint8x16_t v2, uint8x16_t v3, uint8x16_t k0,
                    uint8x16_t k1, uint8x16_t k2) {
  uint8x16_t p0 = join(v0), p1 = join(v1), p2 = join(v2), p3 = join(v3);
  vst1q_u8(d, vqtbl2q_u8((uint8x16x2_t){{p0, p1}}, k0));
  vst1q_u8(d + 16, vqtbl2q_u8((uint8x16x2_t){{p1, p2}}, k1));
  vst1q_u8(d + 32, vqtbl2q_u8((uint8x16x2_t){{p2, p3}}, k2));
}

result decode(uint8_t *dst, long nd, const uint8_t *src, long n, const uint8_t *lutp) {
  uint8_t *d = dst;
  const uint8_t *s = src;
  register uint8x16_t k0 __asm__("v16") = vld1q_u8(order), k1 __asm__("v17") = vld1q_u8(order + 16);
  register uint8x16_t k2 __asm__("v18") = vld1q_u8(order + 32);
  KEEP(k0);
  KEEP(k1);
  KEEP(k2);
  if (n >= THRESHOLD) {
    tables t = TABLES;
    register uint8x16_t f __asm__("v6") = vdupq_n_u8(0x40);
    register uint8x16_t g __asm__("v7") = vdupq_n_u8(0x20);
    KEEP(f);
    KEEP(g);
    register uint8x16_t a0 __asm__("v4") = ROW_VALUES(2), a1 __asm__("v5") = ROW_VALUES(3);
    register uint8x16_t b0 __asm__("v0") = ROW_VALUES(4), b1 __asm__("v1") = ROW_VALUES(5);
    register uint8x16_t b2 __asm__("v2") = ROW_VALUES(6), b3 __asm__("v3") = ROW_VALUES(7);
    uint8x16x2_t a = {{a0, a1}};
    uint8x16x4_t b = {{b0, b1, b2, b3}};
#define LOOKUP(c) vorrq_u8(vqtbl4q_u8(b, veorq_u8(c, f)), vqtbl2q_u8(a, veorq_u8(c, g)))
    register uint8x16_t v0 __asm__("v24") = LOOKUP(vld1q_u8(s));
    register uint8x16_t v1 __asm__("v25") = LOOKUP(vld1q_u8(s + 16));
    register uint8x16_t v2 __asm__("v26") = LOOKUP(vld1q_u8(s + 32));
    register uint8x16_t v3 __asm__("v27") = LOOKUP(vld1q_u8(s + 48));
    register uint8x16_t ok __asm__("v19");
    ok = vdupq_n_u8(vminvq_u8(vandq_u8(vandq_u8(v0, v1), vandq_u8(v2, v3))));
    /* v0-v3 hold the values of the 64 characters at s, checked by ok */
#pragma clang loop unroll(disable)
    while (vgetq_lane_u32(vreinterpretq_u32_u8(ok), 0) & 0x40) {
      s += 64;
      n -= 64;
      if (n < 77) {
        store48(d, v0, v1, v2, v3, k0, k1, k2);
        d += 48;
        break;
      }
      __asm__ volatile(DECODE_PASS
                       : "+w"(v0), "+w"(v1), "+w"(v2), "+w"(v3), "=w"(ok)
                       : [d] "r"(d), [s] "r"(s), "w"(k0), "w"(k1), "w"(k2), "w"(a0), "w"(a1), "w"(b0), "w"(b1),
                         "w"(b2), "w"(b3), "w"(f), "w"(g)
                       : "memory", "v20", "v21", "v22", "v23", "v28", "v29", "v30", "v31");
      d += 48;
    }
  }
  else if (n >= 77) {
    tables t = TABLES;
    do {
      uint8x16_t v[4], e[4];
      UNROLL for (int j = 0; j < 4; j++) v[j] = value(vld1q_u8(s + 16 * j), t, &e[j]);
      if (any(vorrq_u8(vorrq_u8(e[0], e[1]), vorrq_u8(e[2], e[3])))) break;
      store48(d, v[0], v[1], v[2], v[3], k0, k1, k2);
      n -= 64, s += 64, d += 48;
    } while (n >= 77);
  }
  /* Less than 77 characters are left, or one of the next 64 is foreign: in both cases
   * at most one more block of 32 is decoded. */
  if (n >= 45) {
    tables t = TABLES;
    uint8x16_t e0, e1, v0 = value(vld1q_u8(s), t, &e0), v1 = value(vld1q_u8(s + 16), t, &e1);
    if (!any(vorrq_u8(e0, e1))) {
      uint8x16x2_t p = {{join(v0), join(v1)}};
      vst1q_u8(d, vqtbl2q_u8(p, k0));
      vst1_u8(d + 16, vqtbl1_u8(p.val[1], vget_low_u8(k1)));
      s += 32;
      d += 24;
    }
  }
  return (result){d - dst, s - src};
}
