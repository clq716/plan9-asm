#include <arm_neon.h>
#include <stdint.h>

/* Four pairs of accumulators for the low and the high two lanes, because UADDW takes
 * two cycles and four start per cycle. An odd pair of elements goes first. */
void vectorsum_neon(uint64_t *res, const uint32_t *a, uint64_t n) {
  uint64x2_t l0 = vdupq_n_u64(0), h0 = l0, l1 = l0, h1 = l0;
  if (n & 2) {
    uint32x4_t x = vld1q_u32(a), y = vld1q_u32(a + 4);
    l0 = vmovl_u32(vget_low_u32(x));
    h0 = vmovl_high_u32(x);
    l1 = vmovl_u32(vget_low_u32(y));
    h1 = vmovl_high_u32(y);
    a += 8;
  }
  n >>= 2;
  if (n) {
    uint64x2_t l2 = vdupq_n_u64(0), h2 = l2, l3 = l2, h3 = l2;
#pragma clang loop unroll(disable)
    do {
      uint32x4_t x = vld1q_u32(a), y = vld1q_u32(a + 4), z = vld1q_u32(a + 8), w = vld1q_u32(a + 12);
      l0 = vaddw_u32(l0, vget_low_u32(x));
      h0 = vaddw_high_u32(h0, x);
      l1 = vaddw_u32(l1, vget_low_u32(y));
      h1 = vaddw_high_u32(h1, y);
      l2 = vaddw_u32(l2, vget_low_u32(z));
      h2 = vaddw_high_u32(h2, z);
      l3 = vaddw_u32(l3, vget_low_u32(w));
      h3 = vaddw_high_u32(h3, w);
      a += 16;
    } while (--n);
    l0 = vaddq_u64(l0, l2);
    h0 = vaddq_u64(h0, h2);
    l1 = vaddq_u64(l1, l3);
    h1 = vaddq_u64(h1, h3);
  }
  vst1q_u64(res, vaddq_u64(l0, l1));
  vst1q_u64(res + 2, vaddq_u64(h0, h1));
}
