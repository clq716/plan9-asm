#!/usr/bin/env python3
"""Generates internalInverseNTTNEON_arm64.s: python3 gen.py [output [tries]]. Needs clang to encode the instructions.

Inverse ML-DSA NTT (FIPS 204, Algorithm 42), scaled by 2^32/256. A butterfly maps (a, b) to
(a + b, (a - b)*z) and multiplies with a rounded Barrett product (Becker, Hwang, Kannwischer,
Yang, Yang: "Neon NTT", 2021), z' = round(z * 2^31 / q):
    x*z - sqrdmulh(x, z')*q,   absolute value <= q/2 + |x|*q/2^32
Sums are never reduced: after k layers they are at most 2^k (q-1) in absolute value, and
256 (q-1) < 2^31. Products start again near q/2, so their sums stay below that bound, too.
The last layer multiplies both outputs, by 2^24 and by 2^24*z (mod q). Its products lie in
(-q, q), one conditional addition of q completes the reduction.
Layers 0-3 work on blocks of 16 coefficients, BLOCKS at a time, layers 4-7 are merged in 16 registers.

The scheduler is the one of internalNTTAVX2/linux_gmsm_mldsa/csrc/gen.go: straight-line loop
bodies are written with virtual registers, ordered by a list scheduler that models the Kunpeng
920B (4 vector operations per cycle, 2 of them multiplications) and never needs more than the 32
registers, then allocated."""
import random
import re
import struct
import subprocess
import sys
import tempfile
from pathlib import Path

Q = 8380417
BLOCKS = 4
NAME = "internalInverseNTTNEON"


# ---------------------------------------------------------------- tables

def center(v):
    v %= Q
    return v - Q if v > Q // 2 else v


def z(k):
    """factor k of Algorithm 42 for a - b"""
    return center(-pow(1753, int(f"{k:08b}"[::-1], 2), Q))


def bar(v):
    return (2 * v * 2**31 + Q) // (2 * Q)


def pairs(vs):
    return [f(v) for f in (lambda v: v, bar) for v in vs]


# layers 4-7: factor k in lanes 2k and 2k+1. The last layer uses lanes 0 to 3.
HEAD = [x for k in range(16) for x in pairs([[center(2**24), center(2**24 * z(1))][k] if k < 2 else z(k)])]
# layers 0-3, per block of 16 coefficients
TAIL = []
for i in range(16):
    k = 255 - 8 * i
    TAIL += pairs([z(k - j) for j in range(4)]) + pairs([z(k - j) for j in range(4, 8)])
    k = 127 - 4 * i
    TAIL += pairs([z(k), z(k), z(k - 1), z(k - 1)]) + pairs([z(k - 2), z(k - 2), z(k - 3), z(k - 3)])
    TAIL += pairs([z(63 - 2 * i)]) + pairs([z(62 - 2 * i)]) + pairs([z(31 - i)]) + [0, 0]


# ---------------------------------------------------------------- program with virtual registers

UNIT = {"ldr": ("L", 6), "ldp": ("L", 6), "str": ("S", 1), "stp": ("S", 1), "mul": ("M", 3), "sqrdmulh": ("M", 3), "mls": ("M", 3)}


class Prog:
    """ops: (text with {name} for registers, written names, read names, block)"""

    def __init__(self):
        self.ops, self.block = [], 0

    def op(self, text, w=(), r=(), tied=None):
        self.ops.append(dict(text=text, w=list(w), r=list(r), tied=tied, block=self.block, unit=UNIT.get(text.split()[0], ("V", 2))))

    def product(self, x, lo, hi, tag, extra=()):
        l, h = f"l{tag}", f"h{tag}"
        self.op(f"mul {{{l}}}.4s, {{{x}}}.4s, {lo}", [l], [x, *extra[:1]])
        self.op(f"sqrdmulh {{{h}}}.4s, {{{x}}}.4s, {hi}", [h], [x, *extra[-1:]])
        self.op(f"mls {{{l}}}.4s, {{{h}}}.4s, v8.s[0]", [], [h, l], tied=l)
        return l

    def butterfly(self, a, b, lo, hi, tag, extra=()):
        """returns the names of a + b and (a - b)*z; lo and hi are the factor operands"""
        s, d = f"s{tag}", f"d{tag}"
        self.op(f"add {{{s}}}.4s, {{{a}}}.4s, {{{b}}}.4s", [s], [a, b])
        self.op(f"sub {{{d}}}.4s, {{{a}}}.4s, {{{b}}}.4s", [d], [a, b])
        return s, self.product(d, lo, hi, tag, extra)


def const(k):
    return f"v{k // 2}.s[{k % 2 * 2}]", f"v{k // 2}.s[{k % 2 * 2 + 1}]"


