#include <arm_neon.h>
#include <arm_sve.h>
#include <stdint.h>

/* Bytes consumed and written. */
struct counts {
  int64_t in, out;
};

static inline __attribute__((always_inline)) void copy32(uint8_t *d, const uint8_t *s) {
  uint8x16_t a = vld1q_u8(s), b = vld1q_u8(s + 16);
  vst1q_u8(d, a);
  vst1q_u8(d + 16, b);
}

/* For each k: skips prefix[k] bytes of src and copies the next suffix[k] to
 * dst. Stops, like the original, at the first suffix above 128 bytes or when
 * fewer than 32 bytes of dst are left, and does nothing if the slices overlap.
 * done receives the number of entries unless it is 0. */
struct counts suffixes_sve(uint8_t *dst, long nd, const uint8_t *src, long ns, const uint32_t *prefix,
                           const uint32_t *suffix, long n, int64_t *done) {
  uint8_t *d = dst, *room = dst + nd - 32;
  const uint8_t *s = src;
  long k = 0;
  const long vl = svcntb();
  if (n <= 0 || nd < 32) return (struct counts){0, 0};
  if ((uintptr_t)dst < (uintptr_t)src + ns && (uintptr_t)src < (uintptr_t)dst + nd) return (struct counts){0, 0};
  do {
    long m = suffix[k];
    if (m > 128) break;
    s += prefix[k];
    if (m <= vl) {
      svbool_t p = svwhilelt_b8(0L, m);
      svst1(p, d, svld1(p, s));
    } else if (__builtin_expect(m < 32, 0)) { /* only with vectors of 16 bytes */
      svbool_t p = svwhilelt_b8(vl, m);
      vst1q_u8(d, vld1q_u8(s));
      svst1_vnum(p, d, 1, svld1_vnum(p, s, 1));
    } else if (m <= 64) {
      copy32(d, s);
      copy32(d + m - 32, s + m - 32);
    } else {
      copy32(d, s);
      copy32(d + 32, s + 32);
      copy32(d + m - 64, s + m - 64);
      copy32(d + m - 32, s + m - 32);
    }
    s += m;
    d += m;
    k++;
  } while (k < n && d <= room);
  *done = k;
  return (struct counts){s - src, d - dst};
}
