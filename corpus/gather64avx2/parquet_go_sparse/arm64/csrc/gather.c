#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

#if W == 4
typedef uint32_t T;
#define VL svcntw()
#define WHILE svwhilelt_b32
#define TRUE svptrue_b32
#else
typedef uint64_t T;
#define VL svcntd()
#define WHILE svwhilelt_b64
#define TRUE svptrue_b64
#endif
typedef T __attribute__((aligned(1), may_alias)) U; /* any stride, any alignment */

/* d[i] = element at s + i*off for i < n. Every element is read exactly once. */
void gather(T *restrict d, long n, const uint8_t *restrict s, long len, unsigned long off) {
  if (off == W) { /* contiguous: a copy */
    while (n >= 64 / W) {
      uint8x16_t a = vld1q_u8(s), b = vld1q_u8(s + 16), c = vld1q_u8(s + 32), e = vld1q_u8(s + 48);
      vst1q_u8((uint8_t *)d, a), vst1q_u8((uint8_t *)d + 16, b), vst1q_u8((uint8_t *)d + 32, c), vst1q_u8((uint8_t *)d + 48, e);
      s += 64, d += 64 / W, n -= 64 / W;
    }
    long i = 0;
    svbool_t t = TRUE(), p = WHILE(i, n);
    while (svptest_first(t, p)) {
      svst1(p, d + i, svld1(p, (const T *)s + i));
      i += VL;
      p = WHILE(i, n);
    }
    return;
  }
  /* Four pointers instead of one: a single one, advanced after each load, allows only one load per cycle. */
  const uint8_t *p = s + 2 * off, *q = p + 2 * off, *r = q + 2 * off;
  __asm__("" : "+r"(p), "+r"(q), "+r"(r));
  unsigned long step = 8 * off;
  while (n >= 8) {
#if W == 4
#define G(k, p) uint8x16_t x##k = (uint8x16_t)(uint32x4_t){*(const U *)p}, y##k = (uint8x16_t)(uint32x4_t){*(const U *)(p + off)}; x##k = (uint8x16_t)vzip1q_u32((uint32x4_t)x##k, (uint32x4_t)y##k); p += step;
    G(0, s) G(1, p) G(2, q) G(3, r)
#undef G
    vst1q_u32(d, (uint32x4_t)vzip1q_u64((uint64x2_t)x0, (uint64x2_t)x1));
    vst1q_u32(d + 4, (uint32x4_t)vzip1q_u64((uint64x2_t)x2, (uint64x2_t)x3));
#else
#define G(k, p) uint64x2_t x##k = {*(const U *)p}, y##k = {*(const U *)(p + off)}; vst1q_u64(d + 2 * k, vzip1q_u64(x##k, y##k)); p += step;
    G(0, s) G(1, p) G(2, q) G(3, r)
#undef G
#endif
    d += 8;
    n -= 8;
  }
#define G(k) T x##k = *(const U *)s; s += off;
  if (n & 4) {
    G(0) G(1) G(2) G(3)
    d[0] = x0, d[1] = x1, d[2] = x2, d[3] = x3;
    d += 4;
  }
  if (n & 2) {
    G(0) G(1)
    d[0] = x0, d[1] = x1;
    d += 2;
  }
  if (n & 1) *d = *(const U *)s;
}
