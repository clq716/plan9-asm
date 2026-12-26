/* Positions of the smallest and largest big-endian 16-byte dictionary value
   among those selected by indexes. The first of several equal values wins. */
#include <stdint.h>

typedef uint64_t u64;
typedef uint32_t u32;
#define FIRST 16
#define SINGLES 32 /* a multiple of 4 */
#define REV __builtin_bswap64

/* positions: smallest | largest << 32; state: 0 all indexes are valid, 1 an
   index was out of range */
typedef struct { u64 positions, state; } result;

typedef struct { u64 h, l, at; } value;

/* x, or y if it is smaller (larger). Assembly, because clang would turn the
   selection into a branch. */
#define SELECT "csel %[xh], %[yh], %[xh], lo\n csel %[xl], %[yl], %[xl], lo\n csel %[xat], %[yat], %[xat], lo"
#define OPERANDS : [xh] "+&r"(x.h), [xl] "+&r"(x.l), [xat] "+&r"(x.at) : [yh] "r"(y.h), [yl] "r"(y.l), [yat] "r"(y.at) : "cc"
static inline value smaller(value x, value y) {
  __asm__("cmp %[yl], %[xl]\n sbcs xzr, %[yh], %[xh]\n" SELECT OPERANDS);
  return x;
}
static inline value larger(value x, value y) {
  __asm__("cmp %[xl], %[yl]\n sbcs xzr, %[xh], %[yh]\n" SELECT OPERANDS);
  return x;
}

/* x, hidden from clang, which would otherwise move the registers of the bounds
   around for every value and not only for a new bound. */
static inline value copy(value x) {
  __asm__ volatile("" : "+r"(x.h), "+r"(x.l), "+r"(x.at));
  return x;
}

/* Branches to the label if y is smaller than x. */
#define IF_SMALLER(x, y, label) __asm__ goto("cmp %[yl], %[xl]\n sbcs xzr, %[yh], %[xh]\n b.lo %l[" #label "]" \
    : : [xl] "r"(x.l), [xh] "r"(x.h), [yl] "r"(y.l), [yh] "r"(y.h) : "cc" : label)
#define STEP(j) { \
    __label__ new_min, new_max; \
    const u32 k = x[j]; \
    if (k >= nd) goto bad; \
    const value v = VALUE(k); \
    IF_SMALLER(min, v, new_min); \
    IF_SMALLER(v, max, new_max); \
    if (0) { \
    new_min: \
      min = copy(v); \
    } \
    if (0) { \
    new_max: \
      max = copy(v); \
    } \
  }

/* ni >= 1 and x[0] is valid. The first values are compared without branches,
   because the bounds still change often. After that a group of four whose upper
   halves lie strictly between the bounds costs a single branch. When a group
   fails that test, it and the next ones are compared one by one with two
   branches for each value. */
result dict_bounds(const u64 *dict, u64 nd, const u32 *x, long ni) {
#define HIGH(k) REV(*(const u64 *)((const char *)dict + ((u64)(k) << 4)))
#define LOW(k) REV(*(const u64 *)((const char *)dict + ((u64)(k) << 4) + 8))
#define VALUE(k) (value){HIGH(k), LOW(k), k}
  value min = VALUE(*x), max = copy(min);
  /* A multiple of four is left after the first ones. */
  const u32 *end = x + ni, *stop = x + (ni <= FIRST ? ni : FIRST - 3 + ((ni - 1) & 3));
#pragma clang loop unroll(disable)
  while (++x != stop) {
    if (*x >= nd) goto bad;
    const value v = VALUE(*x);
    min = smaller(min, v);
    max = larger(max, v);
  }
  long singles = 0;
#pragma clang loop unroll(disable)
  for (; x != end; x += 4) {
    if (singles == 0) {
      const u32 k0 = x[0], k1 = x[1], k2 = x[2], k3 = x[3];
      if ((k0 < nd) & (k1 < nd) & (k2 < nd) & (k3 < nd)) {
        const u64 h0 = HIGH(k0), h1 = HIGH(k1), h2 = HIGH(k2), h3 = HIGH(k3);
        if (__builtin_expect((h0 > min.h) & (h0 < max.h) & (h1 > min.h) & (h1 < max.h) & (h2 > min.h) & (h2 < max.h) & (h3 > min.h) & (h3 < max.h), 1)) continue;
      }
      singles = SINGLES;
    }
    singles -= 4;
    STEP(0) STEP(1) STEP(2) STEP(3)
  }
bad:
  return (result){min.at | max.at << 32, x != end};
}
