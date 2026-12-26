#!/usr/bin/env python3
"""Salsa20/20: python3 csrc/gen.py > salsa2020XORKeyStream_arm64.s

A vector holds one state word of four blocks. The rounds of four blocks are one
long chain of dependent instructions that leaves the CPU idle half of the time,
so the main loop runs two groups of four blocks (values 0-15 and 16-31) and a
ninth block in general registers, all interleaved. Short inputs use one group and
a fifth block, or only general registers. The order of the instructions is chosen here;
vec.py finds the registers and stores the values that do not fit."""
import vec

COLUMNS = [(0, 4, 8, 12), (5, 9, 13, 1), (10, 14, 2, 6), (15, 3, 7, 11)]
ROWS = [(0, 1, 2, 3), (5, 6, 7, 4), (10, 11, 8, 9), (15, 12, 13, 14)]
STEPS = [(0, 3, 1, 7), (1, 0, 2, 9), (2, 1, 3, 13), (3, 2, 0, 18)]      # q[k] ^= rotl(q[i] + q[j], n)
CTR = 32                            # stack slots; 0-31 belong to the state words
STATE, BUF, SLOT = 16, 80, 80 + 9 * 64      # offsets in the stack frame
FRAME = SLOT + 16 * 36 + 8
R = [f"R{i}" for i in (8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24)]


def off(slot):
    return f"{SLOT + 16 * slot}(RSP)"


