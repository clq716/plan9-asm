#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

#define L(p, k) vld1q_u8((p) + 16 * (k))
#define FULL _Pragma("clang loop unroll(full)")

/* dst[k*n+i] = src[8*i+k], n = sn/8. a points into plane 0, plane k is k*m further on.
   Whole cache lines are written to four planes at a time: with n = 16384 all
   planes compete for the same L1 cache sets, and eight open store streams were 25 to 60
   times slower. The price is that the source is loaded twice. */
void encode8(uint8_t *restrict a, long dn, const uint8_t *restrict s, long sn) {
  long m = sn >> 3, n = m;
  while (n >= 64) {
    uint8_t *d = a;
    FULL for (int h = 0; h < 2; h++) {
      uint8x16_t w[4][4];
      FULL for (int k = 0; k < 4; k++) {
        uint8x16_t t[4];
        FULL for (int j = 0; j < 4; j++) {
          /* the low (h = 0) or high half of each value */
          uint32x4_t x = vreinterpretq_u32_u8(L(s, 8 * k + 2 * j)), y = vreinterpretq_u32_u8(L(s, 8 * k + 2 * j + 1));
          t[j] = vreinterpretq_u8_u32(h ? vuzp2q_u32(x, y) : vuzp1q_u32(x, y));
        }
        /* loads in ascending order: 7% faster beyond the L1 cache */
        __asm__ volatile("" : "+w"(t[0]), "+w"(t[1]), "+w"(t[2]), "+w"(t[3]));
        uint8x16_t e0 = vuzp1q_u8(t[0], t[1]), e1 = vuzp1q_u8(t[2], t[3]), o0 = vuzp2q_u8(t[0], t[1]), o1 = vuzp2q_u8(t[2], t[3]);
        w[0][k] = vuzp1q_u8(e0, e1), w[1][k] = vuzp1q_u8(o0, o1), w[2][k] = vuzp2q_u8(e0, e1), w[3][k] = vuzp2q_u8(o0, o1);
      }
      FULL for (int k = 0; k < 4; k++) {
        FULL for (int j = 0; j < 4; j++) vst1q_u8(d + 16 * j, w[k][j]);
        d += m;
      }
      __asm__ volatile("" ::: "memory"); /* keeps the halves apart, otherwise clang spills */
    }
    a += 64;
    s += 512;
    n -= 64;
  }
  while (n >= 16) {
    uint8x16_t e[4], o[4], ac[4], ge[4];
    uint8_t *d = a;
    FULL for (int k = 0; k < 4; k++) {
      uint8x16_t x0 = L(s, 2 * k), x1 = L(s, 2 * k + 1);
      e[k] = vuzp1q_u8(x0, x1), o[k] = vuzp2q_u8(x0, x1);
    }
    FULL for (int k = 0; k < 2; k++) {
      ac[2 * k] = vuzp1q_u8(e[2 * k], e[2 * k + 1]), ge[2 * k] = vuzp2q_u8(e[2 * k], e[2 * k + 1]);
      ac[2 * k + 1] = vuzp1q_u8(o[2 * k], o[2 * k + 1]), ge[2 * k + 1] = vuzp2q_u8(o[2 * k], o[2 * k + 1]);
    }
    vst1q_u8(d, vuzp1q_u8(ac[0], ac[2])), d += m;
    vst1q_u8(d, vuzp1q_u8(ac[1], ac[3])), d += m;
    vst1q_u8(d, vuzp1q_u8(ge[0], ge[2])), d += m;
    vst1q_u8(d, vuzp1q_u8(ge[1], ge[3])), d += m;
    vst1q_u8(d, vuzp2q_u8(ac[0], ac[2])), d += m;
    vst1q_u8(d, vuzp2q_u8(ac[1], ac[3])), d += m;
    vst1q_u8(d, vuzp2q_u8(ge[0], ge[2])), d += m;
    vst1q_u8(d, vuzp2q_u8(ge[1], ge[3]));
    a += 16;
    s += 128;
    n -= 16;
  }
  long i = 0;
  svbool_t t = svptrue_b16(), p = svwhilelt_b16(i, n);
  while (svptest_first(t, p)) {
    uint8_t *d = a + i;
    svuint16x4_t z = svld4_u16(p, (const uint16_t *)s);
#define P(k) \
    svst1b(p, d, svget4(z, k)), d += m; \
    svst1b(p, d, svlsr_x(t, svget4(z, k), 8)), d += m;
    P(0) P(1) P(2) P(3)
    s += 4 * svcntb();
    i += svcnth();
    p = svwhilelt_b16(i, n);
  }
}
