/* Drops every item equal to its predecessor; 8-byte items. Every item is
 * written; an item equal to its predecessor is written over it, which changes
 * nothing. No store passes the read position, so dst == src works.
 * One item per cycle; NEON and SVE versions with a movemask or COMPACT were
 * slower. */
#include <stdint.h>

/* k: index of the last item kept */
#define ITEM(before, v)                                                       \
  __asm__("cmp %1, %2\n cinc %0, %0, ne\n str %2, [%3, %0, lsl #3]" : "+r"(k) \
          : "r"(before), "r"(v), "r"(d) : "cc", "memory")

long dedupe(uint8_t *dst, long dlen, const uint8_t *src, long n) {
  if (n == 0) return 0;
  const uint64_t *s = (const uint64_t *)src;
  uint64_t *d = (uint64_t *)dst;
  long k = 0;
  uint64_t last = s[0];
#pragma clang loop unroll(disable)
  while (n >= 32) {
    uint64_t a = s[0], b = s[1], c = s[2], e = s[3];
    ITEM(last, a);
    ITEM(a, b);
    ITEM(b, c);
    ITEM(c, e);
    last = e;
    s += 4;
    n -= 32;
    if (n == 0) return (k + 1) * 8;
  }
#pragma clang loop unroll(disable)
  do {
    uint64_t a = *s++;
    ITEM(last, a);
    last = a;
    n -= 8;
  } while (n);
  return (k + 1) * 8;
}
