#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* Counts the set bits of s[i] OP m[i] over n 64-bit words.
 * cflags select the operation: -DAND, -DOR, -DXOR, -DANDNOT (s &^ m), or
 * -DONE for the bits of s alone, without the parameter m.
 *
 * A block of 128 bytes adds at most 16 to each byte lane, so the lanes are
 * drained after 15 blocks. The tail is predicated. */
#if defined(ONE)
#define PARAMS const uint64_t *s, long n
#define NEXT(k)
#define VOP(k) vld1q_u8(p + 16 * (k))
#define SOP(t, i) svld1(t, s + (i))
#else
#define PARAMS const uint64_t *s, long n, const uint64_t *m, long mlen
#define VOP(k) VF(vld1q_u8(p + 16 * (k)), vld1q_u8(q + 16 * (k)))
#define SOP(t, i) SF(t, svld1(t, s + (i)), svld1(t, m + (i)))
#if defined(OR)
#define VF vorrq_u8
#define SF svorr_x
#elif defined(XOR)
#define VF veorq_u8
#define SF sveor_x
#elif defined(ANDNOT)
#define VF vbicq_u8
#define SF svbic_x
#elif defined(AND)
#define VF vandq_u8
#define SF svand_x
#else
#error "select an operation"
#endif
#endif

long popcnt(PARAMS) {
  uint64_t r = 0;
#ifndef ONE
  (void)mlen;
#endif
  while (n >= 16) {
    long k = n / 16;
    if (k > 15) k = 15;
    n -= k * 16;
    uint8x16_t c0 = vdupq_n_u8(0), c1 = c0, c2 = c0, c3 = c0;
    do {
      const uint8_t *p = (const uint8_t *)s;
#ifndef ONE
      const uint8_t *q = (const uint8_t *)m;
      m += 16;
#endif
      s += 16;
      c0 = vaddq_u8(c0, vcntq_u8(VOP(0)));
      c1 = vaddq_u8(c1, vcntq_u8(VOP(1)));
      c2 = vaddq_u8(c2, vcntq_u8(VOP(2)));
      c3 = vaddq_u8(c3, vcntq_u8(VOP(3)));
      c0 = vaddq_u8(c0, vcntq_u8(VOP(4)));
      c1 = vaddq_u8(c1, vcntq_u8(VOP(5)));
      c2 = vaddq_u8(c2, vcntq_u8(VOP(6)));
      c3 = vaddq_u8(c3, vcntq_u8(VOP(7)));
    } while (--k);
    r += vaddlvq_u16(vpadalq_u8(vpadalq_u8(vpadalq_u8(vpaddlq_u8(c0), c1), c2), c3));
  }
  if (n > 0) {
    svuint64_t c = svdup_u64(0);
    long i = 0;
#pragma clang loop unroll(disable)
    do {
      svbool_t t = svwhilelt_b64(i, n);
      c = svadd_m(t, c, svcnt_x(t, SOP(t, i)));
      i += svcntd();
    } while (i < n);
    r += svaddv(svptrue_b64(), c);
  }
  return r;
}
