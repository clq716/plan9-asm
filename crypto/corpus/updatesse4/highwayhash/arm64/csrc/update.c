#include "highway.h"

static const uint8_t zeros[32] = {0};

void update_neon(uint64_t *w, const uint8_t *p, long n) {
  if ((n -= 32) < 0) return;
  LOAD_STATE;
  v10 = vaddq_u64(v10, vreinterpretq_u64_u8(vld1q_u8(p)));
  v11 = vaddq_u64(v11, vreinterpretq_u64_u8(vld1q_u8(p + 16)));
  do {
    ROUND;
    // Add the message of the next block early, zeros after the last block.
    p += 32;
    p = n >= 32 ? p : zeros;
    v10 = vaddq_u64(v10, vreinterpretq_u64_u8(vld1q_u8(p)));
    v11 = vaddq_u64(v11, vreinterpretq_u64_u8(vld1q_u8(p + 16)));
    KEEP(v10);
    KEEP(v11);
    v10 = vaddq_u64(v10, ZIP(v00));
    v11 = vaddq_u64(v11, ZIP(v01));
  } while ((n -= 32) >= 0);
  STORE_STATE;
}
