/* Poly1305 blocks: h = (h + block) * r mod 2^130 - 5 for each 16 bytes.
 *
 * Short inputs use 64-bit limbs, one block after the other. The result of each
 * block is needed for the next one, so long inputs use NEON with 26-bit limbs and
 * four independent sums that are multiplied by r^4 or r^8. */
#include <arm_neon.h>
#include <stdint.h>

#include "loop.h"

typedef uint64_t u64;
typedef unsigned __int128 u128;
typedef uint32x4_t V;
typedef uint64x2_t W;

typedef struct {
  u64 h0, h1, h2;
} acc;

/* (h2, h1, h0) * (r1, r0), partially reduced to less than 2^131. The top four bits
 * of r0 and r1 are zero and h2 is at most 9 (7 in the state, the 1 of the block and a
 * carry), so no sum below overflows. */
static inline __attribute__((always_inline)) acc mul(acc h, u64 r0, u64 r1) {
  u128 d0 = (u128)h.h0 * r0;
  u128 d1 = (u128)h.h0 * r1 + (u128)h.h1 * r0 + (u64)(d0 >> 64);
  u128 d2 = (u128)h.h1 * r1 + h.h2 * r0 + (u64)(d1 >> 64);
  u64 t2 = d2, t3 = (u64)(d2 >> 64) + h.h2 * r1;
  u128 c = (u128)t3 << 64 | (t2 & ~3ull);
  c += c >> 2;
  acc o;
  u128 l = (u128)(u64)d0 + (u64)c;
  u128 m = (u128)(u64)d1 + (u64)(c >> 64) + (u64)(l >> 64);
  o.h0 = l, o.h1 = m, o.h2 = (t2 & 3) + (u64)(m >> 64);
  return o;
}

static inline acc add(acc h, u64 m0, u64 m1, u64 m2) {
  u128 l = (u128)h.h0 + m0;
  u128 m = (u128)h.h1 + m1 + (u64)(l >> 64);
  h.h0 = l, h.h1 = m, h.h2 += m2 + (u64)(m >> 64);
  return h;
}

static inline u64 load(const uint8_t *p) {
  return ((const struct { u64 v; } __attribute__((packed)) *)p)->v;
}

#define MASK 0x3ffffff

#define WIDE 256 /* shortest input for NEON; needs at least 192 */

/* The five limbs of h go to one lane of p; limb 4 may have a few more bits. The empty
 * asm makes clang do it at once, which frees the general registers. PUT is SET or, for
 * the first lane of p, ALL. */
