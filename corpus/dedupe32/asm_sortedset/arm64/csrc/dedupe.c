/* Drops every item equal to its predecessor. W is the item size: 16 or 32
 * bytes. Every item is written; an item equal to its predecessor is written
 * over it, which changes nothing. No store passes the read position, so
 * dst == src works.
 *
 * Four items per step: compares in vector registers and running sums of the
 * results as store positions, because cmp, ccmp and cinc share two units. */
#include <arm_neon.h>
#include <stdint.h>

#define LD(i) vld1q_u8(s + 16 * (i))
#define EQ(a, b) vreinterpretq_u32_u64(vceqq_u64(vreinterpretq_u64_u8(a), vreinterpretq_u64_u8(b)))
#define BOTH(a, b) vpminq_u32(a, b)

long dedupe(uint8_t *dst, long dlen, const uint8_t *s, long n) {
  if (n == 0) return 0;
  uint8_t *o = dst; /* the last item kept */
  uint8x16_t p0 = LD(0);
#if W == 32
  uint8x16_t p1 = LD(1);
#endif
  for (; n >= 4 * W; n -= 4 * W) {
#if W == 16
    uint8x16_t a = LD(0), b = LD(1), c = LD(2), d = LD(3);
    uint32x4_t e = BOTH(BOTH(EQ(p0, a), EQ(a, b)), BOTH(EQ(b, c), EQ(c, d)));
    p0 = d;
#else
    uint8x16_t a = LD(0), a1 = LD(1), b = LD(2), b1 = LD(3), c = LD(4), c1 = LD(5), d = LD(6), d1 = LD(7);
#define EQ2(x, y) vandq_u32(EQ(x, y), EQ(x##1, y##1))
    uint32x4_t e = BOTH(BOTH(vandq_u32(EQ(p0, a), EQ(p1, a1)), EQ2(a, b)), BOTH(EQ2(b, c), EQ2(c, d)));
    p0 = d;
    p1 = d1;
#endif
    /* W for every item kept, times 0x0001...: running sums */
    uint16x4_t keep = vbic_u16(vdup_n_u16(W), vmovn_u32(e));
    uint64_t sum = vget_lane_u64(vreinterpret_u64_u16(keep), 0) * 0x0001000100010001u;
#if W == 16
#define PUT(v, x) vst1q_u8(o + (x), v)
#else
#define PUT(v, x) { uint8_t *q = o + (x); vst1q_u8(q, v); vst1q_u8(q + 16, v##1); }
#endif
    PUT(a, sum & 0xffff);
    PUT(b, sum >> 16 & 0xffff);
    PUT(c, sum >> 32 & 0xffff);
    o += sum >> 48;
    PUT(d, 0);
    s += 4 * W;
  }
#pragma clang loop unroll(disable)
  for (; n; n -= W) {
    uint8x16_t a = LD(0);
#if W == 16
    uint32x4_t e = EQ(p0, a);
#else
    uint8x16_t a1 = LD(1);
    uint32x4_t e = vandq_u32(EQ(p0, a), EQ(p1, a1));
    p1 = a1;
#endif
    p0 = a;
    e = BOTH(e, e);
    o += vgetq_lane_u64(vreinterpretq_u64_u32(e), 0) + 1 ? W : 0;
    PUT(a, 0);
    s += W;
  }
  return o - dst + W;
}
