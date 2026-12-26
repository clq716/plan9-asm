/* Drops every item equal to its predecessor. W is the item size: 1 or 2 bytes.
 *
 * Main loop: one bit per item of a 64-byte block, then one table lookup per
 * eight items. Tail: SVE, items widened to 32 bits because COMPACT has no
 * smaller form. The predecessor is always taken from a register and a store
 * never goes past the last item read, so dst == src works. */
#include <arm_neon.h>
#include <arm_neon_sve_bridge.h>
#include <arm_sve.h>
#include <stdint.h>

#include "pack.h"

#if W == 1
typedef uint8_t T;
#define LOAD(p, s) svld1ub_u32(p, s)
#define STORE(p, d, v) svst1b(p, d, v)
#else
typedef uint16_t T;
#define LOAD(p, s) svld1uh_u32(p, s)
#define STORE(p, d, v) svst1h(p, d, v)
#endif

/* all ones for items equal to their predecessor */
static inline uint8x16_t same(uint8x16_t prev, uint8x16_t cur) {
  uint8x16_t before = vextq_u8(prev, cur, 16 - W);
#if W == 1
  return vceqq_u8(before, cur);
#else
  return vreinterpretq_u8_u16(vceqq_u16(vreinterpretq_u16_u8(before), vreinterpretq_u16_u8(cur)));
#endif
}

/* 1 << (item % 8) for every item that differs from its predecessor, one byte
   per eight items */
static inline uint8x8_t mask(uint8x16_t prev, uint8x16_t a, uint8x16_t b, uint8x16_t c, uint8x16_t d) {
  static const uint8_t bits[16] = {1, 2, 4, 8, 16, 32, 64, 128, 1, 2, 4, 8, 16, 32, 64, 128};
  uint8x16_t w = vld1q_u8(bits);
  uint8x16_t ea = same(prev, a), eb = same(a, b), ec = same(b, c), ed = same(c, d);
#if W == 1
  uint8x16_t ab = vpaddq_u8(vbicq_u8(w, ea), vbicq_u8(w, eb));
  uint8x16_t cd = vpaddq_u8(vbicq_u8(w, ec), vbicq_u8(w, ed));
#else
  uint8x16_t ab = vbicq_u8(w, vuzp1q_u8(ea, eb));
  uint8x16_t cd = vbicq_u8(w, vuzp1q_u8(ec, ed));
#endif
  uint8x16_t m = vpaddq_u8(ab, cd);
#if W == 2
  m = vpaddq_u8(m, m);
#endif
  return vget_low_u8(vpaddq_u8(m, m));
}

long dedupe(uint8_t *dst, long dlen, const uint8_t *s, long n) {
  if (n == 0) return 0;
  uint8_t *o = dst;
  uint32_t last = (T)~*(const T *)s; /* the first item differs from it */
  if (n >= 64) {
    uint8x16_t prev = vreinterpretq_u8_u32(vdupq_n_u32(last * (W == 1 ? 0x01010101u : 0x00010001u)));
    do {
      uint8x16_t a = vld1q_u8(s), b = vld1q_u8(s + 16), c = vld1q_u8(s + 32), d = vld1q_u8(s + 48);
            uint8x8_t mv = mask(prev, a, b, c, d);
      uint64_t m = vget_lane_u64(vreinterpret_u64_u8(mv), 0);
      prev = d;
      if (m) { /* long runs of equal items are common in sorted data */
        /* byte i: number of kept items in groups 0 to i */
        uint64_t sum = vget_lane_u64(vreinterpret_u64_u8(vcnt_u8(mv)), 0) * 0x0101010101010101u;
#if W == 1
#define GROUP(v, g)                                                        \
  vst1_u8(o + ((g) ? sum >> (8 * ((g) - 1) & 63) & 255 : 0), \
          vqtbl1_u8(v, vld1_u8(pack[m >> (8 * (g)) & 255])))
#define PAIR(v, g) GROUP(v, g); GROUP(vextq_u8(v, v, 8), g + 1)
        PAIR(a, 0); PAIR(b, 2); PAIR(c, 4); PAIR(d, 6);
        o += sum >> 56;
#else
#define GROUP(v, g)                                                         \
  vst1q_u8((uint8_t *)((uint16_t *)o + ((g) ? sum >> (8 * ((g) - 1) & 63) & 255 : 0)), \
           vqtbl1q_u8(v, vld1q_u8(pack[m >> (8 * (g)) & 255])))
        GROUP(a, 0); GROUP(b, 1); GROUP(c, 2); GROUP(d, 3);
        o += (sum >> 24 & 255) * 2;
#endif
      }
      s += 64;
      n -= 64;
    } while (n >= 64);
    if (n == 0) return o - dst;
#if W == 1
    last = vgetq_lane_u8(prev, 15);
#else
    last = vgetq_lane_u16(vreinterpretq_u16_u8(prev), 7);
#endif
  }
  long left = n / W;
  svbool_t end = svrev_b32(svptrue_pat_b32(SV_VL1));
  svuint32_t prev = svdup_u32(last);
  svbool_t p = svwhilelt_b32(0L, left);
  do {
    svuint32_t v = LOAD(p, (const T *)s);
    svbool_t m = svcmpne(p, v, svsplice(end, prev, v));
    STORE(p, (T *)o, svcompact(m, v));
    o += svcntp_b32(svptrue_b32(), m) * W;
    prev = v;
    s += svcntw() * W;
    left -= svcntw();
    p = svwhilelt_b32(0L, left);
  } while (svptest_first(svptrue_b32(), p));
  return o - dst;
}
