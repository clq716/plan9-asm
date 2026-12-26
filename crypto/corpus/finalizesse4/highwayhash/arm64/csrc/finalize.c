#include "highway.h"

// Each of the 4, 6 or 10 rounds absorbs v0 with its halves and the 32-bit
// halves of every word exchanged.
void finalize_neon(uint8_t *out, long n, uint64_t *w) {
  LOAD_STATE;
  int rounds = n == 8 ? 4 : n == 16 ? 6 : 10;
  for (;;) {
    v10 = vaddq_u64(v10, vreinterpretq_u64_u32(vrev64q_u32(vreinterpretq_u32_u64(v01))));
    v11 = vaddq_u64(v11, vreinterpretq_u64_u32(vrev64q_u32(vreinterpretq_u32_u64(v00))));
    ROUND;
    v10 = vaddq_u64(v10, ZIP(v00));
    v11 = vaddq_u64(v11, ZIP(v01));
    if (--rounds == 0) break;
  }
  STORE_STATE;
  if (n == 8) {
    vst1_u64((uint64_t *)out, vget_low_u64(vaddq_u64(vaddq_u64(v00, m00), vaddq_u64(v10, m10))));
    return;
  }
  D a0 = vaddq_u64(v00, m00), b1 = vaddq_u64(v11, m11);
  if (n == 16) {
    vst1q_u64((uint64_t *)out, vaddq_u64(a0, b1));
    return;
  }
  // Each half of the result is a ^ (b << 1) ^ (b << 2) with the top two bits of
  // the 128-bit number b cleared. l and h hold the low and high words of both.
  D a1 = vaddq_u64(v01, m01), b0 = vaddq_u64(v10, m10);
  D l = vuzp1q_u64(b0, b1), h = vuzp2q_u64(b0, b1);
  D rl = veorq_u64(vuzp1q_u64(a0, a1), veorq_u64(vshlq_n_u64(l, 1), vshlq_n_u64(l, 2)));
  h = vandq_u64(h, vdupq_n_u64(0x3fffffffffffffff));
  D rh = veorq_u64(vuzp2q_u64(a0, a1), veorq_u64(vshlq_n_u64(h, 1), vshlq_n_u64(h, 2)));
  rh = veorq_u64(rh, veorq_u64(vshrq_n_u64(l, 63), vshrq_n_u64(l, 62)));
  vst1q_u64((uint64_t *)out, vzip1q_u64(rl, rh));
  vst1q_u64((uint64_t *)out + 2, vzip2q_u64(rl, rh));
}