#define SET(x, v, lane) vsetq_lane_u32(x, v, lane)
#define ALL(x, v, lane) vdupq_n_u32(x)
#define LIMBS(p, h, lane, PUT)                                                 \
  p##0 = PUT(h.h0 & MASK, p##0, lane);                              \
  p##1 = PUT(h.h0 >> 26 & MASK, p##1, lane);                        \
  p##2 = PUT((h.h0 >> 52 | h.h1 << 12) & MASK, p##2, lane);         \
  p##3 = PUT(h.h1 >> 14 & MASK, p##3, lane);                        \
  p##4 = PUT(h.h1 >> 40 | h.h2 << 24, p##4, lane);                  \
  __asm__ volatile("" : "+w"(p##0), "+w"(p##1), "+w"(p##2), "+w"(p##3), "+w"(p##4))

#define ML(d, a, b) d##l = vmlal_u32(d##l, vget_low_u32(a), vget_low_u32(b)), d##h = vmlal_high_u32(d##h, a, b)
#define MU(d, a, b) d##l = vmull_u32(vget_low_u32(a), vget_low_u32(b)), d##h = vmull_high_u32(a, b)
#define MLL(d, a, b, i) d##l = vmlal_laneq_u32(d##l, vget_low_u32(a), b, i), d##h = vmlal_high_laneq_u32(d##h, a, b, i)
#define MUL(d, a, b, i) d##l = vmull_laneq_u32(vget_low_u32(a), b, i), d##h = vmull_high_laneq_u32(a, b, i)
#define CARRY(a, b)                                                            \
  b##l = vsraq_n_u64(b##l, a##l, 26), b##h = vsraq_n_u64(b##h, a##h, 26),      \
  a##l = vandq_u64(a##l, m26), a##h = vandq_u64(a##h, m26)
#define CARRY5(a, b)                                                           \
  {                                                                            \
    W x = vshrq_n_u64(a##l, 26), y = vshrq_n_u64(a##h, 26);                    \
    b##l = vaddq_u64(b##l, x), b##h = vaddq_u64(b##h, y);                      \
    b##l = vaddq_u64(b##l, vshlq_n_u64(x, 2));                                 \
    b##h = vaddq_u64(b##h, vshlq_n_u64(y, 2));                                 \
    a##l = vandq_u64(a##l, m26), a##h = vandq_u64(a##h, m26);                  \
  }
#define NARROW(a) vuzp1q_u32(vreinterpretq_u32_u64(a##l), vreinterpretq_u32_u64(a##h))

typedef struct {
  V v[5];
} vec5;

#define X5(x) vaddq_u32(x, vshlq_n_u32(x, 2))
#define FIRST(a0, a1, a2, a3, a4, u, v, w)                                                                              \
  MUL(d0, a0, u, 0); MUL(d1, a0, u, 1); MUL(d2, a0, u, 2); MUL(d3, a0, u, 3); MUL(d4, a0, w, 0);                        \
  REST(a1, a2, a3, a4, u, v)
#define REST(a1, a2, a3, a4, u, v)                                                                                      \
  MLL(d0, a1, v, 3); MLL(d1, a1, u, 0); MLL(d2, a1, u, 1); MLL(d3, a1, u, 2); MLL(d4, a1, u, 3);                        \
  MLL(d0, a2, v, 2); MLL(d1, a2, v, 3); MLL(d2, a2, u, 0); MLL(d3, a2, u, 1); MLL(d4, a2, u, 2);                        \
  MLL(d0, a3, v, 1); MLL(d1, a3, v, 2); MLL(d2, a3, v, 3); MLL(d3, a3, u, 0); MLL(d4, a3, u, 1);                        \
  MLL(d0, a4, v, 0); MLL(d1, a4, v, 1); MLL(d2, a4, v, 2); MLL(d3, a4, v, 3); MLL(d4, a4, u, 0)
#define REDUCE                                                                 \
  CARRY(d0, d1); CARRY(d3, d4); CARRY(d1, d2); CARRY5(d4, d0);                 \
  CARRY(d2, d3); CARRY(d0, d1); CARRY(d3, d4);
#define ABSORB                                                                                                          \
  h0 = vaddq_u32(NARROW(d0), b.v[0]), h1 = vaddq_u32(NARROW(d1), b.v[1]), h2 = vaddq_u32(NARROW(d2), b.v[2]);           \
  h3 = vaddq_u32(NARROW(d3), b.v[3]), h4 = vaddq_u32(NARROW(d4), b.v[4]);

/* h * h, less than 2^135. */
static inline acc square(acc h) {
  u64 h2 = 2 * h.h2;
  u128 a = (u128)h.h0 * h.h0, m = (u128)h.h0 * h.h1, b = (u128)h.h1 * h.h1;
  u128 e = (u128)h.h0 * h2, f = (u128)h.h1 * h2;
  u128 c1 = (u128)(u64)(m << 1) + (u64)(a >> 64);
  u128 c2 = (u128)(u64)b + (u64)(m >> 63) + (u64)e + (u64)(c1 >> 64);
  u128 c3 = (u128)(u64)(b >> 64) + (u64)(m >> 127) + (u64)(e >> 64) + (u64)f + (u64)(c2 >> 64);
  u64 w2 = c2, w3 = c3, w4 = h.h2 * h.h2 + (u64)(f >> 64) + (u64)(c3 >> 64);
  acc o = {(u64)a, (u64)c1, w2 & 3};
  o = add(o, w2 & ~3ull, w3, w4);
  return add(o, w2 >> 2 | w3 << 62, w3 >> 2 | w4 << 62, w4 >> 2);
}

static inline __attribute__((always_inline)) vec5 blocks4(const uint8_t *m) {
  V a = vreinterpretq_u32_u8(vld1q_u8(m)), b = vreinterpretq_u32_u8(vld1q_u8(m + 16));
  V c = vreinterpretq_u32_u8(vld1q_u8(m + 32)), d = vreinterpretq_u32_u8(vld1q_u8(m + 48));
  V p = vtrn1q_u32(a, b), q = vtrn2q_u32(a, b), r = vtrn1q_u32(c, d), s = vtrn2q_u32(c, d);
#define D(x) vreinterpretq_u64_u32(x)
#define S(x) vreinterpretq_u32_u64(x)
  V w0 = S(vzip1q_u64(D(p), D(r))), w1 = S(vzip1q_u64(D(q), D(s)));
  V w2 = S(vzip2q_u64(D(p), D(r))), w3 = S(vzip2q_u64(D(q), D(s)));
  V m26 = vdupq_n_u32(MASK);
  vec5 o;
  o.v[0] = vandq_u32(w0, m26);
  o.v[1] = vandq_u32(vsliq_n_u32(vshrq_n_u32(w0, 26), w1, 6), m26);
  o.v[2] = vandq_u32(vsliq_n_u32(vshrq_n_u32(w1, 20), w2, 12), m26);
  o.v[3] = vandq_u32(vsliq_n_u32(vshrq_n_u32(w2, 14), w3, 18), m26);
  o.v[4] = vorrq_u32(vshrq_n_u32(w3, 8), vdupq_n_u32(1 << 24));
  return o;
}

/* n is a multiple of 64 and at least 192. */
static inline __attribute__((always_inline)) acc neon(acc g, u64 r0, u64 r1, const uint8_t *m, long n) {
  V zero = vdupq_n_u32(0), h0 = zero, h1 = zero, h2 = zero, h3 = zero, h4 = zero;
  LIMBS(h, g, 0, SET);
  vec5 b = blocks4(m);
  h0 = vaddq_u32(h0, b.v[0]), h1 = vaddq_u32(h1, b.v[1]), h2 = vaddq_u32(h2, b.v[2]);
  h3 = vaddq_u32(h3, b.v[3]), h4 = vaddq_u32(h4, b.v[4]);
  V p0, p1, p2, p3, p4; /* r^4, r^3, r^2, r in the lanes 0-3 */
  acc r = {r0, r1, 0};
  LIMBS(p, r, 3, ALL);
  r = mul(r, r0, r1);
  LIMBS(p, r, 2, SET);
  r = mul(r, r0, r1);
  LIMBS(p, r, 1, SET);
  r = mul(r, r0, r1);
  LIMBS(p, r, 0, SET);
  /* k0 = (p0 p1 p2 p3), k1 = 5 * (p1 p2 p3 p4) of r^4 */
  V k0 = vzip1q_u32(vzip1q_u32(p0, p2), vzip1q_u32(p1, p3));
  V k1 = X5(vextq_u32(k0, vdupq_laneq_u32(p4, 0), 1));
  V k2 = p4;
  uint32_t t[5][4]; /* the asm below needs all registers */
  vst1q_u32(t[0], p0), vst1q_u32(t[1], p1), vst1q_u32(t[2], p2), vst1q_u32(t[3], p3), vst1q_u32(t[4], p4);
  __asm__ volatile("" : "+m"(t));
  W d0l, d0h, d1l, d1h, d2l, d2h, d3l, d3h, d4l, d4h;
  const W m26 = vdupq_n_u64(MASK);
  n -= 64;
  /* two groups of four: h = h * r^8 + (4 blocks) * r^4 + (4 blocks), with one reduction */
  r = square(r);
  V q0, q1, q2, q3, q4;
  LIMBS(q, r, 0, ALL);
  V q = vzip1q_u32(vzip1q_u32(q0, q2), vzip1q_u32(q1, q3));
  register V a0 __asm__("v0") = k0, a1 __asm__("v1") = k1, a2 __asm__("v2") = q;
  register V a3 __asm__("v3") = X5(vextq_u32(q, vdupq_laneq_u32(q4, 0), 1));
  register V a4 __asm__("v4") = vzip1q_u32(k2, q4);
  register W a5 __asm__("v5") = m26;
  register V b0 __asm__("v6") = h0, b1 __asm__("v7") = h1, b2 __asm__("v8") = h2;
  register V b3 __asm__("v9") = h3, b4 __asm__("v10") = h4;
  m += 64;
  __asm__(POLY_FIRST
          "add %[m], %[m], #64\n"
          "subs %[n], %[n], #256\n"
          "b.lo 2f\n"
          "1:\n" POLY_LOOP
          "add %[m], %[m], #128\n"
          "subs %[n], %[n], #128\n"
          "b.hs 1b\n"
          "2:\n" POLY_LAST
          "add %[n], %[n], #128\n"
          : "+w"(b0), "+w"(b1), "+w"(b2), "+w"(b3), "+w"(b4), [m] "+r"(m), [n] "+r"(n)
          : "w"(a0), "w"(a1), "w"(a2), "w"(a3), "w"(a4), "w"(a5)
          : "v11", "v12", "v13", "v14", "v15", "v16", "v17", "v18", "v19", "v20", "v21", "v22", "v23",
            "v24", "v25", "v26", "v27", "v28", "v29", "v30", "v31", "cc", "memory");
  h0 = b0, h1 = b1, h2 = b2, h3 = b3, h4 = b4;
  if (n > 0) {
    FIRST(h0, h1, h2, h3, h4, k0, k1, k2);
    REDUCE
    b = blocks4(m + 64);
    ABSORB
  }
  p0 = vld1q_u32(t[0]), p1 = vld1q_u32(t[1]), p2 = vld1q_u32(t[2]), p3 = vld1q_u32(t[3]), p4 = vld1q_u32(t[4]);
  V s1 = X5(p1), s2 = X5(p2), s3 = X5(p3), s4 = X5(p4);
  MU(d0, h0, p0); MU(d1, h0, p1); MU(d2, h0, p2); MU(d3, h0, p3); MU(d4, h0, p4);
  ML(d0, h1, s4); ML(d1, h1, p0); ML(d2, h1, p1); ML(d3, h1, p2); ML(d4, h1, p3);
  ML(d0, h2, s3); ML(d1, h2, s4); ML(d2, h2, p0); ML(d3, h2, p1); ML(d4, h2, p2);
  ML(d0, h3, s2); ML(d1, h3, s3); ML(d2, h3, s4); ML(d3, h3, p0); ML(d4, h3, p1);
  ML(d0, h4, s1); ML(d1, h4, s2); ML(d2, h4, s3); ML(d3, h4, s4); ML(d4, h4, p0);
  /* add the four lanes, then carry in general registers */
#define SUM(d) vaddvq_u64(vaddq_u64(d##l, d##h))
  u64 e0 = SUM(d0), e1 = SUM(d1), e2 = SUM(d2), e3 = SUM(d3), e4 = SUM(d4);
  e1 += e0 >> 26, e0 &= MASK;
  e2 += e1 >> 26, e1 &= MASK;
  e3 += e2 >> 26, e2 &= MASK;
  e4 += e3 >> 26, e3 &= MASK;
  e0 += (e4 >> 26) * 5, e4 &= MASK;
  acc o = {e0 + (e1 << 26), (e2 >> 12) + (e3 << 14), e4 >> 24};
  return add(o, e2 << 52, e4 << 40, 0);
}

static inline __attribute__((always_inline)) acc update(acc h, u64 r0, u64 r1, const uint8_t *m, long n) {
  if (n >= WIDE) {
    h = neon(h, r0, r1, m, n & -64);
    m += n & -64, n &= 63;
  }
  for (; n >= 16; n -= 16, m += 16) h = mul(add(h, load(m), load(m + 8), 1), r0, r1);
  if (n > 0) {
    /* the last n bytes and a 1 behind them, collected from the end */
    u64 lo, hi = 0, top = 1, half = n & 8;
    if (half) lo = load(m), m += 8;
#pragma clang loop unroll(disable) vectorize(disable)
    for (long i = (n & 7) - 1; i >= 0; i--) top = top << 8 | m[i];
    if (half) hi = top; else lo = top;
    h = mul(add(h, lo, hi, 0), r0, r1);
  }
  return h;
}