def head_loop():
    p = Prog()
    a = [f"a{i}" for i in range(16)]
    for i in range(16):
        p.op(f"ldr {{q:{a[i]}}}, [x0, #{64 * i}]", [a[i]])
    for layer in range(4):
        step = 1 << layer
        for i in range(16):
            if not i & step:
                k = (16 >> layer) - 1 - (i >> layer + 1)
                a[i], a[i + step] = p.butterfly(a[i], a[i + step], *const(k), f"_{layer}_{i}")
    for i in range(16):
        if i < 8:
            a[i] = p.product(a[i], *const(0), f"_f{i}")
        p.op(f"add {{c{i}}}.4s, {{{a[i]}}}.4s, v8.4s", [f"c{i}"], [a[i]])
        p.op(f"umin {{r{i}}}.4s, {{{a[i]}}}.4s, {{c{i}}}.4s", [f"r{i}"], [a[i], f"c{i}"])
        p.op(f"str {{q:r{i}}}, [x0, #{64 * i}]", [], [f"r{i}"])
    return p


def tail_loop():
    p = Prog()
    for n in range(BLOCKS):
        p.block = n
        a = [f"a{n}_{i}" for i in range(4)]
        t = [f"z{n}_{i}" for i in range(10)]
        for i in range(0, 10, 2):
            p.op(f"ldp {{q:{t[i]}}}, {{q:{t[i + 1]}}}, [x1, #{160 * n + 16 * i}]", t[i:i + 2])
        for i in (0, 2):
            p.op(f"ldp {{q:{a[i]}}}, {{q:{a[i + 1]}}}, [x0, #{64 * n + 16 * i}]", a[i:i + 2])
        # the pairs of layer 0 are neighbours, those of layer 1 have distance 2, of layer 2 distance 4
        for layer, (first, second, kind) in enumerate((("uzp1", "uzp2", "4s"), ("trn1", "trn2", "4s"), ("trn1", "trn2", "2d"))):
            for i in (0, 2):
                x, y = f"x{n}_{layer}{i}", f"y{n}_{layer}{i}"
                p.op(f"{first} {{{x}}}.{kind}, {{{a[i]}}}.{kind}, {{{a[i + 1]}}}.{kind}", [x], a[i:i + 2])
                p.op(f"{second} {{{y}}}.{kind}, {{{a[i]}}}.{kind}, {{{a[i + 1]}}}.{kind}", [y], a[i:i + 2])
                if layer < 2:
                    f = t[4 * layer + i:4 * layer + i + 2]
                    lo, hi = (f"{{{v}}}.4s" for v in f)
                else:
                    f = [t[8]]
                    lo, hi = (f"{{{t[8]}}}.s[{i + v}]" for v in (0, 1))
                a[i], a[i + 1] = p.butterfly(x, y, lo, hi, f"_{n}_{layer}{i}", f)
        for i in (0, 1):
            a[i], a[i + 2] = p.butterfly(a[i], a[i + 2], f"{{{t[9]}}}.s[0]", f"{{{t[9]}}}.s[1]", f"_{n}_3{i}", [t[9]])
        for i in (0, 2):
            p.op(f"stp {{q:{a[i]}}}, {{q:{a[i + 1]}}}, [x0, #{64 * n + 16 * i}]", [], a[i:i + 2])
    return p


# ---------------------------------------------------------------- scheduling and allocation

def analyse(ops):
    """dependencies (index, latency) in program order and critical path length"""
    writer, readers = {}, {}
    for i, o in enumerate(ops):
        dep = {}
        for r in o["r"]:
            dep[writer[r]] = ops[writer[r]]["unit"][1]
        if o["tied"]:
            for j in readers.get(o["tied"], []):
                dep.setdefault(j, 0)
            dep[writer[o["tied"]]] = ops[writer[o["tied"]]]["unit"][1] - (ops[writer[o["tied"]]]["unit"][0] == "M")
        o["dep"] = dep
        for r in o["r"]:
            readers.setdefault(r, []).append(i)
        for r in o["w"] + [o["tied"]] * bool(o["tied"]):
            writer[r], readers[r] = i, []
    path = [0] * len(ops)
    for i in reversed(range(len(ops))):
        path[i] += ops[i]["unit"][1]
        for j, lat in ops[i]["dep"].items():
            path[j] = max(path[j], path[i])
    return path


def schedule(ops, regs, rng, reserve, w_path, w_order, noise):
    """returns (cycles, order) or None if the registers do not suffice"""
    path = analyse(ops)
    uses = {}
    for o in ops:
        for r in o["r"]:
            uses[r] = uses.get(r, 0) + 1
    prio = [w_path * path[i] - w_order * i - 1000 * o["block"] * (w_order > 0) + noise * rng.random() for i, o in enumerate(ops)]
    order, start, free, cycle, idle = [], {}, regs, 0, 0
    todo = sorted(range(len(ops)), key=lambda i: -prio[i])
    while todo:
        cap = {"V": 4, "M": 2, "L": 2, "S": 1}
        issued = 0
        oldest = min(ops[i]["block"] for i in todo)
        for i in list(todo):
            o = ops[i]
            u = o["unit"][0]
            if issued == 6 or not cap[u] or u == "M" and not cap["V"]:
                continue
            if any(j not in start or start[j] + lat > cycle for j, lat in o["dep"].items()):
                continue
            dying = sum(uses[r] == 1 for r in o["r"])
            delta = len(o["w"]) - dying
            if delta > 0 and free - delta < (0 if o["block"] == oldest and u != "L" else reserve):
                continue
            if len(o["w"]) > free + dying:
                continue
            free -= delta
            for r in o["r"]:
                uses[r] -= 1
            start[i] = cycle
            order.append(i)
            todo.remove(i)
            cap[u] -= 1
            if u == "M":
                cap["V"] -= 1
            issued += 1
        idle = 0 if issued else idle + 1
        if idle > 12:
            return None
        cycle += 1
    return cycle, order


