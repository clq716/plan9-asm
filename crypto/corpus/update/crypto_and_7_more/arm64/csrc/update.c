#include "poly1305.h"

void poly1305_update(u64 *state, const uint8_t *m, long n) {
  acc h = {state[0], state[1], state[2]};
  h = update(h, state[3], state[4], m, n);
  state[0] = h.h0, state[1] = h.h1, state[2] = h.h2;
}
