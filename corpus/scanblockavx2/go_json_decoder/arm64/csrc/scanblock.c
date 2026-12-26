#include <arm_neon.h>
#include <stdint.h>

/* Four masks of 64 bits for the 64 bytes at p: '"', '\\', '[' or '{', ']' or '}'.
 * Each byte of a comparison is reduced to the weight of its bit; three pairwise
 * additions sum eight of them. The masks are narrowed together, two per vector. */
static const uint8_t weights[16] = {1, 2, 4, 8, 16, 32, 64, 128, 1, 2, 4, 8, 16, 32, 64, 128};

#define BIT(v, c) vandq_u8(vceqq_u8(v, vdupq_n_u8(c)), w)
#define MASK(c) vpaddq_u8(vpaddq_u8(BIT(v0, c), BIT(v1, c)), vpaddq_u8(BIT(v2, c), BIT(v3, c)))

void scan_block(const uint8_t *p, uint8_t *m) {
  uint8x16_t w = vld1q_u8(weights), fold = vdupq_n_u8(0xdf);
  uint8x16_t v0 = vld1q_u8(p), v1 = vld1q_u8(p + 16), v2 = vld1q_u8(p + 32), v3 = vld1q_u8(p + 48);
  uint8x16_t a = vpaddq_u8(MASK('"'), MASK('\\'));
  v0 = vandq_u8(v0, fold), v1 = vandq_u8(v1, fold), v2 = vandq_u8(v2, fold), v3 = vandq_u8(v3, fold);
  uint8x16_t b = vpaddq_u8(MASK('['), MASK(']'));
  vst1q_u8(m, a);
  vst1q_u8(m + 16, b);
}
