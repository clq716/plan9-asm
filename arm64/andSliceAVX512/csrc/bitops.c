#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* dst[i] = a[i] OP b[i] for n 64-bit words. cflags select the operation: -DAND,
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

void bitops(uint64_t *d, long dn, const uint64_t *a, long n, const uint64_t *b, long bn) {
  while (n >= 16) {
    LOADS(8) STORES(8) ADVANCE(8)
  }
  if (n >= 8) {
    LOADS(4) STORES(4) ADVANCE(4)
  }
  long i = 0;
  svbool_t p = svwhilelt_b64(i, n);
  while (svptest_first(svptrue_b64(), p)) {
    svst1(p, d + i, SF(p, svld1(p, a + i), svld1(p, b + i)));
    i += svcntd();
    p = svwhilelt_b64(i, n);
  }
}
