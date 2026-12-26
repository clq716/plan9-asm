#include <stdint.h>

typedef uint32_t u32;
typedef uint32_t __attribute__((aligned(1), may_alias)) word;

#define INL static inline __attribute__((always_inline))
#define LD(p) (*(const word *)(p))
#define KEEP(x) __asm__("" : "+r"(x)) // keeps clang from regrouping additions

static const u32 c1 = 0xcc9e2d51, c2 = 0x1b873593, c3 = 0xe6546b64;

INL u32 ror(u32 x, int n) { return x >> n | x << (32 - n); }
INL u32 pre(u32 a) { return ror(a * c1, 17) * c2; } // the part of mur that only depends on the data
INL u32 mur(u32 a, u32 h) { return ror(h ^ pre(a), 19) * 5 + c3; }
INL u32 fmix(u32 h) {
  h = (h ^ h >> 16) * 0x85ebca6b;
  h = (h ^ h >> 13) * 0xc2b2ae35;
  return h ^ h >> 16;
}

// One 20-byte step of the main loop:
//   h = mur(d, h + a) + e;  g = mur(c, g + b) + a;
//   f = mur(b + e * c1, f + c) + d + g;  g += f;
// The limit is the number of integer operations (29) and the chain from g over f
// back to g (six cycles). Therefore g and f are both computed from
// v = 5f + c3 + d and the new g instead of one after the other.
#define STEP(p)                                                               \
  {                                                                           \
    u32 a = LD(p), b = LD(p + 4), c = LD(p + 8), d = LD(p + 12), e = LD(p + 16); \
    h = ror((h + a) ^ pre(d), 19);                                            \
    g = ror((g + b) ^ pre(c), 19);                                            \
    f = ror((f + c) ^ pre(b + e * c1), 19);                                   \
    h = h * five + c3;                                                        \
    KEEP(h);                                                                  \
    h += e;                                                                   \
    f += f << 2;                                                              \
    g += g << 2;                                                              \
    KEEP(f);                                                                  \
    KEEP(g);                                                                  \
    u32 u = a + c3, v = d + c3;                                               \
    KEEP(u);                                                                  \
    KEEP(v);                                                                  \
    g += u;                                                                   \
    v += f;                                                                   \
    KEEP(g);                                                                  \
    KEEP(v);                                                                  \
    f = v + g;                                                                \
    g = v + (g << 1);                                                         \
    KEEP(f);                                                                  \
    KEEP(g);                                                                  \
  }

u32 fingerprint32(const uint8_t *s, long n) {
  u32 len = n;
  if (n <= 4) {
    u32 b = 0, c = 9;
    for (long i = 0; i < n; i++) {
      b = b * c1 + (u32)(int8_t)s[i];
      c ^= b;
      KEEP(b);
    }
    return fmix(mur(b, mur(len, c)));
  }
  if (n <= 12) {
    u32 a = len + LD(s), b = len * 5 + LD(s + n - 4), c = 9 + LD(s + (n >> 1 & 4));
    return fmix(mur(c, mur(b, mur(a, len * 5))));
  }
  if (n <= 24) {
    u32 a = LD(s + (n >> 1) - 4), b = LD(s + 4), c = LD(s + n - 8);
    u32 d = LD(s + (n >> 1)), e = LD(s), f = LD(s + n - 4);
    u32 h = d * c1 + len;
    a = ror(a, 12) + f;
    h = mur(c, h) + a;
    a = ror(a, 3) + c;
    h = mur(e, h) + a;
    a = ror(a + f, 12) + d;
    return fmix(mur(b, h) + a);
  }
  u32 h = len, g = c1 * len, f = g;
  h = mur(LD(s + n - 16), mur(LD(s + n - 4), h));
  g = mur(LD(s + n - 12), mur(LD(s + n - 8), g));
  f = ror(f + pre(LD(s + n - 20)), 19) + 113;
  u32 five = 5;
  KEEP(five); // h * five + c3 stays one MADD
  long left = n - 80;
  while (left > 0) {
    STEP(s)
    STEP(s + 20)
    STEP(s + 40)
    STEP(s + 60)
    s += 80;
    left -= 80;
  }
  left += 60;
  while (left > 0) {
    STEP(s)
    s += 20;
    left -= 20;
  }
  g = ror(ror(g, 11) * c1, 17) * c1;
  f = ror(ror(f, 11) * c1, 17) * c1;
  h = ror(h + g, 19) * 5 + c3;
  h = ror(h, 17) * c1;
  h = ror(h + f, 19) * 5 + c3;
  return ror(h, 17) * c1;
}
