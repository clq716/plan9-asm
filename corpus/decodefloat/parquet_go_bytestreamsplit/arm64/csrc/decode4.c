#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* dst[4*i+k] = src[k*n+i], n = dn/4. */
void decode4(uint8_t *restrict d, long dn, const uint8_t *restrict a, long sn) {
  long n = dn >> 2;
  const uint8_t *b = a + n, *c = b + n, *e = c + n;
#pragma clang loop unroll(disable)
  for (; n >= 32; n -= 32) {
    uint8x16_t a0 = vld1q_u8(a), a1 = vld1q_u8(a + 16), b0 = vld1q_u8(b), b1 = vld1q_u8(b + 16);
    uint8x16_t c0 = vld1q_u8(c), c1 = vld1q_u8(c + 16), e0 = vld1q_u8(e), e1 = vld1q_u8(e + 16);
    /* bytes 0 2 0 2... and 1 3 1 3...; ST2 does the last interleaving */
#define ST(k, zip, r) vst2q_u8(d + 32 * (k), ((uint8x16x2_t){{zip(a##r, c##r), zip(b##r, e##r)}}))
    ST(0, vzip1q_u8, 0);
    ST(1, vzip2q_u8, 0);
    ST(2, vzip1q_u8, 1);
    ST(3, vzip2q_u8, 1);
    a += 32, b += 32, c += 32, e += 32, d += 128;
    /* keep four pointers, otherwise clang computes every address from one index */
    __asm__("" : "+r"(a), "+r"(b), "+r"(c), "+r"(e));
  }
  long i = 0;
  svbool_t t = svptrue_b8(), p = svwhilelt_b8(i, n);
  while (svptest_first(t, p)) {
    svst4_u8(p, d, svcreate4(svld1(p, a + i), svld1(p, b + i), svld1(p, c + i), svld1(p, e + i)));
    d += 4 * svcntb();
    i += svcntb();
    p = svwhilelt_b8(i, n);
  }
}
