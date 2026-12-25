#!/usr/bin/env python3
"""Prints <func>_arm64.s of math/big for addMulVVW (z += x*y), addMulVVWW (z = x + y*m + a) or mulAddVWW (z = x*y + r).

usage: gen.py <func> [<registers> <weight of multiplications> <weight of loads>] [ma]

Blocks of 1, 2 and 4 words take care of len(z)%8, then a loop does 8 words per pass. In each block the low halves
of the products are added to z in one carry chain. A second chain adds the high halves, shifted by one word, and the
carry word of the block before. So the carry between blocks passes through one chain only and the chains overlap.
A list scheduler mixes multiplications, loads and stores into the chains. "ma": the parameters of mulAddVWW are
called m and a instead of y and r."""
import re, sys

N, C, Z, X, M, Y = "R0", "R1", "R2", "R3", "R4", "R5"  # count, carry word, pointers, multiplier
LIMIT = dict(I=4, M=2, F=2, L=2, S=2, W=6)  # per cycle: integer operations, multiplications, flag users, loads, stores, all
USE = dict(M="MIW", F="FIW", A="IW", L="LW", S="SW")
LATENCY = dict(M=3, F=1, A=1, L=4, S=0)

class Op:
    def __init__(self, unit, text, w, r, chain):
        self.unit, self.text, self.w, self.r, self.chain = unit, text, w, r, chain

def block(func, k):
    """{=v} in a text is a result, {v} an operand"""
    ops = []
    def add(unit, text, chain=None):
        ops.append(Op(unit, text, re.findall(r"\{=(\w+)\}", text), re.findall(r"\{(\w+)\}", text), chain))
    factor, addend = {"addMulVVW": (X, Z), "addMulVVWW": (Y, X), "mulAddVWW": (X, None)}[func]
    def load(name, ptr):
        for i in range(0, k, 2):
            add("L", f"LDP\t{i*8}({ptr}), ({{={name}{i}}}, {{={name}{i+1}}})" if k > 1 else f"MOVD\t({ptr}), {{={name}0}}")
    load("x", factor)
    for i in range(k):
        add("M", f"MUL\t{{x{i}}}, {M}, {{=l{i}}}")
        add("M", f"UMULH\t{{x{i}}}, {M}, {{=h{i}}}")
    low, top = "l", f"h{k-1}"
    if addend:
        load("z", addend)
        for i in range(k):
            add("F", f"{'ADCS' if i else 'ADDS'}\t{{l{i}}}, {{z{i}}}, {{=s{i}}}", 1)
        add("A", f"ADC\tZR, {{h{k-1}}}, {{=t}}", 1)
        low, top = "s", "t"
    for i in range(k):
        add("F", f"{'ADCS' if i else 'ADDS'}\t{f'{{h{i-1}}}' if i else C}, {{{low}{i}}}, {{=r{i}}}", 2)
    add("A", f"ADC\tZR, {{{top}}}, {C}", 2)
    for i in range(0, k, 2):
        add("S", f"STP\t({{r{i}}}, {{r{i+1}}}), {i*8}({Z})" if k > 1 else f"MOVD\t{{r0}}, ({Z})")
    return ops, [f"\tADD\t${8*k}, {p}, {p}" for p in dict.fromkeys(p for p in (factor, addend, Z) if p)]

