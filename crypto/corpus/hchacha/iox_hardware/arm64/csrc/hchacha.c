#include <stdint.h>

static inline uint32_t ror(uint32_t x, int n) { return x >> n | x << (32 - n); }

/* The four quarter rounds are interleaved: 48 operations with a latency of 12
 * cycles fill the four scalar pipelines. */
#define ROUND(a0, b0, c0, d0, a1, b1, c1, d1, a2, b2, c2, d2, a3, b3, c3, d3)  \
  HALF(a0, b0, c0, d0, a1, b1, c1, d1, a2, b2, c2, d2, a3, b3, c3, d3, 16, 20) \
  HALF(a0, b0, c0, d0, a1, b1, c1, d1, a2, b2, c2, d2, a3, b3, c3, d3, 24, 25)
#define HALF(a0, b0, c0, d0, a1, b1, c1, d1, a2, b2, c2, d2, a3, b3, c3, d3,   \
             r, s)                                                             \
  a0 += b0, a1 += b1, a2 += b2, a3 += b3;                                      \
  d0 ^= a0, d1 ^= a1, d2 ^= a2, d3 ^= a3;                                      \
  d0 = ror(d0, r), d1 = ror(d1, r), d2 = ror(d2, r), d3 = ror(d3, r);          \
  c0 += d0, c1 += d1, c2 += d2, c3 += d3;                                      \
  b0 ^= c0, b1 ^= c1, b2 ^= c2, b3 ^= c3;                                      \
  b0 = ror(b0, s), b1 = ror(b1, s), b2 = ror(b2, s), b3 = ror(b3, s);

void hchacha(const uint32_t *k, long kn, const uint32_t *n, long nn,
             uint32_t *out) {
  uint32_t x0 = 0x61707865, x1 = 0x3320646e, x2 = 0x79622d32, x3 = 0x6b206574;
  uint32_t x4 = k[0], x5 = k[1], x6 = k[2], x7 = k[3];
  uint32_t x8 = k[4], x9 = k[5], x10 = k[6], x11 = k[7];
  uint32_t x12 = n[0], x13 = n[1], x14 = n[2], x15 = n[3];
  int i = 10;
#pragma clang loop unroll(disable)
  do {
    ROUND(x0, x4, x8, x12, x1, x5, x9, x13, x2, x6, x10, x14, x3, x7, x11, x15)
    ROUND(x0, x5, x10, x15, x1, x6, x11, x12, x2, x7, x8, x13, x3, x4, x9, x14)
  } while (--i);
  out[0] = x0, out[1] = x1, out[2] = x2, out[3] = x3;
  out[4] = x12, out[5] = x13, out[6] = x14, out[7] = x15;
}
