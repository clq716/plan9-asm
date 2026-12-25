#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* Counts the items of W bytes that equal their predecessor. W is 1, 2, 4, 8, 16
 * or 32 (cflags -DW=n); n is the length in bytes, a multiple of W.
 *
 * The input moved up by one item is assembled with ext from vectors that are in
 * registers already. Loading it at p-W would split a cache line in every block
 * and is slower on this CPU. Equal lanes are all ones, so subtracting the mask
 * counts them. The byte lanes are drained after at most 255 blocks. */
#ifndef W
#define W 1
#endif

#if W == 1
#define EQ(a, b) vceqq_u8(a, b)
#define SUB vsubq_u8
#define SUM vaddlvq_u8
#define ZERO vdupq_n_u8(0)
#define SLD svld1_u8
#define SEQ svcmpeq_u8
#define WHILE svwhilelt_b8_s64
#define CNTP svcntp_b8
typedef uint8_t T;
typedef uint8x16_t V;
#elif W == 2
#define EQ(a, b) vceqq_u16(vreinterpretq_u16_u8(a), vreinterpretq_u16_u8(b))
#define SUB vsubq_u16
#define SUM vaddlvq_u16
#define ZERO vdupq_n_u16(0)
#define SLD svld1_u16
#define SEQ svcmpeq_u16
#define WHILE svwhilelt_b16_s64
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
#define WHILE svwhilelt_b32_s64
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
#define WHILE svwhilelt_b64_s64
#define CNTP svcntp_b64
typedef uint64_t T;
typedef uint64x2_t V;
#endif

#define L (W / (long)sizeof(T)) /* lanes per item */

/* the 16 bytes that end W bytes before the end of b, a is the vector before b */
#if W < 16
#define PREV(a, b) vextq_u8(a, b, 16 - W)
#else
#define PREV(a, b) (a)
#endif

long count_pair(const uint8_t *b, long n) {
  long r = 0;
  if (n < 2 * W) return 0;
  const T *p = (const T *)b + L, *end = (const T *)(b + n);
  if (n >= 64) {
    /* what stands before the first item must differ from it */
    uint8x16_t v0, v1, v2 = vmvnq_u8(vld1q_u8(b)), v3;
#if W < 16
    v3 = vextq_u8(v2, v2, W); /* the inverted first item becomes the last one */
#elif W == 16
    v3 = v2;
#else
    v3 = vmvnq_u8(vld1q_u8(b + 16));
#endif
    do {
      long k = n / 64;
      if (k > 255) k = 255;
      n -= k * 64;
#if W <= 8
      V c0 = ZERO, c1 = c0, c2 = c0, c3 = c0;
#else
      uint32x4_t c = vdupq_n_u32(0);
#endif
      do {
#if W == 32
        uint8x16_t u0 = v2, u1 = v3;
#else
        uint8x16_t u = v3;
#endif
        v0 = vld1q_u8(b);
        v1 = vld1q_u8(b + 16);
        v2 = vld1q_u8(b + 32);
        v3 = vld1q_u8(b + 48);
        b += 64;
#if W == 32
        V m0 = EQ(v0, u0), m1 = EQ(v1, u1), m2 = EQ(v2, v0), m3 = EQ(v3, v1);
#else
        V m0 = EQ(v0, PREV(u, v0)), m1 = EQ(v1, PREV(v0, v1));
        V m2 = EQ(v2, PREV(v1, v2)), m3 = EQ(v3, PREV(v2, v3));
#endif
#if W <= 8
        c0 = SUB(c0, m0);
        c1 = SUB(c1, m1);
        c2 = SUB(c2, m2);
        c3 = SUB(c3, m3);
#else
        /* an item is equal when all its 32-bit parts are */
#define MINP(x, y) vpminq_u32(vreinterpretq_u32_u64(x), vreinterpretq_u32_u64(y))
        uint32x4_t m = vpminq_u32(MINP(m0, m1), MINP(m2, m3));
#if W == 32
        m = vcombine_u32(vpmin_u32(vget_low_u32(m), vget_high_u32(m)), vdup_n_u32(0));
#endif
        c = vsubq_u32(c, m);
#endif
      } while (--k);
#if W <= 8
      r += SUM(c0) + SUM(c1) + SUM(c2) + SUM(c3);
#else
      r += vaddlvq_u32(c);
#endif
    } while (n >= 64);
    p = (const T *)b;
  }
#if W <= 8
  n = end - p;
  const T *q = p - 1;
  for (long i = 0; i < n; i += svcntb() / sizeof(T)) {
    svbool_t t = WHILE(i, n);
    r += CNTP(t, SEQ(t, SLD(t, p + i), SLD(t, q + i)));
  }
#else
  for (; p < end; p += L) {
    uint64_t d = 0;
    for (long i = 0; i < L; i++) d |= p[i] ^ p[i - L];
    r += d == 0;
  }
#endif
  return r;
}