def schedule(ops, registers, weight):
    n, writer, flags, pred, succ = len(ops), {}, None, [[] for _ in ops], [[] for _ in ops]
    for j, o in enumerate(ops):
        pred[j] = [(writer[r], LATENCY[ops[writer[r]].unit]) for r in o.r]
        for r in o.w:
            writer[r] = j
        if o.chain:  # everything that uses the flags stays in order
            if flags is not None:
                pred[j].append((flags, 1 if ops[flags].chain == o.chain else 0))
            flags = j
        for i, l in pred[j]:
            succ[i].append((j, l))
    height = [0] * n
    for i in reversed(range(n)):
        height[i] = max([LATENCY[ops[i].unit]] + [height[j] + l for j, l in succ[i]])
    prio = [height[i] + weight.get(ops[i].unit, 0) for i in range(n)]
    left, live, start, order, t = {}, set(), [None] * n, [], 0
    for o in ops:
        for r in o.r:
            left[r] = left.get(r, 0) + 1
    while len(order) < n:
        room, again = dict(LIMIT), True
        while again:
            again = False
            ready = [i for i in range(n) if start[i] is None and all(start[p] is not None and start[p] + l <= t for p, l in pred[i])]
            for i in sorted(ready, key=lambda i: -prio[i]):
                o = ops[i]
                freed = {r for r in o.r if left[r] == o.r.count(r)}
                if any(room[u] <= 0 for u in USE[o.unit]) or len(live) - len(freed) + len(o.w) > registers and len(o.w) > len(freed):
                    continue
                for u in USE[o.unit]:
                    room[u] -= 1
                for r in o.r:
                    left[r] -= 1
                live = live - freed | set(o.w)
                start[i], again = t, True
                order.append(i)
                break
        t += 1
        if t > 1000:
            raise SystemExit("no schedule with so few registers")
    return order

def allocate(ops, order, func):
    used = (N, C, Z, X, M) + ((Y,) if func == "addMulVVWW" else ())
    last = {r: k for k, i in enumerate(order) for r in ops[i].r}
    reg, free, out = {}, [f"R{i}" for i in range(27) if i != 18 and f"R{i}" not in used], []
    for k, i in enumerate(order):
        o = ops[i]
        names = {r: reg[r] for r in o.r}
        for r in dict.fromkeys(o.r):
            if last[r] == k:
                free.append(reg.pop(r))
        for r in o.w:
            reg[r] = names["=" + r] = free.pop()
        out.append("\t" + re.sub(r"\{(=?\w+)\}", lambda m: names[m[1]], o.text))
    return out

def text(func, registers=20, wm=0, wl=0, ma=False):
    def code(k):
        ops, end = block(func, k)
        return allocate(ops, schedule(ops, registers, dict(M=wm, L=wl)), func) + end
    head = {"addMulVVW": ("z, x []Word, y Word", 64, [("x_base+24", X), ("y+48", M)], "c+56", "Adds x*y to z"),
            "addMulVVWW": ("z, x, y []Word, m, a Word", 96, [("x_base+24", X), ("y_base+48", Y), ("m+72", M), ("a+80", C)], "c+88", "Sets z = x + y*m + a"),
            "mulAddVWW": ("z, x []Word, m, a Word", 72, [("x_base+24", X), ("m+48", M), ("a+56", C)], "c+64", "Sets z = x*m + a") if ma else
                         ("z, x []Word, y, r Word", 72, [("x_base+24", X), ("y+48", M), ("r+56", C)], "c+64", "Sets z = x*y + r")}[func]
    out = [f"\tMOVD\t{a}(FP), {r}" for a, r in [("z_len+8", N)] + head[2] + [("z_base+0", Z)]]
    if func == "addMulVVW":
        out.append(f"\tMOVD\tZR, {C}")
    for i, (k, nxt) in enumerate(((1, "two"), (2, "four"), (4, "eight"))):
        out += [f"\tTBZ\t${i}, {N}, {nxt}"] + code(k) + [f"{nxt}:"]
    out += [f"\tLSR\t$3, {N}, {N}", f"\tCBZ\t{N}, done", "\tPCALIGN\t$32", "loop:"] + code(8) + [f"\tSUB\t$1, {N}, {N}", f"\tCBNZ\t{N}, loop", "done:", f"\tMOVD\t{C}, {head[3]}(FP)", "\tRET"]
    return head, out

if __name__ == "__main__":
    func, args = sys.argv[1], sys.argv[2:]
    head, out = text(func, *map(int, [a for a in args if a != "ma"]), ma="ma" in args)
    print(f"""// Code generated by csrc/gen.py {' '.join(sys.argv[1:])}. DO NOT EDIT.

#include "textflag.h"

// func {func}({head[0]}) (c Word)
//
// {head[4]} and returns the carry word.
TEXT ·{func}(SB), NOSPLIT, $0-{head[1]}""")
    print("\n".join(out))
