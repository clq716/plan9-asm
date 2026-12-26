//go:build amd64

#include "textflag.h"

// Hand-written kernels. The AVX-VNNI VPDPBUSD instructions are BYTE-encoded
// (no VEX mnemonic in the Go assembler); the encoding formula is documented
// with the "Two encodings" note below.
//
// VPDPBUSD (VNNI) kernels for uint8 dot product and squared L2 distance -
// the x86 counterpart of the arm64 UDOT kernels in
// dot_byte_udot_arm64.s. One
// VPDPBUSD replaces the whole widen+VPMADDWD+VPADDD sequence of the AVX2
// kernels: it multiplies 4-byte groups (unsigned x signed) and accumulates
// into int32 lanes without saturation.
//
// VPDPBUSD wants u8 x s8, but both inputs here are u8. The standard
// correction is exact: for any byte b, (b XOR 0x80) reinterpreted as s8
// equals b-128. The correction term is produced by a second VPDPBUSD
// against the 0x80 constant itself (0x80 as s8 is -128), not by
// VPSADBW+VPADDQ - the dot-product ports are the loop's ceiling and the
// second VPDPBUSD keeps the byte-sum on the same 1-uop budget while its
// int32 lanes fold into the same reduce:
//
//	VPDPBUSD(a, b^0x80) -> acc:  sum a[i]*(b[i]-128)
//	VPDPBUSD(a, 0x80)   -> corr: -128*sum a[i]
//	dot = acc - corr             (per-lane VPSUBD, one int32 reduce)
//
//	l2, on d = |a-b| via VPMAXUB/VPMINUB/VPSUBB:
//	VPDPBUSD(d, d^0x80) -> acc, VPDPBUSD(d, 0x80) -> corr, l2 = acc - corr
//
// All accumulation wraps mod 2^32 exactly like the pure Go fallbacks (the
// decomposition is an identity over the integers, and every add/sub here
// wraps), so results are identical for every input, including saturated
// ones.
//
// Tails: the 512-bit kernels have no scalar loop - the final 1..63 bytes
// use a BZHI-built K-mask with zeroing loads. Masked-off lanes contribute
// exactly 0 to both accumulators: a=0 zeroes the acc term (0 * anything)
// and the corr term (-128*0), and for l2, a=b=0 gives d=0. The AVX-VNNI
// kernels step down 32/16/8 bytes (XMM VPDPBUSD, then MOVQ-loaded XMM,
// where the zeroed upper halves contribute 0 the same way) before a
// <=7-byte scalar loop; the YMM accumulators are folded to XMM before the
// sub-16-byte steps because a VEX-128 write zeroes bits 255:128 of its
// destination.
//
// Future tier: AVX-VNNI-INT8's VPDPBUUD is u8 x u8 natively (no XOR, no
// correction accumulator - true UDOT parity). Not emitted here because no
// current AVX-512 server core has it (Sierra Forest / Arrow Lake / Lunar
// Lake only; the EVEX form needs AVX10.2) - gate on
// cpu.X86.HasAVXVNNIInt8 when such hardware matters.
//
// Two encodings of the same structure:
//   - ...VNNI512Asm: ZMM, native mnemonics. Needs AVX512F+BW+VNNI
//     (Cascade Lake+, Zen 4+); BZHI is BMI2, universal on those.
//   - ...AVXVNNIAsm: YMM with the VEX-encoded VPDPBUSD of AVX-VNNI
//     (Alder Lake+ client CPUs without AVX-512). The Go assembler only
//     emits the EVEX form (which would fault without AVX512VL), so the
//     instruction is BYTE-encoded as VEX.66.0F38.W0 50 /r, emitted below
//     as LONG $le32(0xC4, b1, b2, 0x50); BYTE $modrm with
//
//	VPDPBUSD src2, src1, dst (Go operand order):
//	b1    = 0xE2, minus 0x80 if dst >= 8, minus 0x20 if src2 >= 8
//	b2    = (^src1 & 15) << 3, plus 0x05 for YMM or 0x01 for XMM
//	modrm = 0xC0 | (dst & 7) << 3 | (src2 & 7)

