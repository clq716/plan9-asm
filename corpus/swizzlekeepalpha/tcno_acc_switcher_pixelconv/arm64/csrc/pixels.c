/* Exchanges bytes 0 and 2 of every 4-byte pixel.
 *
 * GRANULE  16: whole 16-byte groups, 4: down to single pixels
 * INPLACE  one slice; nothing happens unless its length is a multiple of GRANULE
 * OPAQUE   byte 3 becomes 0xff
 */
#include <arm_neon.h>
#include <stdint.h>

typedef uint8x16_t B;
#define INL static inline __attribute__((always_inline))

INL B swap(B x) {
  const B idx = vreinterpretq_u8_u64((uint64x2_t){0x0704050603000102, 0x0f0c0d0e0b08090a});
  x = vqtbl1q_u8(x, idx);
#ifdef OPAQUE
  x = vreinterpretq_u8_u32(vorrq_u32(vreinterpretq_u32_u8(x), vdupq_n_u32(0xff000000)));
#endif
  return x;
}

INL void run(uint8_t *d, const uint8_t *s, long n) {
#pragma clang loop unroll(disable)
  for (; n >= 128; n -= 128) {
    B a = vld1q_u8(s), b = vld1q_u8(s + 16), c = vld1q_u8(s + 32), e = vld1q_u8(s + 48);
    B f = vld1q_u8(s + 64), g = vld1q_u8(s + 80), h = vld1q_u8(s + 96), i = vld1q_u8(s + 112);
    vst1q_u8(d, swap(a));
    vst1q_u8(d + 16, swap(b));
    vst1q_u8(d + 32, swap(c));
    vst1q_u8(d + 48, swap(e));
    vst1q_u8(d + 64, swap(f));
    vst1q_u8(d + 80, swap(g));
    vst1q_u8(d + 96, swap(h));
    vst1q_u8(d + 112, swap(i));
    s += 128;
    d += 128;
  }
  if (n & 64) {
    B a = vld1q_u8(s), b = vld1q_u8(s + 16), c = vld1q_u8(s + 32), e = vld1q_u8(s + 48);
    vst1q_u8(d, swap(a));
    vst1q_u8(d + 16, swap(b));
    vst1q_u8(d + 32, swap(c));
    vst1q_u8(d + 48, swap(e));
    s += 64;
    d += 64;
  }
  if (n & 32) {
    B a = vld1q_u8(s), b = vld1q_u8(s + 16);
    vst1q_u8(d, swap(a));
    vst1q_u8(d + 16, swap(b));
    s += 32;
    d += 32;
  }
  if (n & 16) {
    vst1q_u8(d, swap(vld1q_u8(s)));
    s += 16;
    d += 16;
  }
#if GRANULE == 4
  if (n & 8) {
    vst1_u8(d, vget_low_u8(swap(vcombine_u8(vld1_u8(s), vdup_n_u8(0)))));
    s += 8;
    d += 8;
  }
  if (n & 4) {
    uint32_t x = *(const uint32_t *)s;
    *(uint32_t *)d = __builtin_bswap32(x << 8 | x >> 24);
  }
#endif
}

#ifdef INPLACE
void pixels(uint8_t *p, long n) {
  if (n & (GRANULE - 1)) return;
  run(p, p, n);
}
#else
void pixels(uint8_t *dst, long nd, const uint8_t *src, long n) {
  run(dst, src, nd < n ? nd : n);
}
#endif
