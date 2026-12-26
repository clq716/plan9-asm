#include <arm_sve.h>
#include <stdint.h>

typedef uint64_t __attribute__((aligned(1), may_alias)) U;

/* bit b of d[j] = bit 0 of the byte at s + (8*j+b)*off, for j < len/8. */
void gather_bits(uint8_t *restrict d, long dn, const uint8_t *restrict s, long len, unsigned long off) {
  long n = len >> 3;
  if (off == 1) { /* contiguous bytes */
    long w = svcntd();
    svbool_t t = svptrue_b8();
    while (n >= w) {
      *(svbool_t *)d = svcmpne(t, svlsl_x(t, svld1(t, s), 7), 0); /* STR of the predicate */
      s += svcntb(), d += w;
      n -= w;
    }
#pragma clang loop unroll(disable)
    while (n > 0) {
      *d++ = (*(const U *)s & 0x0101010101010101) * 0x0102040810204080 >> 56;
      s += 8;
      n--;
    }
    return;
  }
  /* Four pointers instead of one: a single one, advanced after each load, allows only one load per cycle. */
  const uint8_t *q = s + 2 * off, *e = s + 4 * off, *h = s + 6 * off;
  __asm__("" : "+r"(q), "+r"(e), "+r"(h));
#pragma clang loop unroll(disable)
  while (n > 0) {
    uint32_t a = s[0], b = s[off], c = q[0], f = q[off], g = e[0], i = e[off], j = h[0], k = h[off];
    s += 8 * off, q += 8 * off, e += 8 * off, h += 8 * off;
#define BFI(x, y, n, w) __asm__("bfi %w0, %w1, #" #n ", #" #w : "+r"(x) : "r"(y))
    BFI(a, b, 1, 1); BFI(c, f, 1, 1); BFI(g, i, 1, 1); BFI(j, k, 1, 1);
    BFI(a, c, 2, 2); BFI(g, j, 2, 2); BFI(a, g, 4, 4);
    *d++ = a;
    n--;
  }
}
