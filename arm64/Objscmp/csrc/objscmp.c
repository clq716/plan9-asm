#include <arm_neon.h>

/* Bit i of the result: a[i] > b[i], signed, for 24 elements. The six comparison
 * masks are narrowed to one byte per element, weighted and added pairwise. */
unsigned long objscmp(const int32_t *a, const int32_t *b) {
  int32x4_t a0 = vld1q_s32(a), a1 = vld1q_s32(a + 4), a2 = vld1q_s32(a + 8);
  int32x4_t a3 = vld1q_s32(a + 12), a4 = vld1q_s32(a + 16), a5 = vld1q_s32(a + 20);
  int32x4_t b0 = vld1q_s32(b), b1 = vld1q_s32(b + 4), b2 = vld1q_s32(b + 8);
  int32x4_t b3 = vld1q_s32(b + 12), b4 = vld1q_s32(b + 16), b5 = vld1q_s32(b + 20);
#define H(k) vreinterpretq_u16_u32(vcgtq_s32(a##k, b##k))
#define B(x) vreinterpretq_u8_u16(x)
  uint16x8_t h0 = vuzp1q_u16(H(0), H(1)), h1 = vuzp1q_u16(H(2), H(3)), h2 = vuzp1q_u16(H(4), H(5));
  uint8x16_t w = vreinterpretq_u8_u64(vdupq_n_u64(0x8040201008040201));
  uint8x16_t lo = vandq_u8(vuzp1q_u8(B(h0), B(h1)), w);
  uint8x16_t hi = vandq_u8(vcombine_u8(vmovn_u16(h2), vdup_n_u8(0)), w);
  lo = vpaddq_u8(lo, hi);
  lo = vpaddq_u8(lo, lo);
  lo = vpaddq_u8(lo, lo);
  return vgetq_lane_u32(vreinterpretq_u32_u8(lo), 0);
}
