/* Wrapping uint32 sums over two byte arrays, NEON for whole blocks and
   predicated SVE for the rest. Select the term with one of
     -DDOT     a[i]*b[i]
     -DL2      (a[i]-b[i])^2
     -DNIBNIB  (a[i]&15)*(b[i]&15) + (a[i]>>4)*(b[i]>>4)
     -DBYTENIB a[i]*(b[i]&15) + a[n+i]*(b[i]>>4)
   Build with -mllvm -enable-misched=0 -mllvm -enable-post-misched=0: the order
   written here ("loads first", low addresses last, so that the pointer updates
   become part of the last LDPs) is 5-15% faster than clang's. UDOT needs two
   cycles from accumulator to accumulator, two or four accumulators suffice. */
#include <arm_neon.h>
#include <arm_neon_sve_bridge.h>
#include <arm_sve.h>
#include <stdint.h>

#define ALL4(S) S(0) S(1) S(2) S(3)
#define ALL8(S) ALL4(S) S(4) S(5) S(6) S(7)
#define LOAD2(v, i, j, p) uint8x16_t v##i = vld1q_u8((p) + 16 * i), v##j = vld1q_u8((p) + 16 * j);
#define ZERO vdupq_n_u32(0)

/* Each version of blocks() handles the first n & -128 or n & -64 bytes. */
#if defined(NIBNIB)
/* Five operations per vector instead of six: with a = al+16*ah, b = bl+16*bh
   the sums p = al*b, q = a*bh and r = al*bh give
     al*bl = p - 16*r   and   ah*bh = (q-r)/16.
   q and r must be exact for the division; a lane grows by at most 4*4*255*15 per
   block, so 64 KB at a time are far below 2^32. */
static inline uint32x4_t blocks(const uint8_t **pa, const uint8_t **pb, long *pn) {
  const uint8_t *a = *pa, *b = *pb;
  long n = *pn;
  uint32x4_t s = ZERO;
  uint8x16_t m = vdupq_n_u8(15);
  do {
    long left = n > 65536 ? n - 65536 : n & 63;
    uint32x4_t p0 = ZERO, p1 = p0, q0 = p0, q1 = p0, r0 = p0, r1 = p0;
    do {
      LOAD2(x, 2, 3, a) LOAD2(y, 2, 3, b) LOAD2(x, 0, 1, a) LOAD2(y, 0, 1, b)
#define L(k) uint8x16_t l##k = vandq_u8(x##k, m);
#define H(k) uint8x16_t h##k = vshrq_n_u8(y##k, 4);
      ALL4(L) ALL4(H)
      p0 = vdotq_u32(p0, l0, y0);
      p1 = vdotq_u32(p1, l1, y1);
      p0 = vdotq_u32(p0, l2, y2);
      p1 = vdotq_u32(p1, l3, y3);
      q0 = vdotq_u32(q0, x0, h0);
      q1 = vdotq_u32(q1, x1, h1);
      q0 = vdotq_u32(q0, x2, h2);
      q1 = vdotq_u32(q1, x3, h3);
      r0 = vdotq_u32(r0, l0, h0);
      r1 = vdotq_u32(r1, l1, h1);
      r0 = vdotq_u32(r0, l2, h2);
      r1 = vdotq_u32(r1, l3, h3);
      a += 64;
      b += 64;
      n -= 64;
      __asm__("" : "+r"(a), "+r"(b)); /* no common index */
    } while (n != left);
    r0 = vaddq_u32(r0, r1);
    s = vaddq_u32(s, vsraq_n_u32(vaddq_u32(p0, p1), vsubq_u32(vaddq_u32(q0, q1), r0), 4));
    s = vmlsq_n_u32(s, r0, 16);
  } while (n >= 64);
  *pa = a, *pb = b, *pn = n;
  return s;
}
#elif defined(BYTENIB)
static inline uint32x4_t blocks(const uint8_t **pa, const uint8_t **pb, const uint8_t **pc, long *pn) {
  const uint8_t *a = *pa, *b = *pb, *c = *pc;
  long n = *pn;
  uint32x4_t s0 = ZERO, s1 = s0, s2 = s0, s3 = s0;
  uint8x16_t m = vdupq_n_u8(15);
  do {
    LOAD2(x, 2, 3, a) LOAD2(y, 2, 3, b) LOAD2(z, 2, 3, c) LOAD2(x, 0, 1, a) LOAD2(y, 0, 1, b) LOAD2(z, 0, 1, c)
#define L(k) uint8x16_t l##k = vandq_u8(y##k, m);
#define H(k) y##k = vshrq_n_u8(y##k, 4);
#define D(k) s##k = vdotq_u32(s##k, x##k, l##k);
#define E(k) s##k = vdotq_u32(s##k, z##k, y##k);
    ALL4(L) ALL4(H) ALL4(D) ALL4(E)
    a += 64;
    b += 64;
    c += 64;
    n -= 64;
    __asm__("" : "+r"(a), "+r"(b), "+r"(c)); /* no common index */
  } while (n >= 64);
  *pa = a, *pb = b, *pc = c, *pn = n;
  return vaddq_u32(vaddq_u32(s0, s1), vaddq_u32(s2, s3));
}
#else
static inline uint32x4_t blocks(const uint8_t **pa, const uint8_t **pb, long *pn) {
  const uint8_t *a = *pa, *b = *pb;
  long n = *pn;
  uint32x4_t s0 = ZERO, s1 = s0, s2 = s0, s3 = s0;
  do {
#ifdef L2
    LOAD2(x, 6, 7, a) LOAD2(y, 6, 7, b) LOAD2(x, 4, 5, a) LOAD2(y, 4, 5, b)
    LOAD2(x, 2, 3, a) LOAD2(y, 2, 3, b) LOAD2(x, 0, 1, a) LOAD2(y, 0, 1, b)
#define A(k) x##k = y##k = vabdq_u8(x##k, y##k);
#define D(i, k) s##i = vdotq_u32(s##i, x##k, y##k);
    ALL8(A) D(0, 0) D(1, 1) D(2, 2) D(3, 3) D(0, 4) D(1, 5) D(2, 6) D(3, 7)
#else
#define T(s, t, i, j) LOAD2(x, i, j, a) LOAD2(y, i, j, b) s = vdotq_u32(s, x##i, y##i), t = vdotq_u32(t, x##j, y##j);
    T(s0, s1, 6, 7) T(s2, s3, 4, 5) T(s0, s1, 2, 3) T(s2, s3, 0, 1)
#endif
    a += 128;
    b += 128;
    n -= 128;
    __asm__("" : "+r"(a), "+r"(b)); /* no common index */
  } while (n >= 128);
  *pa = a, *pb = b, *pn = n;
  return vaddq_u32(vaddq_u32(s0, s1), vaddq_u32(s2, s3));
}
#endif

