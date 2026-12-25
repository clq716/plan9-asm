#!/usr/bin/env python3
"""ChaCha20: python3 csrc/gen.py > blocksNEON_arm64.s

With the argument "whole" the function takes pointers and a number of blocks, and
the constants come from words 0-3 of the state. Without it the function takes
slices of any length and has the constants built in.

A vector holds one state word of four blocks. The rounds of four blocks are one
long chain of dependent instructions that leaves the CPU idle half of the time,
so the main loop runs two groups of four blocks (values 0-15 and 16-31) and a
ninth block in general registers, all interleaved. Short inputs use one group and
a fifth block, or only general registers. The order of the instructions is chosen here;
vec.py finds the registers and stores the values that do not fit."""
import sys

import vec

WHOLE = "whole" in sys.argv
QR = [(0, 4, 8, 12), (1, 5, 9, 13), (2, 6, 10, 14), (3, 7, 11, 15)]
DIAG = [(0, 5, 10, 15), (1, 6, 11, 12), (2, 7, 8, 13), (3, 4, 9, 14)]
CTR, ROT8 = 32, 36                  # stack slots; 0-31 belong to the state words
BUF, SLOT = 16, 16 + 9 * 64         # offsets in the stack frame
FRAME = SLOT + 16 * 37 + 8
R = [f"R{i}" for i in (8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24)]


SIGMA = "MOVD R0, {0}" if WHOLE else "MOVD $sigma<>(SB), {0}"


def off(slot):
    return f"{SLOT + 16 * slot}(RSP)"


