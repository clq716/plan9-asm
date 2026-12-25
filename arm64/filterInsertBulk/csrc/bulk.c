// Split block Bloom filter: sets one bit in each of the eight words of a block.
#include <arm_neon.h>
#include <stdint.h>

typedef uint32_t block[8];

static const uint32_t salt[8] = {0x47b6137b, 0x44974d91, 0x8824ad5b, 0xa2b7289d, 0x705495c7, 0x2df1424b, 0x9efc4947, 0x5c6bfb31};

// Filters of 512 KB and more do not fit into the L2 cache; there the blocks of
// later values are prefetched.
#define LARGE 16384
#define AHEAD 16

// high is the upper half of a*b. As inline assembly, because clang splits the
// 128-bit product into more instructions when it unrolls the loop.
static inline uint64_t high(uint64_t a, uint64_t b) {
	uint64_t r;
	__asm__("umulh %0, %1, %2" : "=r"(r) : "r"(a), "r"(b));
	return r;
}

// find returns block (x>>32)*n >> 32.
static inline uint32_t *find(block *f, long n, uint64_t x) { return f[high(x & 0xffffffff00000000, n)]; }

#define INSERT(b, x)                                                                              \
	{                                                                                             \
		uint32x4_t v = vld1q_dup_u32((const uint32_t *)(x));                                      \
		uint32x4_t m0 = vshlq_u32(one, vreinterpretq_s32_u32(vshrq_n_u32(vmulq_u32(v, s0), 27))); \
		uint32x4_t m1 = vshlq_u32(one, vreinterpretq_s32_u32(vshrq_n_u32(vmulq_u32(v, s1), 27))); \
		uint32x4_t b0 = vld1q_u32(b), b1 = vld1q_u32((b) + 4);                                    \
		vst1q_u32(b, vorrq_u32(b0, m0));                                                          \
		vst1q_u32((b) + 4, vorrq_u32(b1, m1));                                                    \
	}

void insert_bulk(block *f, long n, const uint64_t *x, long xn) {
	uint32x4_t s0 = vld1q_u32(salt), s1 = vld1q_u32(salt + 4), one = vdupq_n_u32(1);
	if (n >= LARGE) {
#pragma clang loop unroll(disable)
		for (; xn > AHEAD; xn--) {
			__builtin_prefetch(f[high(x[AHEAD], n)], 1); // rarely the block behind it
			uint32_t *b = find(f, n, *x);
			INSERT(b, x);
			x++;
		}
	}
#pragma clang loop unroll_count(UNROLL)
	for (; xn > 0; xn--) {
		uint32_t *b = find(f, n, *x);
		INSERT(b, x);
		x++;
	}
}
