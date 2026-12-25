/* Neighbours of a point among sparse vectors, written from the definition: i is one if its
   signature shares a bit with that of the point and its distance is at most eps. Build with
   -ffp-contract=off: the comparison with eps needs the exact rounding of separate operations. */
#include <arm_neon.h>
#include <arm_neon_sve_bridge.h>
#include <arm_sve.h>
#include <stdint.h>

/* Bit j of the result says whether s[j] and sig have a bit in common, j < 16. */
static inline uint64_t common16(const uint64_t *s, uint64x2_t sig) {
  uint32x4_t w[4];
#pragma clang loop unroll(full)
  for (int j = 0; j < 4; j++)
    w[j] = vuzp1q_u32(vreinterpretq_u32_u64(vtstq_u64(vld1q_u64(s + 4 * j), sig)),
                      vreinterpretq_u32_u64(vtstq_u64(vld1q_u64(s + 4 * j + 2), sig)));
  uint16x8_t a = vuzp1q_u16(vreinterpretq_u16_u32(w[0]), vreinterpretq_u16_u32(w[1]));
  uint16x8_t b = vuzp1q_u16(vreinterpretq_u16_u32(w[2]), vreinterpretq_u16_u32(w[3]));
  uint8x16_t t = vuzp1q_u8(vreinterpretq_u8_u16(a), vreinterpretq_u8_u16(b));
  t = vandq_u8(t, vreinterpretq_u8_u64(vdupq_n_u64(0x8040201008040201)));
  t = vpaddq_u8(t, t);
  t = vpaddq_u8(t, t);
  t = vpaddq_u8(t, t);
  return vgetq_lane_u16(vreinterpretq_u16_u8(t), 0);
}

/* The entries of a block of up to eight are gathered under a predicate, so
   inactive products are zero and adding them changes nothing. This avoids a
   mispredicted loop exit per vector, which costs more than the slow gather. */
static inline float dot(const float *dense, const int32_t *idx, const float *val, long n) {
  float32x2_t s = vdup_n_f32(0);
  long i = 0;
  svbool_t p = svwhilelt_b32(0L, n);
  do {
    svfloat32_t z = svmul_x(svptrue_b32(), svld1_gather_index(p, dense, svld1(p, idx + i)), svld1(p, val + i));
    /* elements 4 to 7; zero if vectors have only 128 bits */
    float32x4_t m = svget_neonq(z), h = svget_neonq(svdupq_lane(z, 1));
    s = vadd_f32(vadd_f32(s, vget_low_f32(m)), vget_high_f32(m));
    s = vadd_f32(vadd_f32(s, vget_low_f32(h)), vget_high_f32(h));
    /* Only elements 0 to 7 were added: i += 4 with 128-bit vectors, otherwise 8. */
    __asm__("incd %0, vl4" : "+r"(i));
    i += 4;
    p = svwhilelt_b32(i, n);
  } while (svptest_first(svptrue_b32(), p));
  return vaddv_f32(s);
}

/* The signature comes in a vector register, there are nine other arguments. */
long neighbors(const float *dense, const uint64_t *sigs, const float *norms, const int32_t *offsets,
               const int32_t *indices, const float *values, int32_t *out, long n, double signature,
               float norm2, float eps) {
  uint64x2_t sig = vdupq_lane_u64(vreinterpret_u64_f64(vdup_n_f64(signature)), 0);
  int32_t *o = out;
  long at = 0;
  do {
    uint64_t set = 0; /* bit j: signature at + j has a bit in common */
    if (n >= 64) {
      set = common16(sigs, sig) | common16(sigs + 16, sig) << 16 | common16(sigs + 32, sig) << 32 |
            common16(sigs + 48, sig) << 48;
    } else {
      long r = n;
#pragma clang loop vectorize(disable) unroll(disable)
      while (r & 15) {
        r--;
        set = set << 1 | ((sigs[r] & vgetq_lane_u64(sig, 0)) != 0);
      }
#pragma clang loop unroll(disable)
      while (r) {
        r -= 16;
        set = set << 16 | common16(sigs + r, sig);
      }
    }
    for (; set; set &= set - 1) {
      long i = at + __builtin_ctzll(set), from = offsets[i];
      float d = dot(dense, indices + from, values + from, offsets[i + 1] - from);
      *o = (int32_t)i; /* there are at most i matches in front of i, so this is inside out */
      o += (norm2 + norms[i]) - (d + d) <= eps;
    }
    sigs += 64;
    at += 64;
    n -= 64;
  } while (n > 0);
  return o - out;
}
