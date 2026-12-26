#!/usr/bin/env python3
"""Writes the Walsh-Hadamard transform: python3 csrc/gen.py 64 > fwht64NEON_arm64.s

Vector i holds x[4i:4i+4]. The butterflies run in the order of strides 1, 2, 4, ...
as in the scalar code, so every rounding is the same:

  stride 1   REV64 gives [b, a]; adding [a, b]*[1, -1] with FMLA is [a+b, a-b] exactly
  stride 2   ZIP1/ZIP2 of vectors i and i+8 put the two operands into different vectors
  4, 8, 16   between vectors
  stride 32  ZIP1/ZIP2 return to the natural order; between vectors i and i+8
"""
import sys

SCALE, SIGNS = 30, 31  # registers of the constants
LIMIT = 30  # live values
code, reads = [], []  # instructions as (format, destinations, sources)


def op(fmt, dst, *src):
    code.append((fmt, dst, src))
    return dst[0] if len(dst) == 1 else dst


count = 0


def new():
    global count
    count += 1
    return f"t{count}"


def three(name, base):
    def emit(n, m):
        return op((name, base), [new()], n, m)
    return emit


add, sub = three("fadd", 0x4e20d400), three("fsub", 0x4ea0d400)
mul = three("fmul", 0x6e20dc00)
zip1, zip2 = three("zip1", 0x4ec03800), three("zip2", 0x4ec07800)


def butterfly(v, i, j):
    v[i], v[j] = add(v[i], v[j]), sub(v[i], v[j])


def block64():
    lo, hi = [None] * 8, [None] * 8
    for i in range(0, 8, 2):
        x = {}
        for k in (i, i + 8):
            x[k], x[k + 1] = op(("ldp", 16 * k), [new(), new()])
        for k in list(x):
            t = mul(x[k], SCALE)
            r = op(("rev64", 0x4ea00800), [new()], t)
            x[k] = op(("fmla", 0x4e20cc00), [r], t, SIGNS, r)
        for k in (i, i + 1):
            a, b = zip1(x[k], x[k + 8]), zip2(x[k], x[k + 8])
            lo[k], hi[k] = add(a, b), sub(a, b)
        for v in (lo, hi):
            butterfly(v, i, i + 1)
            if i % 4 == 2:
                butterfly(v, i - 2, i)
                butterfly(v, i - 1, i + 1)
    for i in range(0, 4, 2):
        for v in (lo, hi):
            for k in (i, i + 1):
                butterfly(v, k, k + 4)
    for i in (0, 2, 4, 6):
        out = {}
        for k in (i, i + 1):
            a, b = zip1(lo[k], hi[k]), zip2(lo[k], hi[k])
            out[k], out[k + 8] = add(a, b), sub(a, b)
        for k in (i, i + 8):
            op(("stp", 16 * k), [], out[k], out[k + 1])


def combine():
    """Strides 64 and 128 for eight columns."""
    v = []
    for k in range(4):
        v += op(("ldp", 256 * k), [new(), new()])
    for i, j in (0, 2), (1, 3), (4, 6), (5, 7), (0, 4), (1, 5), (2, 6), (3, 7):
        butterfly(v, i, j)
    for k in range(4):
        op(("stp", 256 * k), [], v[2 * k], v[2 * k + 1])


LATENCY = dict(ldp=6, fmul=3, rev64=2, fmla=4, zip1=2, zip2=2, fadd=2, fsub=2, stp=1)
UNITS = dict(ldp="load", stp="store")
PER_CYCLE = dict(load=2, store=1, vector=4)


