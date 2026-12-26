#!/usr/bin/env python3
# Origin: arithmetic and carry order after golang/go, src/crypto/internal/fips140/edwards25519/field/fe_generic.go (BSD-3-Clause).
# Origin: 2p bias and operation order after golang/crypto, curve25519/ladderstep_amd64.s (BSD-3-Clause).
"""Prints Curve25519 field arithmetic on five 51-bit limbs as straight-line arm64 code.

usage: python3 csrc/gen.py feMul | feSquare | mul | square [column order]
       python3 csrc/gen.py freeze
       python3 csrc/gen.py ladderstep [operation order [reserve window lookahead]]

Every operation is written down as a graph of steps on named values. A list
scheduler models the 920B (two multiplications and four integer operations per
cycle, latencies 3 for MUL/UMULH and 1-2 for the rest), issues the steps in the
order of their priority as soon as their operands are ready and no more than 26
values are live, and then registers are assigned. An ADDS/ADC pair is one step,
so no carry flag is live between steps.

The arithmetic is that of the amd64 originals (SUPERCOP amd64-51 and Go's
crypto/internal/fips140/edwards25519/field): products are summed exactly in 128
bits, so the order of the terms does not matter; the carry passes are reproduced
exactly, because they decide the limbs of the result."""
import sys

LAT = {'MUL': 3, 'UMULH': 3, 'MADD': 4, 'LDP': 4, 'LD': 4, 'ADD128': 2, 'CSEL5': 3}
PORT = {'MUL': 'm', 'UMULH': 'm', 'MADD': 'm', 'LDP': 'l', 'LD': 'l', 'ST': 's'}
WIDTH = {'m': 2, 'l': 2, 's': 1, 'i': 4}
POOL = [f'R{i}' for i in [*range(0, 18), *range(19, 27)]]
MASK = '$0x7ffffffffffff'
FORWARD = 5  # store to load forwarding


class Step:
    def __init__(s, op, dst, src, text, after):
        s.op, s.dst, s.src, s.text, s.after, s.key, s.group = op, dst, src, text, after, 0, 0