def allocate(ops, order, pool):
    left = {}
    for o in ops:
        for r in o["r"]:
            left[r] = left.get(r, 0) + 1
    pool, where, out = list(pool), {}, []
    for i in order:
        o = ops[i]
        src = {r: where[r] for r in o["r"]}
        for r in o["r"]:
            left[r] -= 1
            if not left[r]:
                pool.append(where.pop(r))
        for r in o["w"]:
            where[r] = pool.pop(0)
        names = src | {r: where[r] for r in o["w"]}
        out.append(re.sub(r"\{(q:)?(\w+)\}", lambda m: ("q" if m[1] else "v") + str(names[m[2]]), o["text"]))
    return out


def best(prog, pool, tries):
    rng, found = random.Random(1), None
    for n in range(tries):
        r = schedule(prog.ops, len(pool), rng, rng.randrange(0, 9), rng.random(), rng.choice([0, rng.random()]), rng.choice([0, 1, 5, 20]))
        if r and (not found or r[0] < found[0]):
            found = r
    if not found:
        sys.exit("no schedule fits the registers")
    print(f"{len(prog.ops)} instructions in {found[0]} modelled cycles", file=sys.stderr)
    return allocate(prog.ops, found[1], pool)


# ---------------------------------------------------------------- output

def encode(lines):
    with tempfile.TemporaryDirectory() as d:
        s, o = Path(d, "x.s"), Path(d, "x.o")
        s.write_text(".arch armv8.2-a+rdm\n" + "\n".join(lines) + "\n")
        subprocess.run(["clang", "--target=aarch64-linux-gnu", "-c", "-o", o, s], check=True)
        b = o.read_bytes()
    shoff, (num, names) = struct.unpack_from("<Q", b, 40)[0], struct.unpack_from("<HH", b, 60)
    sh = [struct.unpack_from("<IIQQQQ", b, shoff + 64 * i) for i in range(num)]
    off, size = next(h[4:6] for h in sh if b[sh[names][4] + h[0]:].startswith(b".text\0"))
    assert size == 4 * len(lines)
    return [f"\tWORD $0x{w:08x} // {l}" for w, l in zip(struct.unpack_from(f"<{len(lines)}I", b, off), lines)]


def table(name, v):
    b = struct.pack(f"<{len(v)}i", *v)
    rows = [f"DATA {name}<>+{i:#x}(SB)/8, ${struct.unpack_from('<Q', b, i)[0]:#018x}" for i in range(0, len(b), 8)]
    return "\n".join(rows) + f"\nGLOBL {name}<>(SB), RODATA|NOPTR, ${len(b)}\n"


def main():
    tries = int(sys.argv[2]) if len(sys.argv) > 2 else 3000
    tail = best(tail_loop(), [*range(8), *range(9, 32)], tries)
    head = best(head_loop(), range(9, 32), tries)
    text = f"""// Code generated by csrc/gen.py. DO NOT EDIT.

#include "textflag.h"

// for k = 2..15 the factor f = -1753^BitRev8(k) mod+- q and round(f * 2^31 / q),
// before them the same for f = 2^24 and 2^24 * factor 1
{table("inttHead", HEAD)}
// per block of 16 coefficients: for each pair of vectors in layers 0 and 1 four factors and
// their four companions, then two pairs for layer 2 and one for layer 3
{table("inttTail", TAIL)}
// func {NAME}(f *nttElement)
TEXT ·{NAME}(SB), NOSPLIT, $0-8
	MOVD f+0(FP), R0
	MOVW ${Q}, R3
	VDUP R3, V8.S4

	// layers 0-3, {16 * BLOCKS} coefficients per iteration
	MOVD $inttTail<>(SB), R1
	MOVD ${16 // BLOCKS}, R2
	PCALIGN $32
tail:
{chr(10).join(encode(tail))}
	ADD ${64 * BLOCKS}, R0
	ADD ${160 * BLOCKS}, R1
	SUBS $1, R2
	BNE tail

	// layers 4-7 and the final reduction, four columns per iteration
	SUB $1024, R0
	MOVD $inttHead<>(SB), R1
	VLD1.P 64(R1), [V0.S4, V1.S4, V2.S4, V3.S4]
	VLD1 (R1), [V4.S4, V5.S4, V6.S4, V7.S4]
	MOVD $4, R2
	PCALIGN $32
head:
{chr(10).join(encode(head))}
	ADD $16, R0
	SUBS $1, R2
	BNE head
	RET
"""
    out = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent.parent / f"{NAME}_arm64.s"
    out.write_text(text)


main()
