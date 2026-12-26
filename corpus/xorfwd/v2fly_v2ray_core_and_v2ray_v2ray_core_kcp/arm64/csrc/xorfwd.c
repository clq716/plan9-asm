#include <arm_neon.h>
#include <arm_sve.h>
#include <arm_neon_sve_bridge.h>
#include <stdint.h>

/* x[i] ^= x[i-4] for i = 4 up to n-1: a running xor of 32-bit words.
 *
 * z holds the running xor with a stride of four words, one operation per vector.
 * The result is z[i] ^ z[i-1] ^ z[i-2] ^ z[i-3], computed as w = z ^ (z one word
 * later), y = w ^ (w two words later). Only z is a dependent chain, and no carry
 * has to be broadcast. */
#define EXT vextq_u8
#define LD(j) vld1q_u8(x + 16 * (j))
#define ST(j, v) vst1q_u8(x + 16 * (j), v)

/* keeps clang from regrouping the xors, which makes the chain longer */
#define HIDE(v) __asm__("" : "+w"(v))

/* two vectors j and j+1: z1 depends on z by one operation only */
#define SUM2(z, j, z0, z1)                                                   \
  uint8x16_t z0 = LD(j), z1 = veorq_u8(z0, LD(j + 1));                       \
  HIDE(z1);                                                                  \
  z0 = veorq_u8(z, z0), z1 = veorq_u8(z, z1);                                \
  HIDE(z1);
#define OUT(z, w, z0, w0, j)                                                 \
  uint8x16_t w0 = veorq_u8(z0, EXT(z, z0, 12));                              \
  ST(j, veorq_u8(w0, EXT(w, w0, 8)));

void xorfwd(uint8_t *x, long n) {
  uint8x16_t z = vdupq_n_u8(0), w = z;
  while (n >= 128) {
    SUM2(z, 0, z0, z1) SUM2(z1, 2, z2, z3) SUM2(z3, 4, z4, z5) SUM2(z5, 6, z6, z7)
    OUT(z, w, z0, w0, 0) OUT(z0, w0, z1, w1, 1) OUT(z1, w1, z2, w2, 2) OUT(z2, w2, z3, w3, 3)
    OUT(z3, w3, z4, w4, 4) OUT(z4, w4, z5, w5, 5) OUT(z5, w5, z6, w6, 6) OUT(z6, w6, z7, w7, 7)
    z = z7, w = w7;
    x += 128, n -= 128;
  }
  if (n >= 64) {
    SUM2(z, 0, z0, z1) SUM2(z1, 2, z2, z3)
    OUT(z, w, z0, w0, 0) OUT(z0, w0, z1, w1, 1) OUT(z1, w1, z2, w2, 2) OUT(z2, w2, z3, w3, 3)
    z = z3, w = w3;
    x += 64, n -= 64;
  }
#pragma clang loop unroll(disable)
  while (n >= 16) {
    uint8x16_t z0 = veorq_u8(z, LD(0));
    uint8x16_t w0 = veorq_u8(z0, EXT(z, z0, 12));
    ST(0, veorq_u8(w0, EXT(w, w0, 8)));
    z = z0, w = w0;
    x += 16, n -= 16;
  }
  if (n > 0) {
    svbool_t p = svwhilelt_b8(0L, n);
    uint8x16_t z0 = veorq_u8(z, svget_neonq(svld1(p, x)));
    uint8x16_t w0 = veorq_u8(z0, EXT(z, z0, 12));
    svst1(p, x, svset_neonq(svundef_u8(), veorq_u8(w0, EXT(w, w0, 8))));
  }
}
