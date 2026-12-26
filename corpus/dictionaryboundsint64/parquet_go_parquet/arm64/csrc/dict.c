/* Minimum and maximum of dict[x[i]]. The macros give the element type T, its
   intrinsic suffix E (f64, s32, ...), its width BITS, the NEON type V, the bounds
   MINV and MAXV of the type, FLOAT, and MIX if half of the values are compared in
   general registers: NEON has no 64-bit minimum, and the two kinds of
   instructions do not compete. The result {1, 0} reports a bad index. */
#include <arm_neon.h>

#define CAT_(a, b) a##b
#define CAT(a, b) CAT_(a, b)
#define OP(op, x, y) CAT(CAT(v, op), CAT(q_, E))(x, y)
#define INLINE static inline __attribute__((always_inline))

typedef struct { T min, max; } pair;

/* dict[i] in the low lane, the other lanes are zero. In C, clang would load into
   the higher lanes with LD1, which needs an extra addition for the address. */
INLINE V entry(const T *dict, unsigned i) {
  V v;
#if BITS == 32
  __asm__("ldr %s0, [%1, %w2, uxtw #2]" : "=w"(v) : "r"(dict), "r"(i));
#else
  __asm__("ldr %d0, [%1, %w2, uxtw #3]" : "=w"(v) : "r"(dict), "r"(i));
#endif
  return v;
}

/* The smaller and the larger of a and b in every lane; a, if one is a NaN. */
#if defined FLOAT || BITS == 64
INLINE V select(V a, V b, uint8x16_t m) {
  __asm__("bit %0.16b, %1.16b, %2.16b" : "+w"(a) : "w"(b), "w"(m));
  return a;
}
#define LOW(a, b) select(a, b, (uint8x16_t)OP(cgt, a, b))
#define HIGH(a, b) select(a, b, (uint8x16_t)OP(cgt, b, a))
#else
#define LOW(a, b) OP(min, a, b)
#define HIGH(a, b) OP(max, a, b)
#endif

INLINE void update(V *lo, V *hi, V v) {
  *lo = LOW(*lo, v);
  *hi = HIGH(*hi, v);
}

/* Four indexes a, b, c, d from x. In C, clang would take them out of the vector
   register used for the check, which is slower. */
#define INDEXES \
  unsigned a, b, c, d; \
  __asm__("ldp %w0, %w1, [%2]" : "=r"(a), "=r"(b) : "r"(x)); \
  __asm__("ldp %w0, %w1, [%2, #8]" : "=r"(c), "=r"(d) : "r"(x));

INLINE void four(const T *dict, const unsigned *x, V *lo, V *hi) {
  INDEXES
  V v = OP(zip1, entry(dict, a), entry(dict, b));
  V w = OP(zip1, entry(dict, c), entry(dict, d));
#if BITS == 32
  update(lo, hi, (V)vzip1q_u64((uint64x2_t)v, (uint64x2_t)w));
#else
  update(lo, hi, v);
  update(lo, hi, w);
#endif
}

INLINE void one(T *lo, T *hi, T v) {
  *lo = v < *lo ? v : *lo;
  *hi = v > *hi ? v : *hi;
}

INLINE void four_scalar(const T *dict, const unsigned *x, T *lo, T *hi) {
  INDEXES
  T e = dict[a], f = dict[b], g = dict[c], k = dict[d];
  one(lo, hi, e);
  one(lo, hi, f);
  one(lo, hi, g);
  one(lo, hi, k);
}

pair dict_bounds(const T *dict, unsigned long len, const unsigned *x, long n) {
  const pair bad = {1, 0};
  const unsigned *start = x;
  T l = MAXV, h = MINV;
#ifdef FLOAT
  /* If clang knows the infinities, it uses FMINNM and FMAXNM for the first value,
     which turn a signalling NaN into the result. */
  __asm__("" : "+w"(l), "+w"(h));
#endif
  if (n < 4) {
    if (n <= 0) return (pair){0, 0};
    do {
      if (*x >= len) return bad;
      one(&l, &h, dict[*x]);
      x++;
    } while (--n);
    goto done;
  }
  V lo0 = CAT(vdupq_n_, E)(MAXV), hi0 = CAT(vdupq_n_, E)(MINV);
  V lo1 = lo0, hi1 = hi0;
#ifdef MIX
  T l2 = l, h2 = h;
#define HALF(r, s) four_scalar(dict, r, &l, &h); four_scalar(dict, s, &l2, &h2);
#else
  V lo2 = lo0, lo3 = lo0, hi2 = hi0, hi3 = hi0;
#define HALF(r, s) four(dict, r, &lo2, &hi2); four(dict, s, &lo3, &hi3);
#endif
/* 16 indexes at p, q, r and s, all checked before the first use */
#define BLOCK(p, q, r, s) { \
  uint32x4_t m = vmaxq_u32(vmaxq_u32(vld1q_u32(p), vld1q_u32(q)), vmaxq_u32(vld1q_u32(r), vld1q_u32(s))); \
  if (vmaxvq_u32(m) >= len) return bad; \
  four(dict, p, &lo0, &hi0); \
  four(dict, q, &lo1, &hi1); \
  HALF(r, s) }
  /* The last block ends with the last index and may overlap the one before it.
     With fewer than 16 indexes its four parts overlap each other. */
  const unsigned *s = x + n - 4, *r = s - (n & 8) / 2, *p = x, *q = x + (n & 8) / 2;
  if (n >= 16) {
    do {
      BLOCK(x, x + 4, x + 8, x + 12)
      x += 16;
      n -= 16;
    } while (n >= 16);
    if (n == 0) goto reduce;
    p = s - 12;
    q = s - 8;
    r = s - 4;
  }
  BLOCK(p, q, r, s)
reduce:
  lo0 = LOW(lo0, lo1);
  hi0 = HIGH(hi0, hi1);
#ifdef MIX
  l = l2 < l ? l2 : l;
  h = h2 > h ? h2 : h;
#else
  lo0 = LOW(lo0, LOW(lo2, lo3));
  hi0 = HIGH(hi0, HIGH(hi2, hi3));
#endif
#if BITS == 32
  l = CAT(vminvq_, E)(lo0);
  h = CAT(vmaxvq_, E)(hi0);
#elif defined FLOAT
  l = vminvq_f64(lo0);
  h = vmaxvq_f64(hi0);
#else
  l = lo0[0] < l ? lo0[0] : l;
  l = lo0[1] < l ? lo0[1] : l;
  h = hi0[0] > h ? hi0[0] : h;
  h = hi0[1] > h ? hi0[1] : h;
#endif
done:
#ifdef FLOAT
  if (l > h) l = h = dict[*start]; /* only NaN */
#endif
  return (pair){l, h};
}
