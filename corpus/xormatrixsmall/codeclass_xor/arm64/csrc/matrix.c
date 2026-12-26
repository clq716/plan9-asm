#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* d[i] = s[0][i] ^ s[1][i] ^ ... ^ s[k-1][i] for n bytes.
 *
 * Every block is summed in registers and stored once, because stores are the
 * scarce resource, and two sources are added at a time with eor3: that takes half
 * the vector operations and leaves the loads as the limit. All loads of a block come before its stores, so d may be one
 * of the sources. */
typedef struct {
  const uint8_t *p;
  long len, cap;
} slice;

#define UNROLL _Pragma("clang loop unroll(full)")
#define ONCE _Pragma("clang loop unroll(disable)")
#define BLOCK(N)                                                                  \
  {                                                                               \
    uint8x16_t r[N];                                                              \
    const uint8_t *p = s->p + i;                                                  \
    UNROLL for (int j = 0; j < N; j++) r[j] = vld1q_u8(p + 16 * j);               \
    const slice *q = s + 1;                                                       \
    long m = k - 1;                                                               \
    ONCE for (; m > 1; m -= 2) {                                                  \
      const uint8_t *p1 = q[0].p + i, *p2 = q[1].p + i;                           \
      q += 2;                                                                     \
      UNROLL for (int j = 0; j < N; j++)                                          \
        r[j] = veor3q_u8(r[j], vld1q_u8(p1 + 16 * j), vld1q_u8(p2 + 16 * j));     \
    }                                                                             \
    if (m > 0) {                                                                  \
      p = q->p + i;                                                               \
      UNROLL for (int j = 0; j < N; j++) r[j] = veorq_u8(r[j], vld1q_u8(p + 16 * j)); \
    }                                                                             \
    uint8_t *o = d + i;                                                           \
    UNROLL for (int j = 0; j < N; j++) vst1q_u8(o + 16 * j, r[j]);                \
    i += 16 * N, n -= 16 * N;                                                     \
  }

void matrix(uint8_t *d, long n, const slice *s, long k) {
  if (k <= 0) return;
  long i = 0;
  while (n >= 256) BLOCK(16)
  if (n >= 128) BLOCK(8)
  if (n >= 64) BLOCK(4)
  /* fewer than 64 bytes: two vectors at a time */
  n += i;
  svbool_t p0 = svwhilelt_b8(i, n);
  while (svptest_first(svptrue_b8(), p0)) {
    long i1 = i + svcntb();
    svbool_t p1 = svwhilelt_b8(i1, n);
    const uint8_t *p = s->p;
    svuint8_t x = svld1(p0, p + i), y = svld1(p1, p + i1);
    const slice *q = s + 1;
    ONCE for (long m = k - 1; m > 0; m--) {
      p = (q++)->p;
      x = sveor_x(svptrue_b8(), x, svld1(p0, p + i));
      y = sveor_x(svptrue_b8(), y, svld1(p1, p + i1));
    }
    svst1(p0, d + i, x);
    svst1(p1, d + i1, y);
    i = i1 + svcntb();
    p0 = svwhilelt_b8(i, n);
  }
}
