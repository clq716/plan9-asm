#include <arm_neon.h>
#include <stdint.h>

/* ORs 32 values into one vector. */
static inline uint64x2_t or32(const uint64_t *b) {
  uint64x2_t x[4];
#pragma clang loop unroll(full)
  for (int i = 0; i < 4; i++)
    x[i] = vorrq_u64(vorrq_u64(vld1q_u64(b + 8 * i), vld1q_u64(b + 8 * i + 2)),
                     vorrq_u64(vld1q_u64(b + 8 * i + 4), vld1q_u64(b + 8 * i + 6)));
  return vorrq_u64(vorrq_u64(x[0], x[1]), vorrq_u64(x[2], x[3]));
}

/* ORs the two lanes of a and of b: one 64-bit result per group. */
static inline uint32x4_t fold(uint64x2_t a, uint64x2_t b) {
  return vreinterpretq_u32_u64(vorrq_u64(vzip1q_u64(a, b), vzip2q_u64(a, b)));
}

/* NEON has no 64-bit CLZ: count both halves, and the low one only when the
 * high one is zero. All four groups stay in one vector. */
void widths64_neon(uint8_t *w, const uint64_t *b) {
  uint32x4_t p = fold(or32(b), or32(b + 32)), q = fold(or32(b + 64), or32(b + 96));
  uint32x4_t lo = vuzp1q_u32(p, q), hi = vuzp2q_u32(p, q);
  uint32x4_t n = vaddq_u32(vclzq_u32(hi), vandq_u32(vclzq_u32(lo), vceqzq_u32(hi)));
  uint8x16_t r = vreinterpretq_u8_u32(vsubq_u32(vdupq_n_u32(64), n));
  r = vuzp1q_u8(r, r);
  r = vuzp1q_u8(r, r);
  vst1q_lane_u32((uint32_t *)w, vreinterpretq_u32_u8(r), 0);
}
