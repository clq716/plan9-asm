#include <arm_neon.h>
#include <stdint.h>

/* ORs 32 values into one vector. */
static inline uint32x4_t or32(const uint32_t *b) {
  uint32x4_t a0 = vld1q_u32(b), a1 = vld1q_u32(b + 4), a2 = vld1q_u32(b + 8), a3 = vld1q_u32(b + 12);
  uint32x4_t a4 = vld1q_u32(b + 16), a5 = vld1q_u32(b + 20), a6 = vld1q_u32(b + 24), a7 = vld1q_u32(b + 28);
  uint32x4_t x = vorrq_u32(vorrq_u32(a0, a1), vorrq_u32(a2, a3));
  uint32x4_t y = vorrq_u32(vorrq_u32(a4, a5), vorrq_u32(a6, a7));
  return vorrq_u32(x, y);
}

/* The four group results stay in one vector: a pairwise maximum of the ORs has
 * the same highest set bit as their OR, and CLZ works per lane. */
void widths32_neon(uint8_t *w, const uint32_t *b) {
  uint32x4_t p = vpmaxq_u32(or32(b), or32(b + 32));
  uint32x4_t q = vpmaxq_u32(or32(b + 64), or32(b + 96));
  uint32x4_t n = vsubq_u32(vdupq_n_u32(32), vclzq_u32(vpmaxq_u32(p, q)));
  uint8x16_t r = vreinterpretq_u8_u32(n);
  r = vuzp1q_u8(r, r);
  r = vuzp1q_u8(r, r);
  vst1q_lane_u32((uint32_t *)w, vreinterpretq_u32_u8(r), 0);
}