// func dotByteVNNI512Asm(a, b *byte, n int) uint32
TEXT ·dotByteVNNI512Asm(SB), NOSPLIT, $0-28
    MOVQ a+0(FP), SI
    MOVQ b+8(FP), DI
    MOVQ n+16(FP), DX
    VPXORD Z0, Z0, Z0          // dot accumulators, 4 chains
    VPXORD Z1, Z1, Z1
    VPXORD Z2, Z2, Z2
    VPXORD Z3, Z3, Z3
    VPXORD Z20, Z20, Z20       // correction accumulators (-128*sum a)
    VPXORD Z21, Z21, Z21
    VPXORD Z22, Z22, Z22
    VPXORD Z23, Z23, Z23
    MOVQ $0x8080808080808080, AX
    VPBROADCASTQ AX, Z4        // 0x80: XOR maps u8 to s8; as s8 it is -128
    MOVQ DX, CX
    SHRQ $8, CX
    JZ dv512_tail128

dv512_loop256:
    VMOVDQU64 (SI), Z6         // a[0:64]
    VMOVDQU64 64(SI), Z7       // a[64:128]
    VMOVDQU64 128(SI), Z8      // a[128:192]
    VMOVDQU64 192(SI), Z9      // a[192:256]
    VMOVDQU64 (DI), Z10        // b[0:64]
    VMOVDQU64 64(DI), Z11      // b[64:128]
    VMOVDQU64 128(DI), Z12     // b[128:192]
    VMOVDQU64 192(DI), Z13     // b[192:256]
    VPXORD Z4, Z10, Z10        // b-128 as s8
    VPXORD Z4, Z11, Z11
    VPXORD Z4, Z12, Z12
    VPXORD Z4, Z13, Z13
    VPDPBUSD Z10, Z6, Z0       // += a * (b-128)
    VPDPBUSD Z11, Z7, Z1
    VPDPBUSD Z12, Z8, Z2
    VPDPBUSD Z13, Z9, Z3
    VPDPBUSD Z4, Z6, Z20       // += a * -128
    VPDPBUSD Z4, Z7, Z21
    VPDPBUSD Z4, Z8, Z22
    VPDPBUSD Z4, Z9, Z23
    ADDQ $256, SI
    ADDQ $256, DI
    DECQ CX
    JNZ dv512_loop256

dv512_tail128:
    TESTQ $128, DX
    JZ dv512_tail64
    VMOVDQU64 (SI), Z6
    VMOVDQU64 64(SI), Z7
    VMOVDQU64 (DI), Z10
    VMOVDQU64 64(DI), Z11
    VPXORD Z4, Z10, Z10
    VPXORD Z4, Z11, Z11
    VPDPBUSD Z10, Z6, Z0
    VPDPBUSD Z11, Z7, Z1
    VPDPBUSD Z4, Z6, Z20
    VPDPBUSD Z4, Z7, Z21
    ADDQ $128, SI
    ADDQ $128, DI

dv512_tail64:
    TESTQ $64, DX
    JZ dv512_tail_mask
    VMOVDQU64 (SI), Z6
    VMOVDQU64 (DI), Z10
    VPXORD Z4, Z10, Z10
    VPDPBUSD Z10, Z6, Z2
    VPDPBUSD Z4, Z6, Z22
    ADDQ $64, SI
    ADDQ $64, DI

dv512_tail_mask:
    MOVQ DX, CX
    ANDQ $63, CX
    JZ dv512_reduce
    MOVQ $-1, AX
    BZHIQ CX, AX, AX           // low CX bits set
    KMOVQ AX, K1
    VMOVDQU8.Z (SI), K1, Z6    // masked-off bytes load as 0
    VMOVDQU8.Z (DI), K1, Z10
    VPXORD Z4, Z10, Z10
    VPDPBUSD Z10, Z6, Z3       // masked lanes: 0 * -128 = 0
    VPDPBUSD Z4, Z6, Z23

dv512_reduce:
    VPADDD Z1, Z0, Z0
    VPADDD Z3, Z2, Z2
    VPADDD Z2, Z0, Z0
    VPADDD Z21, Z20, Z20
    VPADDD Z23, Z22, Z22
    VPADDD Z22, Z20, Z20
    VPSUBD Z20, Z0, Z0         // dot = acc - corr, per int32 lane
    VEXTRACTI64X4 $1, Z0, Y1
    VPADDD Y1, Y0, Y0
    VEXTRACTI128 $1, Y0, X1
    VPADDD X1, X0, X0
    VPSHUFD $0x4E, X0, X1
    VPADDD X1, X0, X0
    VPSHUFD $0xB1, X0, X1
    VPADDD X1, X0, X0
    VMOVD X0, AX
    VZEROUPPER
    MOVL AX, ret+24(FP)
    RET
