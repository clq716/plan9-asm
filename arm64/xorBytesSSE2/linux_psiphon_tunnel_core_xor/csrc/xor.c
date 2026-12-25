#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* d[i] = a[i] ^ b[i] for n bytes. cflags select the parameter list:
 *   -DSIZE  three slices and a separate byte count, slice lengths are ignored
 *   -DPTRS  three pointers and the byte count
 *   -DSRC0  three slices, the length of the first source counts
 *   -DSRC1  three slices, the length of the second source counts
 *
 * All loads of a block come before its first store, so d may be a or b. */
#if defined(SIZE)
#define PARAMS uint8_t *d, long dn, const uint8_t *a, long an, const uint8_t *b, long bn, long n
#elif defined(PTRS)
#define PARAMS uint8_t *d, const uint8_t *a, const uint8_t *b, long n
#elif defined(SRC0)
#define PARAMS uint8_t *d, long dn, const uint8_t *a, long n, const uint8_t *b, long bn
#elif defined(SRC1)
#define PARAMS uint8_t *d, long dn, const uint8_t *a, long an, const uint8_t *b, long n
#else
#error "select a parameter list"
#endif

#define UNROLL _Pragma("clang loop unroll(full)")
#define BLOCK(N)                                                                           \
  {                                                                                        \
    uint8x16_t r[N];                                                                       \
    UNROLL for (int j = 0; j < N; j++) r[j] = veorq_u8(vld1q_u8(a + 16 * j), vld1q_u8(b + 16 * j)); \
    UNROLL for (int j = 0; j < N; j++) vst1q_u8(d + 16 * j, r[j]);                         \
    n -= 16 * N, a += 16 * N, b += 16 * N, d += 16 * N;                                    \
  }

void xor_bytes(PARAMS) {
  while (n >= 128) BLOCK(8)
  if (n >= 64) BLOCK(4)
  long i = 0;
  svbool_t p = svwhilelt_b8(i, n);
  while (svptest_first(svptrue_b8(), p)) {
    svst1(p, d + i, sveor_x(p, svld1(p, a + i), svld1(p, b + i)));
    i += svcntb();
    p = svwhilelt_b8(i, n);
  }
}
