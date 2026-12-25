#include <stdint.h>

typedef uint64_t u64;
typedef uint64_t __attribute__((aligned(1), may_alias)) word;
typedef uint32_t __attribute__((aligned(1), may_alias)) half;

#define LD(p) (*(const word *)(p))

static const u64 k0 = 0xc3a5c85c97cb3127, k1 = 0xb492b66fbe98f273, k2 = 0x9ae16a3b2f90404f;

static inline __attribute__((always_inline)) u64 ror(u64 x, int n) { return x >> n | x << (64 - n); }
static inline __attribute__((always_inline)) u64 mix(u64 x) { return x ^ x >> 47; }
static inline __attribute__((always_inline)) u64 len16(u64 u, u64 v, u64 mul) {
  u64 a = mix((u ^ v) * mul);
  return mix((v ^ a) * mul) * mul;
}

u64 fingerprint64(const uint8_t *s, long n) {
  if (n <= 16) {
    if (n >= 8) {
      u64 mul = k2 + n * 2, a = LD(s) + k2, b = LD(s + n - 8);
      return len16(ror(b, 37) * mul + a, (ror(a, 25) + b) * mul, mul);
    }
    if (n >= 4) return len16(n + ((u64) * (const half *)s << 3), *(const half *)(s + n - 4), k2 + n * 2);
    if (n <= 0) return k2;
    uint32_t y = s[0] + ((uint32_t)s[n >> 1] << 8), z = n + ((uint32_t)s[n - 1] << 2);
    return mix(y * k2 ^ z * k0) * k2;
  }
  if (n <= 64) {
    u64 mul = k2 + n * 2;
    u64 a = LD(s) * (n <= 32 ? k1 : k2), b = LD(s + 8), c = LD(s + n - 8) * mul, d = LD(s + n - 16) * k2;
    u64 y = ror(a + b, 43) + ror(c, 30) + d;
    u64 z = len16(y, a + ror(b + k2, 18) + c, mul);
    if (n <= 32) return z;
    u64 e = LD(s + 16) * mul, f = LD(s + 24);
    u64 g = (y + LD(s + n - 32)) * mul, h = (z + LD(s + n - 24)) * mul;
    return len16(ror(e + f, 43) + ror(g, 30) + h, e + ror(f + a, 18) + g, mul);
  }
  u64 v0 = 0, v1 = 0, w0 = 0, w1 = 0;
  u64 x = 0x01529cba0ca458ff + LD(s), y = 0x226bb95b4e64b6d4, z = 0x134a747f856d0526;
  const uint8_t *last = s + n - 64;
  long left = n - 64;
#define ROUND(mul, nine)                                   \
  x = ror(x + y + v0 + LD(s + 8), 37) * mul;               \
  y = ror(y + v1 + LD(s + 48), 42) * mul;                  \
  x ^= w1 * nine;                                          \
  y += v0 * nine + LD(s + 40);                             \
  z = ror(z + w0, 33) * mul;                               \
  {                                                        \
    u64 a = v1 * mul + LD(s), b = ror(x + w0 + a + LD(s + 24), 21), c = a; \
    a += LD(s + 8) + LD(s + 16);                           \
    b += ror(a, 44);                                       \
    v0 = a + LD(s + 24), v1 = b + c;                       \
    a = z + w1 + LD(s + 32), b = ror(y + LD(s + 16) + a + LD(s + 56), 21), c = a; \
    a += LD(s + 40) + LD(s + 48);                          \
    b += ror(a, 44);                                       \
    w0 = a + LD(s + 56), w1 = b + c;                       \
    a = x, x = z, z = a;                                   \
  }
  do {
    ROUND(k1, 1)
    s += 64;
  } while ((left -= 64) > 0);
  u64 mul = k1 + ((z & 0xff) << 1);
  s = last;
  w0 += (n - 1) & 63;
  v0 += w0;
  w0 += v0;
  ROUND(mul, 9)
  return len16(len16(v0, w0, mul) + mix(y) * k0 + z, len16(v1, w1, mul) + x, mul);
}