class Code:
    def __init__(s):
        s.steps, s.n, s.group = [], 0, 0
        s.stores, s.loads = {}, {}  # memory slot -> steps of its last store, loads since then

    def do(s, op, src, text, n=1, after=()):
        """text uses {d0}, {d1} for the results and {0}, {1}, ... for the operands"""
        d = []
        for _ in range(n):
            s.n += 1
            d.append(f'v{s.n}')
        st = Step(op, d, list(src), text, list(after))
        st.key, st.group = len(s.steps), s.group
        s.steps.append(st)
        return st, (d[0] if n == 1 else d)

    def val(s, *a, **k): return s.do(*a, **k)[1]

    # integer operations
    def mul(s, x, y): return s.val('MUL', [x, y], 'MUL\t{0}, {1}, {d0}')
    def umulh(s, x, y): return s.val('UMULH', [x, y], 'UMULH\t{0}, {1}, {d0}')
    def wide(s, x, y): return s.mul(x, y), s.umulh(x, y)
    def madd(s, x, y, z): return s.val('MADD', [x, y, z], 'MADD\t{0}, {2}, {1}, {d0}')   # x*y + z
    def add128(s, p, q): return tuple(s.val('ADD128', [p[0], q[0], p[1], q[1]], 'ADDS\t{0}, {1}, {d0}\n\tADC\t{2}, {3}, {d1}', 2))
    def add(s, x, y): return s.val('ADD', [x, y], 'ADD\t{0}, {1}, {d0}')
    def sub(s, x, y): return s.val('SUB', [x, y], 'SUB\t{1}, {0}, {d0}')                 # x - y
    def addtop(s, x, y): return s.val('ADD', [x, y], 'ADD\t{1}>>51, {0}, {d0}')          # x + y>>51
    def low(s, x): return s.val('AND', [x], f'AND\t{MASK}, {{0}}, {{d0}}')
    def top(s, x): return s.val('LSR', [x], 'LSR\t$51, {0}, {d0}')
    def shl(s, x, n): return s.val('LSL', [x], f'LSL\t${n}, {{0}}, {{d0}}')
    def subi(s, x, n): return s.val('SUB', [x], f'SUB\t${n}, {{0}}, {{d0}}')
    def bits51(s, p): return s.val('EXTR', p, 'EXTR\t$51, {0}, {1}, {d0}')                # (hi:lo) >> 51
    def const(s, c): return s.val('MOVD', [], f'MOVD\t${c}, {{d0}}')
    def arg(s, name): return s.val('LD', [], f'MOVD\t{name}, {{d0}}')

    # memory: a slot is (base, offset); base is a value or 'RSP'
    def load5(s, base, off):
        key = (base, off)
        after = [(t, FORWARD) for t in s.stores.get(key, [])]
        b = [base] if base != 'RSP' else []
        r = '{0}' if b else 'RSP'
        st1, (x0, x1) = s.do('LDP', b, f'LDP\t{off}({r}), ({{d0}}, {{d1}})', 2, after)
        st2, (x2, x3) = s.do('LDP', b, f'LDP\t{off + 16}({r}), ({{d0}}, {{d1}})', 2, after)
        st3, x4 = s.do('LD', b, f'MOVD\t{off + 32}({r}), {{d0}}', 1, after)
        s.loads.setdefault(key, []).extend([st1, st2, st3])
        return [x0, x1, x2, x3, x4]

    def store5(s, base, off, x):
        key = (base, off)
        after = [(t, 0) for t in s.loads.pop(key, []) + s.stores.get(key, [])]
        b = [base] if base != 'RSP' else []
        r = '{0}' if b else 'RSP'
        n = len(b)
        out = [s.do('ST', b + [x[0], x[1]], f'STP\t({{{n}}}, {{{n+1}}}), {off}({r})', 0, after)[0],
               s.do('ST', b + [x[2], x[3]], f'STP\t({{{n}}}, {{{n+1}}}), {off + 16}({r})', 0, after)[0],
               s.do('ST', b + [x[4]], f'MOVD\t{{{n}}}, {off + 32}({r})', 0, after)[0]]
        s.stores[key] = out

    def schedule(s, reserve):
        """Issues the steps by priority as soon as they can run; the group with the
        oldest unissued step may use all registers, the others leave `reserve` free."""
        left = sorted(s.steps, key=lambda t: t.key)
        uses = {}
        for st in left:
            for v in set(st.src):
                uses[v] = uses.get(v, 0) + 1
        ready, issued, live, out, cycle, idle = {}, {}, set(), [], 0, 0
        while left:
            free, oldest, moved = dict(WIDTH), left[0].group, False
            window = []
            for st in left:
                if st.group not in window:
                    window.append(st.group)
                    if len(window) == s.window:
                        break
            for st in left[:s.lookahead]:
                if st.group not in window:
                    continue
                if any(ready.get(v, 1e9) > cycle for v in st.src):
                    continue
                if any(t not in issued or issued[t] + d > cycle for t, d in st.after):
                    continue
                port, cost = PORT.get(st.op, 'i'), 2 if st.op == 'ADD128' else 1
                if free[port] < cost or port in 'mi' and free['i'] < cost:
                    continue
                dies = sum(uses[v] == 1 for v in set(st.src))
                grow = len(st.dst) - dies
                if grow > 0 and len(live) + grow > len(POOL) - (0 if st.group == oldest and idle > 3 else reserve if st.group != oldest else 0):
                    continue
                free[port] -= cost
                if port == 'm':
                    free['i'] -= cost
                for v in st.dst:
                    ready[v] = cycle + LAT.get(st.op, 1)
                    live.add(v)
                for v in set(st.src):
                    uses[v] -= 1
                    if not uses[v]:
                        live.discard(v)
                issued[st] = cycle
                left.remove(st)
                out.append(st)
                moved = True
            idle = 0 if moved else idle + 1
            if idle > 200:
                raise RuntimeError('scheduler is stuck')
            cycle += 1
        s.cycles = cycle
        return out

    def emit(s, reserve=6, window=2, lookahead=1000):
        s.window, s.lookahead = window, lookahead
        order = s.schedule(reserve)
        last = {}
        for i, st in enumerate(order):
            for v in st.src:
                last[v] = i
        reg, pool, lines = {}, list(POOL), []
        for i, st in enumerate(order):
            r = [reg[v] for v in st.src]
            dead = [v for v in dict.fromkeys(st.src) if last[v] == i]
            d = {}
            if st.op == 'CSEL5':  # several instructions: no result may take an operand's register
                for k, v in enumerate(st.dst):
                    d[f'd{k}'] = reg[v] = pool.pop(0)
                pool = [reg[v] for v in dead] + pool
            elif st.op == 'ADD128':  # ADDS must not overwrite an operand of ADC
                early = [v for v in dead if v not in st.src[2:]]
                pool = [reg[v] for v in early] + pool
                d['d0'] = reg[st.dst[0]] = pool.pop(0)
                pool = [reg[v] for v in dead if v not in early] + pool
                d['d1'] = reg[st.dst[1]] = pool.pop(0)
            else:
                pool = [reg[v] for v in dead] + pool
                for k, v in enumerate(st.dst):
                    d[f'd{k}'] = reg[v] = pool.pop(0)
            for v in st.dst:
                if v not in last:
                    raise RuntimeError('unused value: ' + st.text)
            lines.append('\t' + st.text.format(*r, **d))
        return '\n'.join(lines)