uint32_t bytesum(const uint8_t *a, const uint8_t *b, long n) {
  svuint32_t s = svdup_u32(0);
#ifdef BYTENIB
  const uint8_t *c = a + n;
#endif
  if (n >= 128) {
#ifdef BYTENIB
    uint32x4_t head = blocks(&a, &b, &c, &n);
#else
    uint32x4_t head = blocks(&a, &b, &n);
#endif
    if (n == 0) return vaddvq_u32(head);
    /* the lanes above are 0, because a NEON instruction wrote the register last */
    s = svset_neonq(svundef_u32(), head);
  }
  svbool_t t = svptrue_b8();
#if defined(NIBNIB) || defined(BYTENIB)
  svuint8_t f = svdup_u8(15);
  __asm__("" : "+w"(f)); /* AND with a register does not overwrite its source */
#endif
  long i = 0;
  svbool_t p = svwhilelt_b8(i, n);
  while (svptest_first(t, p)) { /* inactive bytes are loaded as 0 */
    svuint8_t x = svld1(p, a + i), y = svld1(p, b + i);
#if defined(DOT)
    s = svdot(s, x, y);
#elif defined(L2)
    x = svabd_m(p, x, y);
    s = svdot(s, x, x);
#elif defined(NIBNIB)
    s = svdot(s, svand_x(t, x, f), svand_x(t, y, f));
    s = svdot(s, svlsr_x(t, x, 4), svlsr_x(t, y, 4));
#else
    s = svdot(s, x, svand_x(t, y, f));
    s = svdot(s, svld1(p, c + i), svlsr_x(t, y, 4));
#endif
    i += svcntb();
    p = svwhilelt_b8(i, n);
  }
  return (uint32_t)svaddv(t, s);
}
