#include <arm_neon.h>
#include <arm_neon_sve_bridge.h>
#include <arm_sve.h>
#include <stdint.h>

/* value[k] = first prefix[k] bytes of value[k-1] (zeros before the first) + the
 * next suffix[k] bytes of src. The previous value v stays in a register. The
 * suffix is loaded at src - prefix, which puts it in place without a shift.
 *
 * Groups of eight values of 16 bytes use plain NEON: such a load ends where the
 * suffix ends, and it starts inside src once 16 bytes have been consumed. All
 * other values load and store under a predicate that leaves out the prefix bytes.
 * v holds only the first vector of a value. What a longer value has beyond it is
 * copied from the previous value in dst and from src; only corrupt files need that
 * (and values above 16 bytes if vectors have 16 bytes). */
long decode16(uint8_t *dst, long nd, const uint8_t *src, long ns, const uint32_t *prefix, long np,
              const uint32_t *suffix, long n) {
  uint8_t *d = dst;
  const uint8_t *in = src;
  svuint8_t v = svdup_u8(0);
  uint8x16_t index = {0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15};
  uint32x4_t sixteen = vdupq_n_u32(16);
  const uint8_t *prev = dst; /* the previous value; not kept up to date by the groups of eight, whose 16 bytes are in v */
  long k = 0;
  while (k < n) {
    long stop = k + 1;
    if (in - src >= 16 && k + 8 <= n) {
      uint32x4_t a = vceqq_u32(vaddq_u32(vld1q_u32(prefix + k), vld1q_u32(suffix + k)), sixteen);
      uint32x4_t b = vceqq_u32(vaddq_u32(vld1q_u32(prefix + k + 4), vld1q_u32(suffix + k + 4)), sixteen);
      if (__builtin_expect(vminvq_u32(vandq_u32(a, b)) != 0, 1)) {
        uint8x16_t x = svget_neonq(v);
#pragma clang loop unroll(full)
        for (int i = 0; i < 8; i++) {
          in -= prefix[k + i];
          uint8x16_t keep = vcltq_u8(index, vld1q_dup_u8((const uint8_t *)(prefix + k + i)));
          x = vbslq_u8(keep, x, vld1q_u8(in));
          vst1q_u8(d + 16 * i, x);
          in += 16;
        }
        v = svset_neonq(svundef_u8(), x);
        d += 128;
        k += 8;
        continue;
      }
      stop = k + 8;
    }
#pragma clang loop unroll(disable)
    do {
      long p = prefix[k], s = suffix[k], len = p + s;
      svbool_t pp = svwhilelt_b8(0L, p), pv = svwhilelt_b8(0L, len);
      v = svsel(pp, v, svld1(svbic_z(pv, pv, pp), (const uint8_t *)((uintptr_t)in - p)));
      svst1(pv, d, v);
      if (__builtin_expect(len > (long)svcntb(), 0)) {
#pragma clang loop unroll(disable) vectorize(disable)
        for (long i = svcntb(); i < p; i += svcntb()) {
          pp = svwhilelt_b8(i, p);
          svst1(pp, d + i, svld1(pp, prev + i));
        }
#pragma clang loop unroll(disable) vectorize(disable)
        for (long i = 0; i < s; i += svcntb()) {
          pv = svwhilelt_b8(i, s);
          svst1(pv, d + p + i, svld1(pv, in + i));
        }
      }
      prev = d;
      d += len;
      in += s;
    } while (++k < stop);
  }
  return d - dst;
}
