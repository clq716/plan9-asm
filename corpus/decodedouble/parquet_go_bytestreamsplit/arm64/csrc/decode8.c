#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

#define L(p, k) vld1q_u8((p) + 16 * (k))
#define FULL _Pragma("clang loop unroll(full)")

/* dst[8*i+k] = src[k*n+i], n = dn/8. a points into plane 0, plane k is k*m further on. */
void decode8(uint8_t *restrict d, long dn, const uint8_t *restrict a, long sn) {
  long m = dn >> 3, n = m;
  while (n >= 32) {
    uint8x16_t x[16], q[16];
    const uint8_t *s = a;
    FULL for (int k = 0; k < 8; k++) x[2 * k] = L(s, 0), x[2 * k + 1] = L(s, 1), s += m;
    /* bytes 0 4 0 4..., 1 5 1 5..., 2 6 2 6..., 3 7 3 7... */
    FULL for (int k = 0; k < 8; k++) q[2 * k] = vzip1q_u8(x[k], x[8 + k]), q[2 * k + 1] = vzip2q_u8(x[k], x[8 + k]);
    FULL for (int h = 0; h < 4; h++) {
      /* 0 2 4 6 and 1 3 5 7; ST2 does the last interleaving */
      uint8x16_t e0 = vzip1q_u8(q[h], q[8 + h]), e1 = vzip2q_u8(q[h], q[8 + h]);
      uint8x16_t o0 = vzip1q_u8(q[4 + h], q[12 + h]), o1 = vzip2q_u8(q[4 + h], q[12 + h]);
      vst2q_u8(d, ((uint8x16x2_t){{e0, o0}}));
      vst2q_u8(d + 32, ((uint8x16x2_t){{e1, o1}}));
      d += 64;
    }
    a += 32;
    n -= 32;
  }
  if (n & 16) {
    uint8x16_t r[8], q[8];
    const uint8_t *s = a;
    FULL for (int k = 0; k < 8; k++) r[k] = vld1q_u8(s), s += m;
    FULL for (int k = 0; k < 4; k++) q[2 * k] = vzip1q_u8(r[k], r[k + 4]), q[2 * k + 1] = vzip2q_u8(r[k], r[k + 4]);
    FULL for (int h = 0; h < 2; h++) {
      uint8x16_t e0 = vzip1q_u8(q[h], q[4 + h]), e1 = vzip2q_u8(q[h], q[4 + h]);
      uint8x16_t o0 = vzip1q_u8(q[2 + h], q[6 + h]), o1 = vzip2q_u8(q[2 + h], q[6 + h]);
      vst2q_u8(d, ((uint8x16x2_t){{e0, o0}}));
      vst2q_u8(d + 32, ((uint8x16x2_t){{e1, o1}}));
      d += 64;
    }
    a += 16;
    n -= 16;
  }
  long i = 0;
  svbool_t t = svptrue_b16(), p = svwhilelt_b16(i, n);
  while (svptest_first(t, p)) {
    const uint8_t *s = a + i;
    svuint8_t x0, x1;
#define P(r) \
    x0 = svreinterpret_u8(svld1ub_u16(p, s)), s += m; \
    x1 = svreinterpret_u8(svld1ub_u16(p, s)), s += m; \
    svuint16_t r = svreinterpret_u16(svtrn1(x0, x1));
    P(r0) P(r1) P(r2) P(r3)
    svst4_u16(p, (uint16_t *)d, svcreate4(r0, r1, r2, r3));
    d += 4 * svcntb();
    i += svcnth();
    p = svwhilelt_b16(i, n);
  }
}