# Field operations on lists of five limb values.

def columns(c, terms):
    """exact 128-bit sum of the products"""
    r = None
    for x, y in terms:
        p = c.wide(x, y)
        r = p if r is None else c.add128(r, p)
    return r


def mul(c, a, b, k19, order=None):
    """five 128-bit columns of a*b with 2^255 = 19, computed in the given order;
    a limb of a times 19 is formed when a column first needs it"""
    a19, r = {}, [None] * 5
    def lim(i, k):
        if i <= k:
            return a[i]
        if i not in a19:
            a19[i] = c.mul(a[i], k19)
        return a19[i]
    for k in order or ORDER:
        r[k] = columns(c, [(lim(i, k), b[(k - i) % 5]) for i in range(5)])
    return r


def square(c, l, k19, order=None):
    """the same columns with each mixed product once, doubled through one factor"""
    l0, l1, l2, l3, l4 = l
    memo = {}
    def v(name):
        if name not in memo:
            memo[name] = {'d0': lambda: c.shl(l0, 1), 'd1': lambda: c.shl(l1, 1), 'd2': lambda: c.shl(l2, 1),
                          'e3': lambda: c.mul(l3, k19), 'e4': lambda: c.mul(l4, k19), 'f4': lambda: c.shl(v('e4'), 1)}[name]()
        return memo[name]
    terms = {
        4: lambda: [(v('d0'), l4), (v('d1'), l3), (l2, l2)],
        3: lambda: [(v('d0'), l3), (v('d1'), l2), (l4, v('e4'))],
        2: lambda: [(v('d0'), l2), (l1, l1), (l3, v('f4'))],
        1: lambda: [(v('d0'), l1), (l2, v('f4')), (l3, v('e3'))],
        0: lambda: [(l0, l0), (l1, v('f4')), (v('d2'), v('e3'))],
    }
    r = [None] * 5
    for k in order or ORDER:
        r[k] = columns(c, terms[k]())
    return r


