#include "poly1305.h"

void poly1305_sum(u64 *out, const uint8_t *m, u64 n, const u64 *key) {
  acc h = {0, 0, 0};
  h = update(h, key[0] & 0x0ffffffc0fffffff, key[1] & 0x0ffffffc0ffffffc, m, n);
  /* if h + 5 >= 2^130, h - p is h + 5 without the bits from 130 on */
  acc g = add(h, 5, 0, 0);
  u64 a = g.h2 > 3 ? g.h0 : h.h0, b = g.h2 > 3 ? g.h1 : h.h1;
  g = add((acc){a, b, 0}, key[2], key[3], 0);
  out[0] = g.h0, out[1] = g.h1;
}
