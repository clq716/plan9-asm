#include <arm_neon.h>
#include <stdint.h>

/* 24 lanes in twelve accumulators; every one is used twice per block, which leaves
 * enough time for the two cycles of UADDW. */
void vectorsum_e6_neon(uint64_t *res, const uint32_t *a, uint64_t n) {
  uint64x2_t s[12];
#pragma clang loop unroll(full)
  for (int i = 0; i < 12; i++) s[i] = vdupq_n_u64(0);
  n >>= 3;
#pragma clang loop unroll(disable)
  while (n) {
    s[0] = vaddw_u32(s[0], vget_low_u32(vld1q_u32(a + 0)));
    s[1] = vaddw_high_u32(s[1], vld1q_u32(a + 0));
    s[2] = vaddw_u32(s[2], vget_low_u32(vld1q_u32(a + 4)));
    s[3] = vaddw_high_u32(s[3], vld1q_u32(a + 4));
    s[4] = vaddw_u32(s[4], vget_low_u32(vld1q_u32(a + 8)));
    s[5] = vaddw_high_u32(s[5], vld1q_u32(a + 8));
    s[6] = vaddw_u32(s[6], vget_low_u32(vld1q_u32(a + 12)));
    s[7] = vaddw_high_u32(s[7], vld1q_u32(a + 12));
    s[8] = vaddw_u32(s[8], vget_low_u32(vld1q_u32(a + 16)));
    s[9] = vaddw_high_u32(s[9], vld1q_u32(a + 16));
    s[10] = vaddw_u32(s[10], vget_low_u32(vld1q_u32(a + 20)));
    s[11] = vaddw_high_u32(s[11], vld1q_u32(a + 20));
    s[0] = vaddw_u32(s[0], vget_low_u32(vld1q_u32(a + 24)));
    s[1] = vaddw_high_u32(s[1], vld1q_u32(a + 24));
    s[2] = vaddw_u32(s[2], vget_low_u32(vld1q_u32(a + 28)));
    s[3] = vaddw_high_u32(s[3], vld1q_u32(a + 28));
    s[4] = vaddw_u32(s[4], vget_low_u32(vld1q_u32(a + 32)));
    s[5] = vaddw_high_u32(s[5], vld1q_u32(a + 32));
    s[6] = vaddw_u32(s[6], vget_low_u32(vld1q_u32(a + 36)));
    s[7] = vaddw_high_u32(s[7], vld1q_u32(a + 36));
    s[8] = vaddw_u32(s[8], vget_low_u32(vld1q_u32(a + 40)));
    s[9] = vaddw_high_u32(s[9], vld1q_u32(a + 40));
    s[10] = vaddw_u32(s[10], vget_low_u32(vld1q_u32(a + 44)));
    s[11] = vaddw_high_u32(s[11], vld1q_u32(a + 44));
    a += 48;
    n--;
  }
#pragma clang loop unroll(full)
  for (int i = 0; i < 12; i++) vst1q_u64(res + 2 * i, s[i]);
}
