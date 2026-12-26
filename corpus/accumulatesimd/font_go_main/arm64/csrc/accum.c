/* Rasteriser accumulation: running sum, coverage, optional blend.
 *
 * Input:  FLOAT  float32, sums grouped by four exactly like the amd64 code
 *         (else) int32 with 14 fraction bits, wrapping
 * Output: MASK   uint32 coverage 0..0xffff
 *         SRC    its high byte
 *         OVER   blended over the bytes already in dst
 * RZ:     float additions round toward zero
 */
#include <arm_neon.h>
#include <stdint.h>

typedef uint32x4_t V;
typedef uint16x8_t H;
typedef uint8x16_t B;
#define KEEP(v) __asm__("" : "+w"(v))
#define INL static inline __attribute__((always_inline))

#ifdef MASK
typedef uint32_t D;
#else
typedef uint8_t D;
#endif

#ifdef OVER
/* With d = dst, m = coverage the original computes
 *   (d*0x101*(0xffff-m)/0xffff + m) >> 8  =  (255*0xffff - (255-d)*(0xffff-m)) / (255*256).
 * nd holds (255-d)<<8. y = numerator/256 + 1, and (y + (y>>8)) >> 8 divides by 255. The result
 * is the high byte of each lane. Checked for all d and m. */
INL H blend(H nd, H m) {
  V c = vdupq_n_u32(0xff000100);
  m = vmvnq_u16(m);
  H y = vsubhn_high_u32(vsubhn_u32(c, vmull_u16(vget_low_u16(nd), vget_low_u16(m))), c, vmull_high_u16(nd, m));
  __asm__("" : "+w"(y)); /* otherwise clang computes y>>8 a second time from the products */
  return vsraq_n_u16(y, y, 8);
}
INL uint16x4_t blend4(uint16x4_t nd, uint16x4_t m) {
  uint16x4_t y = vsubhn_u32(vdupq_n_u32(0xff000100), vmull_u16(nd, vmvn_u16(m)));
  __asm__("" : "+w"(y));
  return vsra_n_u16(y, y, 8);
}
INL uint8_t blend1(uint8_t d, uint32_t m) {
  uint32_t y = (0xff0001 - (uint32_t)(uint8_t)~d * (0xffff - m)) >> 8;
  return (y + (y >> 8)) >> 8;
}
#endif

#ifdef FLOAT
typedef float T;
typedef float32x4_t A; /* minus the sum so far, in every lane */
#define START vdupq_n_f32(0)

/* min(|x|,1) * 65535.996 truncated. 65535.996 is 65536*(1-2^-24), and multiplying by that
 * factor gives the next smaller float in either rounding mode, so subtract 1 from the bits
 * and convert with 16 fraction bits. The unsigned minimum also turns NaN into 1. */
INL V cover(float32x4_t x, A neg) {
  V b = vreinterpretq_u32_f32(vabdq_f32(x, neg));
  b = vminq_u32(vqsubq_u32(b, vdupq_n_u32(1)), vdupq_n_u32(0x3f7fffff));
  return vcvtq_n_u32_f32(vreinterpretq_f32_u32(b), 16);
}
INL V step4(const T *s, A *neg) {
  float32x4_t z = vdupq_n_f32(0), x = vld1q_f32(s);
  x = vaddq_f32(x, vextq_f32(z, x, 3));
  x = vaddq_f32(x, vextq_f32(z, x, 2));
  V m = cover(x, *neg);
  *neg = vsubq_f32(*neg, vdupq_laneq_f32(x, 3));
  return m;
}
INL uint32_t step1(const T *s, A *neg) {
  float32x4_t x = vld1q_dup_f32(s);
  V m = cover(x, *neg);
  *neg = vsubq_f32(*neg, x);
  return vgetq_lane_u32(m, 0);
}
#else
typedef uint32_t T;
typedef V A; /* the sum so far, in every lane */
#define START vdupq_n_u32(0)

INL V absu(V x) { return vreinterpretq_u32_s32(vabsq_s32(vreinterpretq_s32_u32(x))); }
INL V cover(V x) { return vminq_u32(vshrq_n_u32(absu(x), 2), vdupq_n_u32(0xffff)); }
INL V scan4(V x) {
  V z = vdupq_n_u32(0);
  x = vaddq_u32(x, vextq_u32(z, x, 3));
  return vaddq_u32(x, vextq_u32(z, x, 2));
}
INL V step4(const T *s, A *acc) {
  V x = vaddq_u32(scan4(vld1q_u32(s)), *acc);
  *acc = vdupq_laneq_u32(x, 3);
  return cover(x);
}
INL uint32_t step1(const T *s, A *acc) {
  *acc = vaddq_u32(*acc, vld1q_dup_u32(s));
  return vgetq_lane_u32(cover(*acc), 0);
}
/* Sums of 16 items, even and odd positions apart: scan only the sums of four,
 * the others follow by subtraction (corpus/decodeblockint32/parquet_go_delta/arm64/csrc/scan32.h). */
