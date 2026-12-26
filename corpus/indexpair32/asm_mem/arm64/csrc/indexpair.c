#include <stdint.h>

/* Finds the first item of W bytes that equals its successor and returns its byte
 * offset, or -1. W is 1, 2, 4, 8, 16 or 32 (cflags -DW=n); n is the length in
 * bytes, a multiple of W. The main loop only finds the block with the hit, the
 * tail loop finds the position in it. */
#ifndef W
#define W 1
#endif

#if W <= 8
#include <arm_sve.h>

#if W == 1
#define SLD svld1_vnum_u8
#define SEQ svcmpeq_u8
#define SNE svcmpne_u8
#define TRUE svptrue_b8()
typedef uint8_t T;
#elif W == 2
#define SLD svld1_vnum_u16
#define SEQ svcmpeq_u16
#define SNE svcmpne_u16
#define TRUE svptrue_b16()
typedef uint16_t T;
#elif W == 4
#define SLD svld1_vnum_u32
#define SEQ svcmpeq_u32
#define SNE svcmpne_u32
#define TRUE svptrue_b32()
typedef uint32_t T;
#else
#define SLD svld1_vnum_u64
#define SEQ svcmpeq_u64
#define SNE svcmpne_u64
#define TRUE svptrue_b64()
typedef uint64_t T;
#endif

#define P(k) SLD(t, (const T *)(b + i), k)
#define Q(k) SLD(t, (const T *)(c + i), k)

long index_pair(const uint8_t *b, long n) {
  const uint8_t *c = b + W;
  long i = 0, vl = svcntb();
  svbool_t t = TRUE, all = svptrue_b8();
  n -= W;
  /* Each comparison is governed by the result of an earlier one: a lane stays
   * set while all its pairs differ. That saves the predicate ORs. */
  for (; i + 4 * vl <= n; i += 4 * vl) {
    svbool_t x = SNE(t, P(0), Q(0));
    svbool_t y = SNE(t, P(1), Q(1));
    x = SNE(x, P(2), Q(2));
    y = SNE(y, P(3), Q(3));
    if (svptest_any(t, svnand_z(t, x, y))) break;
  }
  for (; i < n; i += vl) {
    /* a byte predicate serves every width, the count of the bytes before the
     * first hit is its offset */
    t = svwhilelt_b8_s64(i, n);
    svbool_t m = SEQ(t, P(0), Q(0));
    if (svptest_any(all, m)) return i + svcntp_b8(all, svbrkb_z(all, m));
  }
  return -1;
}

#else
#include <arm_neon.h>

#define MAXP(x, y) vpmaxq_u32(vreinterpretq_u32_u8(x), vreinterpretq_u32_u8(y))
#define LD(k) vld1q_u8(b + i + 16 * (k))

/* An item is equal when the largest 32-bit part of the difference is zero. */
long index_pair(const uint8_t *b, long n) {
  long i = 0;
#if W == 16
  if (n >= 80) {
    uint8x16_t v0 = LD(0);
    do {
      uint8x16_t v1 = LD(1), v2 = LD(2), v3 = LD(3), v4 = LD(4);
      uint32x4_t x = MAXP(veorq_u8(v0, v1), veorq_u8(v1, v2));
      uint32x4_t y = MAXP(veorq_u8(v2, v3), veorq_u8(v3, v4));
      if (vminvq_u32(vpmaxq_u32(x, y)) == 0) break;
      __asm__ volatile(""); /* keeps the branch: clang would turn it into csel */
      v0 = v4;
      i += 64;
    } while (i + 80 <= n);
  }
#else
  if (n >= 160) {
    uint8x16_t v0 = LD(0), v1 = LD(1);
    do {
      uint8x16_t v2 = LD(2), v3 = LD(3), v4 = LD(4), v5 = LD(5);
      uint8x16_t v6 = LD(6), v7 = LD(7), v8 = LD(8), v9 = LD(9);
      uint8x16_t d0 = vorrq_u8(veorq_u8(v0, v2), veorq_u8(v1, v3));
      uint8x16_t d1 = vorrq_u8(veorq_u8(v2, v4), veorq_u8(v3, v5));
      uint8x16_t d2 = vorrq_u8(veorq_u8(v4, v6), veorq_u8(v5, v7));
      uint8x16_t d3 = vorrq_u8(veorq_u8(v6, v8), veorq_u8(v7, v9));
      if (vminvq_u32(vpmaxq_u32(MAXP(d0, d1), MAXP(d2, d3))) == 0) break;
      __asm__ volatile(""); /* keeps the branch: clang would turn it into csel */
      v0 = v8;
      v1 = v9;
      i += 128;
    } while (i + 160 <= n);
  }
#endif
  for (; i + W < n; i += W) {
    const uint64_t *p = (const uint64_t *)(b + i), *q = p + W / 8;
#if W == 16
    if (p[0] == q[0] && p[1] == q[1]) return i;
#else
    if (p[0] == q[0] && p[1] == q[1] && p[2] == q[2] && p[3] == q[3]) return i;
#endif
  }
  return -1;
}
#endif
