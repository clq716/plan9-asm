/* Position of the largest (or, with -DMIN, smallest) big-endian 16-byte value.
   The first of several equal values wins. */
#include <stdint.h>

typedef uint64_t u64;
#define FIRST 16
#define SINGLES 128 /* a multiple of 4 */
#define REV __builtin_bswap64

/* The first operands of cmp and of sbcs: the carry is clear if y is better. */
#ifdef MIN
#define WORSE(a, b) ((a) > (b))
#define COMPARE "cmp %[yl], %[xl]\n sbcs xzr, %[yh], %[xh]\n "
#else
#define WORSE(a, b) ((a) < (b))
#define COMPARE "cmp %[xl], %[yl]\n sbcs xzr, %[xh], %[yh]\n "
#endif

typedef struct { u64 h, l; const u64 *at; } value;
#define HIGH(k) REV(x[2 * (k)])
#define LOW(k) REV(x[2 * (k) + 1])
#define VALUE(k) (value){HIGH(k), LOW(k), x + 2 * (k)}

/* The better of two values, x if they are equal. Assembly, because clang would
   turn the selection into a branch. */
static inline value better(value x, value y) {
  __asm__(COMPARE "csel %[xh], %[yh], %[xh], lo\n csel %[xl], %[yl], %[xl], lo\n csel %[xat], %[yat], %[xat], lo"
          : [xh] "+&r"(x.h), [xl] "+&r"(x.l), [xat] "+&r"(x.at) : [yh] "r"(y.h), [yl] "r"(y.l), [yat] "r"(y.at) : "cc");
  return x;
}

/* best = better(best, value k), with a branch */
#define SINGLE(k) { \
    const value y = VALUE(k); \
    __asm__ goto(COMPARE "b.lo %l[change" #k "]" \
                 : : [xl] "r"(best.l), [xh] "r"(best.h), [yl] "r"(y.l), [yh] "r"(y.h) : "cc" : change##k); \
    if (0) { \
    change##k: \
      best = y; \
    } \
  }

/* n >= 1. The first values are compared in pairs without branches, because the
   best value still changes often. After that a group of four whose upper halves
   are all worse than the best one costs a single branch. When that test has
   failed too often, the next values are compared one by one with a branch each. */
long best128(const u64 *a, long n) {
  const u64 *x = a;
  value best = VALUE(0);
  /* An odd number of values is left for the pairs, then a multiple of four. */
  x += 2;
  if (!(n & 1)) {
    best = better(best, VALUE(0));
    x += 2;
  }
  const u64 *stop = a + 2 * (n <= FIRST ? n : FIRST - 3 + ((n - 1) & 3));
  n = (a + 2 * n - stop) / 2;
#pragma clang loop unroll(disable)
  for (; x != stop; x += 4) best = better(best, better(VALUE(0), VALUE(1)));
  long slow = 4;
#pragma clang loop unroll(disable)
  while (n > 0) {
    const u64 h0 = HIGH(0), h1 = HIGH(1), h2 = HIGH(2), h3 = HIGH(3), hi = best.h;
    n -= 4;
    if (__builtin_expect(WORSE(h0, hi) & WORSE(h1, hi) & WORSE(h2, hi) & WORSE(h3, hi), 1)) {
      x += 8;
      continue;
    }
    const value v = better((value){h0, LOW(0), x}, (value){h1, LOW(1), x + 2});
    const value w = better((value){h2, LOW(2), x + 4}, (value){h3, LOW(3), x + 6});
    best = better(best, better(v, w));
    x += 8;
    if (--slow != 0) continue;
    slow = 2;
    long m = n < SINGLES ? n : SINGLES;
    n -= m;
#pragma clang loop unroll(disable)
    for (; m != 0; m -= 4, x += 8) {
      SINGLE(0) SINGLE(1) SINGLE(2) SINGLE(3)
    }
  }
  return (u64)((const char *)best.at - (const char *)a) >> 4;
}
