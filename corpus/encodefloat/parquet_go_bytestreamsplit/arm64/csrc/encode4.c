#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

#define L(p, k) vld1q_u8((p) + 16 * (k))

/* dst[k*n+i] = src[4*i+k], n = sn/4. */
void encode4(uint8_t *restrict a, long dn, const uint8_t *restrict s, long sn) {
  long n = sn >> 2;
  uint8_t *b = a + n, *c = b + n, *e = c + n;
  while (n >= 32) {
    uint8x16_t A[2], B[2], C[2], E[2];
#pragma clang loop unroll(full)
    for (int k = 0; k < 2; k++) {
      uint8x16x2_t x = vld2q_u8(s + 64 * k), y = vld2q_u8(s + 64 * k + 32);
      uint8x16_t p0 = x.val[0], p1 = y.val[0], q0 = x.val[1], q1 = y.val[1];
      A[k] = vuzp1q_u8(p0, p1), C[k] = vuzp2q_u8(p0, p1), B[k] = vuzp1q_u8(q0, q1), E[k] = vuzp2q_u8(q0, q1);
    }
    vst1q_u8(a, A[0]), vst1q_u8(a + 16, A[1]);
    vst1q_u8(b, B[0]), vst1q_u8(b + 16, B[1]);
    vst1q_u8(c, C[0]), vst1q_u8(c + 16, C[1]);
    vst1q_u8(e, E[0]), vst1q_u8(e + 16, E[1]);
    a += 32, b += 32, c += 32, e += 32, s += 128;
    n -= 32;
  }
  long i = 0;
  svbool_t t = svptrue_b8(), p = svwhilelt_b8(i, n);
  while (svptest_first(t, p)) {
    svuint8x4_t z = svld4_u8(p, s);
    svst1(p, a + i, svget4(z, 0));
    svst1(p, b + i, svget4(z, 1));
    svst1(p, c + i, svget4(z, 2));
    svst1(p, e + i, svget4(z, 3));
    s += 4 * svcntb();
    i += svcntb();
    p = svwhilelt_b8(i, n);
  }
}