class Kernel:
    """Four or eight blocks in vectors and one more in general registers."""

    def __init__(self, groups):
        self.groups, self.g = groups, vec.Values()
        x = [self.g.new(i) for i in range(16 * groups)]
        self.start = list(x)
        for quads in (COLUMNS, ROWS):
            quads = [tuple(i + 16 * k for i in q) for k in range(groups) for q in quads]
            for i, j, k, n in STEPS:
                for q in quads:
                    t = self.g.rol(self.g.add(x[q[i]], x[q[j]]), n)
                    x[q[k]] = self.g.eor(x[q[k]], t, slot=q[k])
        self.loop, self.regs = vec.loop(self.g, self.start, x, off)

    def prologue(self):
        regs, start = self.regs, self.start
        out = ["MOVD $counter<>(SB), R26", "VDUP R5, V0.D2"]
        out += [f"FLDPQ {32*i}(R26), (F{2*i+1}, F{2*i+2})" for i in range(self.groups)]
        out += [f"VADD V{i}.D2, V0.D2, V{i}.D2" for i in range(1, 1 + 2 * self.groups)]
        home = {}       # words 8 and 9 of the groups
        for k, (v, i, z) in enumerate(((8, 1, 1), (9, 1, 2), (24, 3, 1), (25, 3, 2))[:2 * self.groups]):
            out += [f"VUZP{z} V{i+1}.S4, V{i}.S4, V{5+k}.S4", f"FMOVQ F{5+k}, {off(CTR + k)}"]
            if start[v] not in regs:
                out.append(f"FMOVQ F{5+k}, {off(v)}")
            home[v] = CTR + k
        spare = next(regs[start[v]] for v in home if start[v] in regs)
        out.append("MOVD R0, R26")
        for w in range(16):
            if w in home:
                continue
            if w == 10:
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
        return out

    def epilogue(self):
        """Adds the initial state, transposes and XORs."""
        h = vec.Values(self.g)
        x, bases = self.start[:], range(0, 16 * self.groups, 16)
        ctr = [h.new(CTR + i) for i in range(2 * self.groups)]
        h.op("MOVD R0, R26", d=False)
        for w in range(16):
            if w == 10:
                h.op("ADD $8, R26", d=False)
            if w not in (8, 9):
                k = h.op("VLD1R.P 4(R26), [V{0}.S4]")
            for b in bases:
                x[b + w] = h.add(x[b + w], ctr[w - 8 + b // 8] if w in (8, 9) else k, slot=b + w)
        for b in bases:
            for r in range(b, b + 16, 4):
                x[r:r + 4] = h.transpose(x[r:r + 4])
            for i in range(4):
                for c in (0, 8):
                    h.xor2(16 * b + 64 * i + 4 * c, x[b + c + i], x[b + c + 4 + i])
        return vec.straight(h, self.regs, off)

    def text(self):
        """R0 state, R1 in, R3 out, R5 block counter. The last block is stored after the
        others, so that the output may start before the input and overlap it."""
        n = 4 * self.groups
        return f"""{text(merge(vec.pairs(self.prologue()), [f"ADD ${n}, R5, R4"] + scalar_load("R4")))}
	MOVD	$10, R26
	PCALIGN	$32
rounds{n}:
{text(merge(self.loop, scalar_double_round(False)))}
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


def scalar_double_round(rotated):
    """An EOR with a rotated operand takes two execution slots but only one of the six
    instructions per cycle: better alone, not next to the vector code."""
    out = []
    for quads in (COLUMNS, ROWS):
        for i, j, k, n in STEPS:
            for a, b in (quads[:2], quads[2:]):
                x, y = ([R[q[m]] for m in (i, j, k)] for q in (a, b))
                out += [f"ADDW {x[1]}, {x[0]}, R6", f"ADDW {y[1]}, {y[0]}, R25"]
                if rotated:
                    out += [f"EORW R6@>{32-n}, {x[2]}, {x[2]}", f"EORW R25@>{32-n}, {y[2]}, {y[2]}"]
                else:
                    out += [f"RORW ${32-n}, R6, R6", f"RORW ${32-n}, R25, R25", f"EORW R6, {x[2]}, {x[2]}", f"EORW R25, {y[2]}, {y[2]}"]
    return out


def scalar_load(ctr):
    out = [f"LDPW {4*i}(R0), ({R[i]}, {R[i+1]})" for i in range(0, 16, 2) if i != 8]
    return out + [f"MOVWU {ctr}, {R[8]}", f"LSR $32, {ctr}, {R[9]}"]


def scalar_add(ctr):
    """Leaves the keystream in the eight even registers of R."""
    out = []
    for i in range(0, 16, 2):
        k = ctr if i == 8 else "R6"
        if i != 8:
            out.append(f"MOVD {4*i}(R0), R6")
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
    return f"""
	ADD	R2, {src}, R10
	ADD	R2, {dst}, R11
	SUB	$64, R2, R12
{label}:
	FLDPQ.P	64({src}), (F0, F1)
	FLDPQ	-32({src}), (F2, F3)
	SUBS	$64, R12, R12
	FSTPQ.P	(F0, F1), 64({dst})
	FSTPQ	(F2, F3), -32({dst})
	BHI	{label}
	FLDPQ	-64(R10), (F0, F1)
	FLDPQ	-32(R10), (F2, F3)
	FSTPQ	(F0, F1), -64(R11)
	FSTPQ	(F2, F3), -32(R11)"""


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


print(f"""// Code generated by csrc/gen.py. DO NOT EDIT.

#include "textflag.h"

DATA counter<>+0(SB)/8, $0
DATA counter<>+8(SB)/8, $1
DATA counter<>+16(SB)/8, $2
DATA counter<>+24(SB)/8, $3
DATA counter<>+32(SB)/8, $4
DATA counter<>+40(SB)/8, $5
DATA counter<>+48(SB)/8, $6
DATA counter<>+56(SB)/8, $7
GLOBL counter<>(SB), RODATA|NOPTR, $64

// func salsa2020XORKeyStream(out, in *byte, n uint64, nonce, key *byte)
//
// R0 the 16 words of the state on the stack, R1 in, R2 bytes left, R3 out, R5 block counter
TEXT ·salsa2020XORKeyStream(SB), 0, ${FRAME}-40
	MOVD	n+16(FP), R2
	CBZ	R2, done
	MOVD	nonce+24(FP), R4
	MOVD	key+32(FP), R6
	LDP	(R4), (R4, R5)
	LDP	(R6), (R8, R9)
	LDP	16(R6), (R10, R11)
	MOVD	$0x3320646e61707865, R12        // "expand 32-byte k"
	MOVD	$0x6b20657479622d32, R13
	ADD	${STATE}, RSP, R0
	LSR	$32, R9, R14
	LSR	$32, R12, R15
	ORR	R15<<32, R14, R14               // key word 3, constant 1
	BFI	$32, R8, $32, R12               // constant 0, key word 0
	EXTR	$32, R8, R9, R9                 // key words 1 and 2
	MOVWU	R13, R15
	ORR	R10<<32, R15, R15               // constant 2, key word 4
	EXTR	$32, R10, R11, R10              // key words 5 and 6
	LSR	$32, R11, R11
	LSR	$32, R13, R13
	ORR	R13<<32, R11, R11               // key word 7, constant 3
	STP	(R12, R9), (R0)
	STP	(R14, R4), 16(R0)
	STP	(R5, R15), 32(R0)
	STP	(R10, R11), 48(R0)
	MOVD	in+8(FP), R1
	MOVD	out+0(FP), R3
	MOVD	ZR, R7
	CMP	$128, R2
	BLS	one
big:
	CMP	$576, R2
	BHS	nine

	// The last 129 to 575 bytes are processed in a buffer; R7 is the real output.
	MOVD	R3, R7
	ADD	${BUF}, RSP, R3
	MOVD	R3, R4{copy("R1", "R4", "copyin")}
	MOVD	R3, R1
	CMP	$320, R2
	BLS	five

nine:
{Kernel(2).text()}
	CBNZ	R7, copyback
	ADD	$9, R5, R5
	ADD	$576, R1, R1
	ADD	$576, R3, R3
	SUBS	$576, R2, R2
	BEQ	done
	CMP	$128, R2
	BHI	big

one:
{text(scalar_load("R5"))}
	MOVD	$10, R26
	PCALIGN	$32
rounds1:
{text(scalar_double_round(True))}
	SUBS	$1, R26, R26
	BNE	rounds1
{text(scalar_add("R5"))}
	CMP	$64, R2
	BLO	partial
{text(scalar_xor(0))}
	ADD	$1, R5, R5
	ADD	$64, R1, R1
	ADD	$64, R3, R3
	SUBS	$64, R2, R2
	BNE	one
done:
	RET

partial:
	ADD	${BUF}, RSP, R7
{text(scalar_store("R7", 0))}
{text(tail())}
	RET

five:
{Kernel(1).text()}
copyback:{copy("R3", "R7", "copyout")}
	RET""")