def schedule():
    """Reorders the instructions: longest remaining path first."""
    n = len(code)
    # FMLA overwrites its last source, so both have the same name: version the names.
    made, after, before = {}, [[] for _ in range(n)], [set() for _ in range(n)]
    for i, (_, dst, src) in enumerate(code):
        for x in src:
            if not isinstance(x, int):
                before[i].add(made[x])
                after[made[x]].append(i)
        for x in dst:
            made[x] = i
    path = [0] * n
    for i in reversed(range(n)):
        path[i] = LATENCY[code[i][0][0]] + max((path[j] for j in after[i]), default=0)
    uses = {}
    for _, _, src in code:
        for x in src:
            uses[x] = uses.get(x, 0) + 1
    ready, done, order, live, cycle = {}, set(), [], 0, 0
    while len(order) < n:
        room = dict(PER_CYCLE)
        slots = 6
        for i in sorted(set(range(n)) - done, key=lambda i: (-path[i], i)):
            (name, _), dst, src = code[i]
            unit = UNITS.get(name, "vector")
            cost = 2 if unit != "vector" else 1
            if not before[i] <= done or any(ready[j] > cycle for j in before[i]) or not room[unit] or slots < cost:
                continue
            ends = sum(uses[x] == 1 for x in src if not isinstance(x, int))
            grow = sum(x not in src for x in dst) - ends
            if live + grow > LIMIT:
                continue
            live += grow
            for x in src:
                uses[x] -= 1
            room[unit] -= 1
            slots -= cost
            done.add(i)
            ready[i] = cycle + LATENCY[name]
            order.append(i)
        cycle += 1
        assert cycle < 1000, "no schedule within the register limit"
    code[:] = [code[i] for i in order]
    print(f"{n} instructions, {cycle} cycles in the model", file=sys.stderr)


def flush():
    """Assigns registers and prints the collected instructions."""
    schedule()
    last = {}
    for i, (_, dst, src) in enumerate(code):
        for s in list(src) + dst:
            last[s] = i
    free, reg = list(range(30)), {SCALE: SCALE, SIGNS: SIGNS}
    for i, ((name, base), dst, src) in enumerate(code):
        s = [reg[x] for x in src]
        for x in dict.fromkeys(src):
            if last[x] == i and x in reg and not isinstance(x, int):
                free.append(reg[x])
        for x in dst:
            if x not in src:
                reg[x] = free.pop(0)
        d = [reg[x] for x in dst]
        if name == "ldp":
            print(f"\tFLDPQ {base}(R0), (F{d[0]}, F{d[1]})")
        elif name == "stp":
            print(f"\tFSTPQ (F{s[0]}, F{s[1]}), {base}(R0)")
        elif name == "rev64":
            print(f"\tVREV64 V{s[0]}.S4, V{d[0]}.S4")
        elif name in ("zip1", "zip2"):
            print(f"\tV{name.upper()} V{s[1]}.D2, V{s[0]}.D2, V{d[0]}.D2")
        elif name == "fmla":
            print(f"\tVFMLA V{s[1]}.S4, V{s[0]}.S4, V{d[0]}.S4")
        else:
            print(f"\tWORD ${base | s[1] << 16 | s[0] << 5 | d[0]:#010x} // {name} v{d[0]}.4s, v{s[0]}.4s, v{s[1]}.4s")
    code.clear()


n = int(sys.argv[1])
print(f'''// Code generated by csrc/gen.py {n}. DO NOT EDIT.

#include "textflag.h"

// func fwht{n}NEON(x *float32)
TEXT ·fwht{n}NEON(SB), NOSPLIT, $0-8
	MOVD x+0(FP), R0
	MOVD ${'0x3e0000003e000000' if n == 64 else '0x3d8000003d800000'}, R1 // 1/{8 if n == 64 else 16} twice
	VDUP R1, V{SCALE}.D2
	MOVD $0xbf8000003f800000, R1 // 1, -1
	VDUP R1, V{SIGNS}.D2''')
if n == 64:
    block64()
    flush()
else:
    print("\tMOVD $4, R2\n\nblock:")
    block64()
    flush()
    print("\tADD  $256, R0\n\tSUBS $1, R2\n\tBNE  block\n\tSUB  $1024, R0\n\tMOVD $8, R2\n\ncolumns:")
    combine()
    flush()
    print("\tADD  $32, R0\n\tSUBS $1, R2\n\tBNE  columns")
print("\tRET")
