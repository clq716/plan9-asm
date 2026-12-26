#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* dst[i] = a[i] OP b[i] for n 64-bit words, returns the number of set bits of the
 * result. cflags select the operation: -DAND,
 * -DOR, -DXOR or -DANDNOT (a &^ b).
 *
 * All loads of a block come before its first store, so dst may be a or b. */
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

#define UNROLL _Pragma("clang loop unroll(full)")
#define LOADS(N)                                                                             \
  uint8x16_t r[N];                                                                           \
  UNROLL for (int j = 0; j < N; j++)                                                         \
    r[j] = VF(vld1q_u8((const uint8_t *)(a + 2 * j)), vld1q_u8((const uint8_t *)(b + 2 * j)));
#define STORES(N) UNROLL for (int j = 0; j < N; j++) vst1q_u8((uint8_t *)(d + 2 * j), r[j]);
#define ADVANCE(N) n -= 2 * N, a += 2 * N, b += 2 * N, d += 2 * N;

/* A block of 128 bytes adds at most 16 to each byte lane, so the lanes are
 * drained after 15 blocks. */
long bitops_card(uint64_t *d, long dn, const uint64_t *a, long n, const uint64_t *b, long bn) {
  uint64_t sum = 0;
  while (n >= 16) {
    long k = n / 16;
    if (k > 15) k = 15;
    uint8x16_t c0 = vdupq_n_u8(0), c1 = c0, c2 = c0, c3 = c0;
    do {
      LOADS(8) STORES(8) ADVANCE(8)
      c0 = vaddq_u8(vaddq_u8(c0, vcntq_u8(r[0])), vcntq_u8(r[4]));
      c1 = vaddq_u8(vaddq_u8(c1, vcntq_u8(r[1])), vcntq_u8(r[5]));
      c2 = vaddq_u8(vaddq_u8(c2, vcntq_u8(r[2])), vcntq_u8(r[6]));
      c3 = vaddq_u8(vaddq_u8(c3, vcntq_u8(r[3])), vcntq_u8(r[7]));
    } while (--k);
    sum += vaddlvq_u16(vpadalq_u8(vpadalq_u8(vpadalq_u8(vpaddlq_u8(c0), c1), c2), c3));
  }
  long i = 0;
  svbool_t p = svwhilelt_b64(i, n);
  if (svptest_first(svptrue_b64(), p)) {
    svuint64_t c = svdup_u64(0);
    do {
      svuint64_t r = SF(p, svld1(p, a + i), svld1(p, b + i));
      svst1(p, d + i, r);
      c = svadd_m(p, c, svcnt_x(p, r));
      i += svcntd();
      p = svwhilelt_b64(i, n);
    } while (svptest_first(svptrue_b64(), p));
    sum += svaddv(svptrue_b64(), c);
  }
  return sum;
}
