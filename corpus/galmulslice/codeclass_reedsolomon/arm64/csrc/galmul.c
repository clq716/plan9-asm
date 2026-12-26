/* Multiplies bytes by a constant of GF(2^8) through two 16-entry nibble tables.
 * XOR adds the product to dst, otherwise it is stored. */
#include <arm_neon.h>
#include <stdint.h>

typedef uint8x16_t B;

static inline __attribute__((always_inline)) B mul(B lo, B hi, B x) {
  return veorq_u8(vqtbl1q_u8(lo, vandq_u8(x, vdupq_n_u8(15))), vqtbl1q_u8(hi, vshrq_n_u8(x, 4)));
}

#ifdef XOR
#define OLD(k) , o##k = vld1q_u8(d + 16 * k)
#define PUT(k) vst1q_u8(d + 16 * k, veorq_u8(mul(lo, hi, x##k), o##k));
#else
#define OLD(k)
#define PUT(k) vst1q_u8(d + 16 * k, mul(lo, hi, x##k));
#endif
#define GET(k) B x##k = vld1q_u8(s + 16 * k) OLD(k);

void galmul(const uint8_t *low, long nl, const uint8_t *high, long nh, const uint8_t *s, long n, uint8_t *d, long nd) {
  B lo = vld1q_u8(low), hi = vld1q_u8(high);
#pragma clang loop unroll(disable)
  for (; n >= 128; n -= 128) {
    GET(0) GET(1) GET(2) GET(3) GET(4) GET(5) GET(6) GET(7)
    PUT(0) PUT(1) PUT(2) PUT(3) PUT(4) PUT(5) PUT(6) PUT(7)
    s += 128;
    d += 128;
  }
  if (n & 64) {
    GET(0) GET(1) GET(2) GET(3)
    PUT(0) PUT(1) PUT(2) PUT(3)
    s += 64;
    d += 64;
  }
  if (n & 32) {
    GET(0) GET(1)
    PUT(0) PUT(1)
    s += 32;
    d += 32;
  }
  if (n & 16) {
    GET(0)
    PUT(0)
  }
}