class Kernel:
    """Four or eight blocks in vectors and one more in general registers."""

    def __init__(self, groups):
        self.groups, self.g = groups, vec.Values()
        x = [self.g.new(i) for i in range(16 * groups)]
        rot8 = self.g.new(ROT8)
        self.start = x + [rot8]
        x = list(x)
        for quads in (QR, DIAG):
            quads = [tuple(i + 16 * k for i in q) for k in range(groups) for q in quads]
            for p in range(4):
                self.quarter(x, p, quads, rot8)
        self.loop, self.regs = vec.loop(self.g, self.start, x + [rot8], off, clean=[rot8])

    def quarter(self, x, p, quads, rot8):
        g = self.g
        i, j, k = ((0, 1, 3), (2, 3, 1))[p % 2]     # a += b, d ^= a; or c += d, b ^= c
        for q in quads:
            x[q[i]] = g.add(x[q[i]], x[q[j]], slot=q[i])
        for q in quads:
            x[q[k]] = g.eor(x[q[k]], x[q[i]], slot=q[k])
        for q in quads:
            v, s = x[q[k]], q[k]
            if p == 0:
                x[s] = g.op("VREV32 V{1}.H8, V{0}.H8", v, slot=s)
            elif p == 2:
                x[s] = g.op("VTBL V{2}.B16, [V{1}.B16], V{0}.B16", v, rot8, slot=s)
            else:
                x[s] = g.rol(v, 12 if p == 1 else 7, slot=s)

    def prologue(self):
        regs, start = self.regs, self.start
        out = ["MOVD $counter<>(SB), R26", "VDUP R5, V0.D2"]
        out += [f"FLDPQ {32*i}(R26), (F{2*i+1}, F{2*i+2})" for i in range(self.groups)]
        out += [f"VADD V{i}.D2, V0.D2, V{i}.D2" for i in range(1, 1 + 2 * self.groups)]
        home = {}       # words 12 and 13 of the groups
        for k, (v, i, z) in enumerate(((12, 1, 1), (13, 1, 2), (28, 3, 1), (29, 3, 2))[:2 * self.groups]):
            out += [f"VUZP{z} V{i+1}.S4, V{i}.S4, V{5+k}.S4", f"FMOVQ F{5+k}, {off(CTR + k)}"]
            if start[v] not in regs:
                out.append(f"FMOVQ F{5+k}, {off(v)}")
            home[v] = CTR + k
        spare = next(regs[start[v]] for v in home if start[v] in regs)
        if start[-1] not in regs or any(off(ROT8) in l for l in self.loop):
            out += ["MOVD $rot8<>(SB), R26", "FMOVQ (R26), F0", f"FMOVQ F0, {off(ROT8)}"]
        out.append(SIGMA.format("R26"))
        for w in range(16):
            if w == 4 and not WHOLE:
                out.append("ADD $16, R0, R26")
            if w in home:
                continue
            if w == 14:
                out.append("ADD $8, R26")
            vs = [w + 16 * k for k in range(self.groups)]
            r = [regs.get(start[v]) for v in vs]
            d = next((q for q in r if q is not None), spare)
            out.append(f"VLD1R.P 4(R26), [V{d}.S4]")
            for v, q in zip(vs, r):
                if q is None:
                    out.append(f"FMOVQ F{d}, {off(v)}")
                elif q != d:
                    out.append(f"VMOV V{d}.B16, V{q}.B16")
        out += [f"FMOVQ {off(k)}, F{regs[start[v]]}" for v, k in home.items() if start[v] in regs]
        if start[-1] in regs:
            out += ["MOVD $rot8<>(SB), R26", f"FMOVQ (R26), F{regs[start[-1]]}"]
        return out

    def epilogue(self):
        """Adds the initial state, transposes and XORs."""
        h = vec.Values(self.g)
        x, bases = self.start[:-1], range(0, 16 * self.groups, 16)
        ctr = [h.new(CTR + i) for i in range(2 * self.groups)]
        h.op(SIGMA.format("R26"), d=False)
        for w in range(16):
            if w == 4 and not WHOLE:
                h.op("ADD $16, R0, R26", d=False)
            if w == 14:
                h.op("ADD $8, R26", d=False)
            if w not in (12, 13):
                k = h.op("VLD1R.P 4(R26), [V{0}.S4]")
            for b in bases:
                x[b + w] = h.add(x[b + w], ctr[w - 12 + b // 8] if w in (12, 13) else k, slot=b + w)
        for b in bases:
            for r in range(b, b + 16, 4):
                x[r:r + 4] = h.transpose(x[r:r + 4])
            for i in range(4):
                for c in (0, 8):
                    h.xor2(16 * b + 64 * i + 4 * c, x[b + c + i], x[b + c + 4 + i])
        return vec.straight(h, {v: r for v, r in self.regs.items() if v != self.start[-1]}, off)

    def text(self):
        """R0 state, R1 in, R3 out, R5 block counter. The last block is stored after the
        others, so that the output may start before the input and overlap it."""
        n = 4 * self.groups
        return f"""{text(merge(vec.pairs(self.prologue()), [f"ADD ${n}, R5, R4"] + scalar_load("R4")))}
	MOVD	$10, R26
	PCALIGN	$32
rounds{n}:
{text(merge(self.loop, scalar_double_round()))}
	SUBS	$1, R26, R26
	BNE	rounds{n}
{text(merge(vec.pairs(self.epilogue()), scalar_add("R4") + scalar_xor(64 * n)[:-4]))}
{text(scalar_store("R3", 64 * n))}"""


def merge(a, b):
    """Spreads the instructions b evenly over a."""
    out = []
    for i, l in enumerate(a):
        out += b[len(b) * i // len(a):len(b) * (i + 1) // len(a)] + [l]
    return out


def scalar_double_round():
    out = []
    for quads in (QR, DIAG):
        for i, j, k, n in ((0, 1, 3, 16), (2, 3, 1, 20), (0, 1, 3, 24), (2, 3, 1, 25)):
            out += [f"ADDW {R[q[j]]}, {R[q[i]]}, {R[q[i]]}" for q in quads]
            out += [f"EORW {R[q[i]]}, {R[q[k]]}, {R[q[k]]}" for q in quads]
            out += [f"RORW ${n}, {R[q[k]]}, {R[q[k]]}" for q in quads]
    return out


def scalar_load(ctr):
    out = [SIGMA.format("R6"), f"LDPW (R6), ({R[0]}, {R[1]})", f"LDPW 8(R6), ({R[2]}, {R[3]})"]
    out += [f"LDPW {4*i}(R0), ({R[i]}, {R[i+1]})" for i in (4, 6, 8, 10)]
    return out + [f"MOVWU {ctr}, {R[12]}", f"LSR $32, {ctr}, {R[13]}", f"LDPW 56(R0), ({R[14]}, {R[15]})"]


def scalar_add(ctr):
    """Leaves the keystream in the eight even registers of R."""
    out = [SIGMA.format("R25")]
    for i in range(0, 16, 2):
        k = ctr if i == 12 else "R6"
        if i != 12:
            out.append(f"MOVD {4*i}({'R25' if i < 4 else 'R0'}), R6")
        out += [f"ADDW {k}, {R[i]}, {R[i]}", f"ADD {k}>>32, {R[i+1]}, {R[i+1]}"]
    return out + [f"ORR {R[i+1]}<<32, {R[i]}, {R[i]}" for i in range(0, 16, 2)]


def scalar_xor(at):
    out = [f"LDP {at+4*i}(R1), ({R[i+1]}, {R[i+3]})" for i in range(0, 16, 4)]
    out += [f"EOR {R[i+1]}, {R[i]}, {R[i]}" for i in range(0, 16, 2)]
    return out + scalar_store("R3", at)


def scalar_store(p, at):
    return [f"STP ({R[i]}, {R[i+2]}), {at+4*i}({p})" for i in range(0, 16, 4)]


def copy(src, dst, label):
    """Copies R2 bytes, at least 65. The last 64 may overlap the ones before."""
    more = "BNE" if WHOLE else "BHI"
    out = f"""
	ADD	R2, {src}, R10
	ADD	R2, {dst}, R11
	SUB	$64, R2, R12""" * (not WHOLE) + """
	MOVD	R2, R12""" * WHOLE + f"""
{label}:
	FLDPQ.P	64({src}), (F0, F1)
	FLDPQ	-32({src}), (F2, F3)
	SUBS	$64, R12, R12
	FSTPQ.P	(F0, F1), 64({dst})
	FSTPQ	(F2, F3), -32({dst})
	{more}	{label}"""
    return out + """
	FLDPQ	-64(R10), (F0, F1)
	FLDPQ	-32(R10), (F2, F3)
	FSTPQ	(F0, F1), -64(R11)
	FSTPQ	(F2, F3), -32(R11)""" * (not WHOLE)


def tail():
    """XORs the last R2 = 1 to 63 bytes with the keystream at R7."""
    out = ["TBZ $5, R2, tail16", "FLDPQ.P 32(R1), (F0, F1)", "FLDPQ.P 32(R7), (F2, F3)", "VEOR V2.B16, V0.B16, V0.B16",
           "VEOR V3.B16, V1.B16, V1.B16", "FSTPQ.P (F0, F1), 32(R3)", "tail16:",
           "TBZ $4, R2, tail8", "FMOVQ.P 16(R1), F0", "FMOVQ.P 16(R7), F1", "VEOR V1.B16, V0.B16, V0.B16", "FMOVQ.P F0, 16(R3)"]
    for n, mv in ((8, "MOVD"), (4, "MOVWU"), (2, "MOVHU"), (1, "MOVBU")):
        out += [f"tail{n}:", f"TBZ ${n.bit_length()-1}, R2, " + (f"tail{n//2}" if n > 1 else "done"), f"{mv}.P {n}(R1), R8", f"{mv}.P {n}(R7), R9",
                "EOR R9, R8, R8", f"{mv.replace('U', '')}.P R8, {n}(R3)"]
    return out


def text(lines):
    return "\n".join(l if l.endswith(":") else "\t" + l.replace(" ", "\t", 1) for l in vec.pairs(lines))


HEAD = """
// func blocksNEON(x *uint32, inp, outp *byte, nrBlocks uint)
//
// R0 state, R1 in, R2 bytes left, R3 out, R5 block counter
TEXT ·blocksNEON(SB), 0, $%d-32
	MOVD	x+0(FP), R0
	MOVD	inp+8(FP), R1
	MOVD	outp+16(FP), R3
	MOVD	nrBlocks+24(FP), R2
	LSL	$6, R2, R2""" if WHOLE else """
DATA sigma<>+0(SB)/8, $0x3320646e61707865
DATA sigma<>+8(SB)/8, $0x6b20657479622d32
GLOBL sigma<>(SB), RODATA|NOPTR, $16

// func blocksNEON(s *[16]uint32, in, out []byte)
//
// R0 state, R1 in, R2 bytes left, R3 out, R5 block counter
TEXT ·blocksNEON(SB), 0, $%d-56
	MOVD	s+0(FP), R0
	MOVD	in_base+8(FP), R1
	MOVD	in_len+16(FP), R2
	MOVD	out_base+32(FP), R3"""

PARTIAL = "" if WHOLE else f"""
partial:
	ADD	${BUF}, RSP, R7
{text(scalar_store("R7", 0))}
{text(tail())}
	B	done
"""

print(f"""// Code generated by csrc/gen.py. DO NOT EDIT.

#include "textflag.h"

DATA rot8<>+0(SB)/8, $0x0605040702010003
DATA rot8<>+8(SB)/8, $0x0e0d0c0f0a09080b
GLOBL rot8<>(SB), RODATA|NOPTR, $16

DATA counter<>+0(SB)/8, $0
DATA counter<>+8(SB)/8, $1
DATA counter<>+16(SB)/8, $2
DATA counter<>+24(SB)/8, $3
DATA counter<>+32(SB)/8, $4
DATA counter<>+40(SB)/8, $5
DATA counter<>+48(SB)/8, $6
DATA counter<>+56(SB)/8, $7
GLOBL counter<>(SB), RODATA|NOPTR, $64
{HEAD % FRAME}
	MOVD	48(R0), R5
	MOVD	ZR, R7
	CMP	$128, R2
	BLE	small
big:
	CMP	$576, R2
	BGE	nine

	// The last {"3 to 8 blocks" if WHOLE else "129 to 575 bytes"} are processed in a buffer; R7 is the real output.
	MOVD	R3, R7
	ADD	${BUF}, RSP, R3
	MOVD	R3, R4{copy("R1", "R4", "copyin")}
	MOVD	R3, R1
	CMP	$320, R2
	BLE	five

nine:
{Kernel(2).text()}
	CBNZ	R7, copyback
	ADD	$9, R5, R5
	ADD	$576, R1, R1
	ADD	$576, R3, R3
	SUB	$576, R2, R2
	CMP	$128, R2
	BGT	big

small:
	CBZ	R2, done
one:
{text(scalar_load("R5"))}
	MOVD	$10, R26
	PCALIGN	$32
rounds1:
{text(scalar_double_round())}
	SUBS	$1, R26, R26
	BNE	rounds1
{text(scalar_add("R5"))}
	ADD	$1, R5, R5
{"" if WHOLE else "	CMP	$64, R2" + chr(10) + "	BLO	partial" + chr(10)}{text(scalar_xor(0))}
	ADD	$64, R1, R1
	ADD	$64, R3, R3
	SUBS	$64, R2, R2
	BNE	one
done:
	MOVD	R5, 48(R0)
	RET
{PARTIAL}
five:
{Kernel(1).text()}
copyback:
{"" if WHOLE else "	ADD	$63, R2, R4" + chr(10)}	ADD	{"R2" if WHOLE else "R4"}>>6, R5, R5{copy("R3", "R7", "copyout")}
	B	done""")
