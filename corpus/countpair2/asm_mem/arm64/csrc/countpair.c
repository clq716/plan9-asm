#include <arm_neon.h>
#if !defined W || W <= 8
#include <arm_sve.h>
#endif
#include <stdint.h>

/* Counts the items of W bytes that equal their predecessor. W is 2, 4, 8, 16 or
 * 32 (cflags -DW=n); n is the length in bytes, a multiple of W.
 *
 * The input moved up by one item is assembled with ext from vectors that are in
 * registers already. Loading it at p-W would split a cache line in every block
 * and is slower on this CPU. Equal lanes are all ones, so subtracting the mask
 * counts them. */
#ifndef W
#define W 2
#endif

#if W == 2
#define EQ(a, b) vceqq_u16(vreinterpretq_u16_u8(a), vreinterpretq_u16_u8(b))
#define SUB vsubq_u16
#define SUM vaddlvq_u16
#define ZERO vdupq_n_u16(0)
#define LIMIT 65535 /* blocks until a lane can overflow */
#define SLD svld1_u16
#define SEQ svcmpeq_u16
#define CNTP svcntp_b16
typedef uint16_t T;
typedef uint16x8_t V;
#elif W == 4
#define EQ(a, b) vceqq_u32(vreinterpretq_u32_u8(a), vreinterpretq_u32_u8(b))
#define SUB vsubq_u32
#define SUM vaddlvq_u32
#define ZERO vdupq_n_u32(0)
#define SLD svld1_u32
#define SEQ svcmpeq_u32
#define CNTP svcntp_b32
typedef uint32_t T;
typedef uint32x4_t V;
#else
#define EQ(a, b) vceqq_u64(vreinterpretq_u64_u8(a), vreinterpretq_u64_u8(b))
#define SUB vsubq_u64
#define SUM vaddvq_u64
#define ZERO vdupq_n_u64(0)
#define SLD svld1_u64
#define SEQ svcmpeq_u64
#define CNTP svcntp_b64
typedef uint64_t T;
typedef uint64x2_t V;
#endif

#if W != 2 && W != 8
#define LIMIT 0xffffffffL /* the lanes have 32 bits; reached from 256 GB on (W = 32: 512 GB) */
#endif

/* the 16 bytes that end W bytes before the end of b, a is the vector before b */
#if W < 16
#define PREV(a, b) vextq_u8(a, b, 16 - W)
#else
#define PREV(a, b) (a)
#endif

/* an item is equal when all its 32-bit parts are */
#define MINP(x, y) vpminq_u32(vreinterpretq_u32_u64(x), vreinterpretq_u32_u64(y))

long count_pair(const uint8_t *b, long n) {
  long r = 0;
  const uint8_t *end = b + n;
#if W == 32
  if (n >= 128) {
    r = -1; /* the first item is compared with itself, which is one hit too many */
    uint8x16_t v6 = vld1q_u8(b), v7 = vld1q_u8(b + 16);
    do {
      uint32x4_t c = vdupq_n_u32(0);
      long k = n / 128;
      if (k > LIMIT) k = LIMIT;
      n -= k * 128;
      do {
        uint8x16_t u0 = v6, u1 = v7;
        uint8x16_t v0 = vld1q_u8(b), v1 = vld1q_u8(b + 16), v2 = vld1q_u8(b + 32), v3 = vld1q_u8(b + 48);
        uint8x16_t v4 = vld1q_u8(b + 64), v5 = vld1q_u8(b + 80);
        v6 = vld1q_u8(b + 96);
        v7 = vld1q_u8(b + 112);
        b += 128;
        V m0 = vandq_u64(EQ(v0, u0), EQ(v1, u1)), m1 = vandq_u64(EQ(v2, v0), EQ(v3, v1));
        V m2 = vandq_u64(EQ(v4, v2), EQ(v5, v3)), m3 = vandq_u64(EQ(v6, v4), EQ(v7, v5));
        c = vsubq_u32(c, vpminq_u32(MINP(m0, m1), MINP(m2, m3)));
      } while (--k);
      r += vaddlvq_u32(c);
    } while (n >= 128);
#else
  if (n >= 64) {
    /* the first item is compared with itself, which is one hit too many */
    r = -1;
    uint8x16_t v0, v1, v2 = vld1q_u8(b), v3 = v2;
#if W < 16
    v3 = vextq_u8(v2, v2, W); /* the first item becomes the last one */
#endif
#ifdef LIMIT
    do {
      long k = n / 64;
      if (k > LIMIT) k = LIMIT;
      n -= k * 64;
#else
    long k = n / 64;
#endif
#if W <= 8
      V c0 = ZERO, c1 = c0, c2 = c0, c3 = c0;
#else
      uint32x4_t c = vdupq_n_u32(0);
#endif
      do {
        uint8x16_t u = v3;
        v0 = vld1q_u8(b);
        v1 = vld1q_u8(b + 16);
        v2 = vld1q_u8(b + 32);
        v3 = vld1q_u8(b + 48);
        b += 64;
        V m0 = EQ(v0, PREV(u, v0)), m1 = EQ(v1, PREV(v0, v1));
        V m2 = EQ(v2, PREV(v1, v2)), m3 = EQ(v3, PREV(v2, v3));
#if W <= 8
        c0 = SUB(c0, m0);
        c1 = SUB(c1, m1);
        c2 = SUB(c2, m2);
        c3 = SUB(c3, m3);
#else
        c = vsubq_u32(c, vpminq_u32(MINP(m0, m1), MINP(m2, m3)));
#endif
      } while (--k);
#if W <= 8
      r += SUM(c0) + SUM(c1) + SUM(c2) + SUM(c3);
#else
      r += vaddlvq_u32(c);
#endif
#ifdef LIMIT
    } while (n >= 64);
#endif
#endif
  } else {
    b += W;
  }
#if W <= 8
  n = end - b;
  for (long i = 0; i < n; i += svcntb()) {
    svbool_t t = svwhilelt_b8_s64(i, n); /* a byte predicate serves every width */
    r += CNTP(t, SEQ(t, SLD(t, (const T *)(b + i)), SLD(t, (const T *)(b + i - W))));
  }
#else
#pragma clang loop unroll(disable) vectorize(disable)
  for (; b < end; b += W) {
    const uint64_t *p = (const uint64_t *)b, *q = p - W / 8;
#if W == 16
    r += p[0] == q[0] && p[1] == q[1];
#else
    r += p[0] == q[0] && p[1] == q[1] && p[2] == q[2] && p[3] == q[3];
#endif
  }
#endif
  return r;
}
