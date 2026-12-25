#!/usr/bin/env python3
"""Prints addMulVVW<bits>_arm64.s: z += x*y for a fixed number of words, straight-line, constant time.

usage: gen.py <bits> <form> <block,block,...> <registers> <weight of multiplications> <weight of loads>

The words are cut into blocks. In each block one carry chain adds the low and the high halves of the
products (and the carry word of the block before), a second chain adds z (form P); form Z adds z first.
A list scheduler mixes multiplications, loads and stores into the chains. The last three arguments
steer it; they were chosen by measuring about 60 schedules per size on a Kunpeng 920B."""
import re, sys

POOL = [f"R{i}" for i in range(27) if i != 18]
LIMIT = dict(I=4, M=2, F=2, L=2, S=2, W=6)  # per cycle: integer operations, multiplications, flag users, loads, stores, all
USE = dict(M="MIW", F="FIW", A="IW", L="LW", S="SW")
LATENCY = dict(M=3, F=1, A=1, L=4, S=0)

class Op:
    def __init__(self, unit, text, w, r, chain):
        self.unit, self.text, self.w, self.r, self.chain = unit, text, w, r, chain

def program(n, blocks, form):
    """{=v} in a text is a result, {v} an operand"""
    ops = []
    def add(unit, text, chain=None):
        ops.append(Op(unit, text, re.findall(r"\{=(\w+)\}", text), re.findall(r"\{(\w+)\}", text), chain))
    for a, off in (("z", 0), ("x", 8), ("y", 16)):
        add("L", f"MOVD\t{a}+{off}(FP), {{={a}}}")
    first, carry, chain = 0, None, 0
    for size in blocks:
        words, last = range(first, first + size), first + size - 1
        for i in words[::2]:
            add("L", f"LDP\t{i*8}({{x}}), ({{=x{i}}}, {{=x{i+1}}})")
        for i in words:
            add("M", f"MUL\t{{x{i}}}, {{y}}, {{=l{i}}}")
            add("M", f"UMULH\t{{x{i}}}, {{y}}, {{=h{i}}}")
        for i in words[::2]:
            add("L", f"LDP\t{i*8}({{z}}), ({{=z{i}}}, {{=z{i+1}}})")
        begin = first if carry else first + 1  # without a carry word the first low half needs no addition
        with_z = lambda src, dst: [add("F", f"{'ADDS' if i == first else 'ADCS'}\t{{{src(i)}}}, {{z{i}}}, {{={dst}{i}}}", chain) for i in words]
        with_h = lambda src, dst: [add("F", f"{'ADDS' if i == begin else 'ADCS'}\t{{{f'h{i-1}' if i > first else carry}}}, {{{src}{i}}}, {{={dst}{i}}}", chain) for i in range(begin, last + 1)]
        chain += 1
        if form == "P": with_h("l", "s")
        else: with_z(lambda i: f"l{i}", "s")
        add("A", f"ADC\tZR, {{h{last}}}, {{=t{last}}}", chain)
        chain += 1
        if form == "P": with_z(lambda i: f"s{i}" if i >= begin else f"l{i}", "r")
        else: with_h("s", "r")
        add("A", f"ADC\tZR, {{t{last}}}, {{=c{last}}}", chain)
        for i in words[::2]:
            add("S", f"STP\t({{{f'r{i}' if form == 'P' or i >= begin else f's{i}'}}}, {{r{i+1}}}), {i*8}({{z}})")
        carry, first = f"c{last}", first + size
    add("S", f"MOVD\t{{{carry}}}, c+24(FP)")
    return ops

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

def allocate(ops, order):
    last = {r: k for k, i in enumerate(order) for r in ops[i].r}
    reg, free, out = {}, list(POOL), []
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

if __name__ == "__main__":
    bits, form, blocks, registers, wm, wl = int(sys.argv[1]), sys.argv[2], [int(b) for b in sys.argv[3].split(",")], *map(int, sys.argv[4:7])
    ops = program(bits // 64, blocks, form)
    body = allocate(ops, schedule(ops, registers, dict(M=wm, L=wl)))
    print(f"""// Code generated by csrc/gen.py {' '.join(sys.argv[1:])}. DO NOT EDIT.

#include "textflag.h"

// func addMulVVW{bits}(z, x *uint, y uint) (c uint)
//
// Adds x*y to the {bits // 64} words of z and returns the carry word. No branches, no addresses that depend on data.
TEXT ·addMulVVW{bits}(SB), NOSPLIT, $0-32""")
    print("\n".join(body))
    print("\tRET")