def reduce(c, r, k19, sequential):
    """Both originals first move bits 51 and up of every column to the next limb
    at once. Then Go's field package carries once more at once; SUPERCOP carries
    from limb 0 to limb 4 one after the other."""
    hi = [c.bits51(p) for p in r]
    lo = [c.low(p[0]) for p in r]
    x = [c.madd(hi[4], k19, lo[0])] + [c.add(lo[k], hi[k - 1]) for k in range(1, 5)]
    if sequential:
        for k in range(1, 5):
            x[k] = c.addtop(x[k], x[k - 1])
        return [c.madd(c.top(x[4]), k19, c.low(x[0]))] + [c.low(x[k]) for k in range(1, 5)]
    m = [c.low(v) for v in x]
    return [c.madd(c.top(x[4]), k19, m[0])] + [c.addtop(m[k], x[k - 1]) for k in range(1, 5)]


def add(c, x, y): return [c.add(p, q) for p, q in zip(x, y)]


def sub(c, x, y):
    """x + 2p - y, limb by limb, as SUPERCOP does it (2p = 2^52-38, 2^52-2, ...)"""
    k = c.const('0xffffffffffffe')
    d = [c.sub(c.add(p, k), q) for p, q in zip(x, y)]
    d[0] = c.subi(d[0], 36)
    return d


def mul121666(c, x, y):
    """121666*x + y: SUPERCOP multiplies by 121666*2^13, keeps the low word >> 13
    as the low 51 bits and passes the high word to the next limb."""
    k = c.const('996687872')
    lo = [c.val('LSR', [c.mul(v, k)], 'LSR\t$13, {0}, {d0}') for v in x]
    hi = [c.umulh(v, k) for v in x]
    k19 = c.const('19')
    z = [c.madd(hi[4], k19, lo[0])] + [c.add(lo[i], hi[i - 1]) for i in range(1, 5)]
    return add(c, z, y)


def part(c, f):
    lo = len(c.steps)
    c.group += 1
    f()
    return lo, len(c.steps)


def single(name, sq, seq):
    c = Code()
    elt = '*Element' if name.startswith('fe') else '*[5]uint64'
    names = (['out', 'a', 'b'] if elt == '*Element' else ['dest', 'a', 'b']) if not sq else (['out', 'a'] if elt == '*Element' else ['out', 'in'])
    pa = c.arg(f'{names[1]}+8(FP)')
    pb = None if sq else c.arg(f'{names[2]}+16(FP)')
    k19 = c.const(19)
    x = c.load5(pa, 0)
    r = square(c, x, k19) if sq else mul(c, x, c.load5(pb, 0), k19)
    c.store5(c.arg(f'{names[0]}+0(FP)'), 0, reduce(c, r, k19, seq))
    body = c.emit()
    what = f'{names[0]} = {names[1]}^2' if sq else f'{names[0]} = {names[1]}*{names[2]}'
    carry = 'two carry passes over all limbs at once, as Go\'s field package' if not seq else 'one pass over all limbs at once, then one carry from limb 0 to 4, as SUPERCOP'
    return (f'// func {name}({", ".join(names)} {elt})\n// {what} modulo 2^255-19; {carry}.\n'
            f'TEXT ·{name}(SB), NOSPLIT, $0-{8 * len(names)}\n{body}\n\tRET', c.cycles)