INL void scan16(const T *s, A *acc, V e[2], V o[2]) {
  V x0 = vld1q_u32(s), x1 = vld1q_u32(s + 4), x2 = vld1q_u32(s + 8), x3 = vld1q_u32(s + 12);
  V p0 = vpaddq_u32(x0, x1), p1 = vpaddq_u32(x2, x3);
  V s4 = scan4(vpaddq_u32(p0, p1));
  KEEP(s4);
  s4 = vaddq_u32(s4, *acc);
  V s2 = vsubq_u32(s4, vuzp2q_u32(p0, p1));
  o[0] = vzip1q_u32(s2, s4);
  o[1] = vzip2q_u32(s2, s4);
  e[0] = vsubq_u32(o[0], vuzp2q_u32(x0, x1));
  e[1] = vsubq_u32(o[1], vuzp2q_u32(x2, x3));
  *acc = vdupq_laneq_u32(s4, 3);
}
INL H narrow(V a, V b) { return vqshrn_high_n_u32(vqshrn_n_u32(absu(a), 2), absu(b), 2); }
#endif

INL void step16(D *dst, const T *s, A *acc) {
#ifdef FLOAT
  V m0 = step4(s, acc), m1 = step4(s + 4, acc), m2 = step4(s + 8, acc), m3 = step4(s + 12, acc);
#ifdef MASK
  vst1q_u32(dst, m0);
  vst1q_u32(dst + 4, m1);
  vst1q_u32(dst + 8, m2);
  vst1q_u32(dst + 12, m3);
#else
  H a = vuzp1q_u16(vreinterpretq_u16_u32(m0), vreinterpretq_u16_u32(m1));
  H b = vuzp1q_u16(vreinterpretq_u16_u32(m2), vreinterpretq_u16_u32(m3));
#ifdef OVER
  B nd = vmvnq_u8(vld1q_u8(dst)), z = vdupq_n_u8(0);
  a = blend(vreinterpretq_u16_u8(vzip1q_u8(z, nd)), a);
  b = blend(vreinterpretq_u16_u8(vzip2q_u8(z, nd)), b);
#endif
  vst1q_u8(dst, vuzp2q_u8(vreinterpretq_u8_u16(a), vreinterpretq_u8_u16(b)));
#endif
#else
  V e[2], o[2];
  scan16(s, acc, e, o);
#ifdef MASK
  vst2q_u32(dst, ((uint32x4x2_t){{cover(e[0]), cover(o[0])}}));
  vst2q_u32(dst + 8, ((uint32x4x2_t){{cover(e[1]), cover(o[1])}}));
#else
  H a = narrow(e[0], e[1]), b = narrow(o[0], o[1]);
#ifdef OVER
  B nd = vmvnq_u8(vld1q_u8(dst)), z = vdupq_n_u8(0);
  a = blend(vreinterpretq_u16_u8(vtrn1q_u8(z, nd)), a);
  b = blend(vreinterpretq_u16_u8(vtrn2q_u8(z, nd)), b);
#endif
  vst1q_u8(dst, vtrn2q_u8(vreinterpretq_u8_u16(a), vreinterpretq_u8_u16(b)));
#endif
#endif
}

INL void out4(D *dst, V m) {
#ifdef MASK
  vst1q_u32(dst, m);
#else
  uint16x4_t h = vmovn_u32(m);
#ifdef OVER
  uint8x8_t d = vreinterpret_u8_u32(vld1_dup_u32((const uint32_t *)dst));
  h = blend4(vreinterpret_u16_u8(vzip1_u8(vdup_n_u8(0), vmvn_u8(d))), h);
#endif
  uint8x8_t b = vuzp2_u8(vreinterpret_u8_u16(h), vreinterpret_u8_u16(h));
  vst1_lane_u32((uint32_t *)dst, vreinterpret_u32_u8(b), 0);
#endif
}
INL void out1(D *dst, uint32_t m) {
#ifdef MASK
  *dst = m;
#elif defined(OVER)
  *dst = blend1(*dst, m);
#else
  *dst = m >> 8;
#endif
}

INL void run(D *dst, const T *src, long n) {
  A acc = START;
#pragma clang loop unroll(disable)
  for (; n >= 16; n -= 16) {
    step16(dst, src, &acc);
    dst += 16;
    src += 16;
  }
#pragma clang loop unroll(disable) vectorize(disable)
  for (; n >= 4; n -= 4) {
    out4(dst, step4(src, &acc));
    dst += 4;
    src += 4;
  }
#pragma clang loop unroll(disable) vectorize(disable)
  for (; n > 0; n--) out1(dst++, step1(src++, &acc));
}

#if defined(MASK) && !defined(FLOAT)
void accum(uint32_t *buf, long n) { run(buf, buf, n); }
#else
void accum(D *dst, long nd, const T *src, long n) {
  if (nd < n) return;
#ifdef RZ
  /* FPCR.RMode = toward zero while adding. The empty dependencies keep the
   * additions between the two writes. Go never sets any other bit of FPCR. */
  uint64_t old, rz = 3 << 22;
  __asm__ volatile("mrs %0, fpcr" : "=r"(old));
  __asm__ volatile("msr fpcr, %1" : "+r"(src) : "r"(rz) : "memory");
#endif
  run(dst, src, n);
#ifdef RZ
  __asm__ volatile("msr fpcr, %0" : : "r"(old) : "memory");
#endif
}
#endif