def ladderstep(variant):
    """w = (x1, x2, z2, x3, z3): doubling of (x2, z2) and differential addition into
    (x3, z3), operation by operation as SUPERCOP's ladderstep."""
    c = Code()
    w = c.arg('inout+0(FP)')
    T6, T7, T8, T9 = [('RSP', 8 + 40 * i) for i in range(4)]
    X1, X2, Z2, X3, Z3 = [(w, 40 * i) for i in range(5)]
    def ld(s): return c.load5(*s)
    def st(s, x): c.store5(*s, x)
    def k19(): return c.const(19)
    def sq(s, x): st(s, reduce(c, square(c, x, k := k19()), k, True))
    def mu(s, x, y): st(s, reduce(c, mul(c, x, y, k := k19()), k, True))
    ops = {
        'T7 = (x2-z2)^2': lambda: sq(T7, sub(c, ld(X2), ld(Z2))),
        'T6 = (x2+z2)^2': lambda: sq(T6, add(c, ld(X2), ld(Z2))),
        'T9 = (x3+z3)*(x2-z2)': lambda: mu(T9, add(c, ld(X3), ld(Z3)), sub(c, ld(X2), ld(Z2))),
        'T8 = (x3-z3)*(x2+z2)': lambda: mu(T8, sub(c, ld(X3), ld(Z3)), add(c, ld(X2), ld(Z2))),
        'x3 = (T8+T9)^2': lambda: sq(X3, add(c, ld(T8), ld(T9))),
        'z3 = (T8-T9)^2*x1': lambda: mu(Z3, reduce(c, square(c, sub(c, ld(T8), ld(T9)), k := k19()), k, True), ld(X1)),
        'x2 = T6*T7': lambda: mu(X2, ld(T6), ld(T7)),
        'z2 = (121666*T5+T7)*T5, T5 = T6-T7': lambda: (t5 := sub(c, ld(T6), ld(T7)), mu(Z2, mul121666(c, t5, ld(T7)), t5)),
    }
    names = list(ops)
    for i in variant:
        part(c, ops[names[int(i)]])
    body = c.emit(*RW)
    return (f'// func ladderstep(inout *[5][5]uint64)\n// ' + '\n// '.join(l.strip() for l in ladderstep.__doc__.strip().splitlines()) + '\n'
            f'// Frame: T6, T7, T8, T9 at 8, 48, 88 and 128(RSP).\n'
            f'TEXT ·ladderstep(SB), NOSPLIT, $160-8\n{body}\n\tRET', c.cycles)


def freeze():
    """The canonical representative below p, as Go's field package computes it in
    reduce: one carry from all limbs at once, then v + 19 >= 2^255 decides whether
    v or v + 19 - 2^255 is the result. Both are carried from limb 0 to limb 4 at
    the same time; the carry out of the second chain makes the choice."""
    c = Code()
    p = c.arg('inout+0(FP)')
    k19 = c.const(19)
    x = c.load5(p, 0)
    m = [c.low(v) for v in x]
    x = [c.madd(c.top(x[4]), k19, m[0])] + [c.addtop(m[k], x[k - 1]) for k in range(1, 5)]
    y = [c.val('ADD', [x[0]], 'ADD\t$19, {0}, {d0}')]
    z = [x[0]]
    for k in range(1, 5):
        y.append(c.addtop(x[k], y[k - 1]))
        z.append(c.addtop(x[k], z[k - 1]))
    r = c.val('CSEL5', y + z, 'TST\t$(1<<51), {4}\n' + '\n'.join(f'\tCSEL\tNE, {{{k}}}, {{{k + 5}}}, {{d{k}}}' for k in range(5)), 5)
    c.store5(p, 0, [c.low(v) for v in r])
    body = c.emit()
    return (f'// func freeze(inout *[5]uint64)\n// ' + '\n// '.join(l.strip() for l in freeze.__doc__.strip().splitlines()) + '\n'
            f'TEXT ·freeze(SB), NOSPLIT, $0-8\n{body}\n\tRET', c.cycles)


RW = (4, 2, 80)  # registers left to the oldest operation, operations in flight, steps looked ahead
ORDER = [4, 0, 1, 2, 3]
if __name__ == '__main__':
    if len(sys.argv) > 3:
        RW = tuple(int(x) for x in sys.argv[3:])
    name = sys.argv[1]
    if len(sys.argv) > 2 and name != 'ladderstep':  # another order of the columns, for comparisons
        ORDER = [int(x) for x in sys.argv[2]]
    if name == 'freeze':
        text, cycles = freeze()
    elif name == 'ladderstep':
        text, cycles = ladderstep(sys.argv[2] if len(sys.argv) > 2 else '01234567')
    else:
        text, cycles = single(name, 'quare' in name, not name.startswith('fe'))
    print('// Code generated by csrc/gen.py. DO NOT EDIT.\n\n//go:build arm64\n\n#include "textflag.h"\n')
    print(text)
    print(name, cycles, 'cycles in the model', file=sys.stderr)
