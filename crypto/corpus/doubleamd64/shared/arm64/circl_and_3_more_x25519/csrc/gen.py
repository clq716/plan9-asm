#!/usr/bin/env python3
"""Prints ladderStep, double or diffAdd for Curve25519 as straight-line arm64 code.

usage: python3 csrc/gen.py ladderStep > ladderStep_arm64.s   (or double, diffAdd)

Each field operation is a coroutine that emits one carry chain at a time and
takes its registers from a common pool. In ladderStep two independent operations
are emitted alternately, so that the CPU finds enough parallel work in its
window (4% faster); double and diffAdd are bound by latency and faster without. Values
are four 64-bit limbs; 2^256 = 38 (mod 2^255-19) and R25 holds 38."""
import sys

class Asm:
    def __init__(s, fixed=()):
        s.out = []
        s.pool = [f'R{i}' for i in [*range(0, 18), *range(19, 27)] if f'R{i}' not in fixed]
        s.low = len(s.pool)
    def alloc(s, n=1):
        if len(s.pool) < n: raise RuntimeError('out of registers')
        r = [s.pool.pop(0) for _ in range(n)]
        s.low = min(s.low, len(s.pool))
        return r
    def free(s, *r):
        for x in r:
            assert x not in s.pool and x.startswith('R'), x
        s.pool += r
    def __call__(s, op, *a): s.out.append('\t' + op + ('\t' + ', '.join(a) if a else ''))
    def note(s, t): s.out.append('\n\t// ' + t)

class Mem:
    def __init__(s, base, off): s.base, s.off = base, off
    def at(s, i): return f'{s.off + 8*i}({s.base})'

C38 = 'R25'
SPILL = 6    # mul keeps its low limbs in registers while this many are free

def load(a, v):
    if isinstance(v, list): return v
    r = a.alloc(4)
    a('LDP', v.at(0), f'({r[0]}, {r[1]})'); a('LDP', v.at(2), f'({r[2]}, {r[3]})')
    return r

def store(a, v, r):
    a('STP', f'({r[0]}, {r[1]})', v.at(0)); a('STP', f'({r[2]}, {r[3]})', v.at(2))

def finish(a, r, dst):
    """Result r goes to memory, or stays in registers if dst is a list."""
    if isinstance(dst, list): dst[:] = r
    else:
        store(a, dst, r); a.free(*r)

def fold(a, l, top):
    a('MUL', C38, top, top)
    a('ADDS', top, l[0])
    for r in l[1:]: a('ADCS', 'ZR', r)
    a('CSEL', 'CS', C38, 'ZR', top)
    a('ADD', top, l[0]); a.free(top)

def reduce(a, l, h):
    t = a.alloc(4)
    for i in range(4): a('MUL', C38, h[i], t[i])
    for i in range(4):
        a('ADCS' if i else 'ADDS', t[i], l[i])
        a('UMULH', C38, h[i], h[i])
    a('ADC', 'ZR', h[3]); a.free(*t)
    yield
    a('ADDS', h[0], l[1]); a('ADCS', h[1], l[2]); a('ADCS', h[2], l[3]); a('ADC', 'ZR', h[3])
    a.free(*h[:3])
    yield
    fold(a, l, h[3])

def mul(a, dst, x, y, spill):
    """dst = x*y; low limbs may wait in memory at spill. y is read limb by limb."""
    x = load(a, x); lows = []
    for i in range(4):
        yi, *t = a.alloc(5)
        a('MOVD', y.at(i), yi)
        if i == 0:
            acc = a.alloc(4)
            for j in range(4): a('MUL', yi, x[j], acc[j])
            for j in range(3): a('UMULH', yi, x[j], t[j])
            a('UMULH', yi, x[3], yi)
            a('ADDS', t[0], acc[1]); a('ADCS', t[1], acc[2]); a('ADCS', t[2], acc[3]); a('ADC', 'ZR', yi)
        else:
            for j in range(4): a('MUL', yi, x[j], t[j])
            for j in range(4):
                a('ADCS' if j else 'ADDS', t[j], acc[j])
                a('UMULH', yi, x[j], t[j] if j < 3 else yi)
            a('ADC', 'ZR', yi)
            a('ADDS', t[0], acc[1]); a('ADCS', t[1], acc[2]); a('ADCS', t[2], acc[3]); a('ADC', 'ZR', yi)
        a.free(*t)
        lo = acc[0]; acc = acc[1:] + [yi]
        if i < 3 and (len(a.pool) < SPILL or None in lows):
            a('MOVD', lo, spill.at(i)); a.free(lo); lo = None
        lows.append(lo)
        if i < 3: yield 5
    a.free(*x)
    yield 3
    for i in range(3):
        if lows[i]: continue
        lows[i] = a.alloc()[0]
        if i == 0 and lows[1] is None:
            lows[1] = a.alloc()[0]
            a('LDP', spill.at(0), f'({lows[0]}, {lows[1]})')
        else: a('MOVD', spill.at(i), lows[i])
    yield 4
    yield from reduce(a, lows, acc)
    finish(a, lows, dst)

def sqr(a, dst, x):
    """dst = x^2: the six mixed products once, doubled, plus the four squares."""
    x = load(a, x)
    r = a.alloc(4); t = a.alloc(2)               # limbs 1-4
    a('MUL', x[0], x[1], r[0]); a('UMULH', x[0], x[1], r[1])
    a('MUL', x[0], x[2], t[0]); a('UMULH', x[0], x[2], r[2])
    a('MUL', x[0], x[3], t[1]); a('UMULH', x[0], x[3], r[3])
    a('ADDS', t[0], r[1]); a('ADCS', t[1], r[2]); a('ADC', 'ZR', r[3])
    a.free(*t)
    yield 4
    t = a.alloc(3); r += a.alloc(1)              # limb 5
    a('MUL', x[1], x[2], t[0]); a('UMULH', x[1], x[2], t[1])
    a('MUL', x[1], x[3], t[2]); a('UMULH', x[1], x[3], r[4])
    a('ADDS', t[1], t[2]); a('ADC', 'ZR', r[4])
    a('ADDS', t[0], r[2]); a('ADCS', t[2], r[3])
    a.free(*t)
    t = a.alloc(1); r += a.alloc(1)
    a('MUL', x[2], x[3], t[0]); a('UMULH', x[2], x[3], r[5])
    a('ADCS', t[0], r[4]); a('ADC', 'ZR', r[5])
    a.free(*t)
    yield 3
    l0, top, t = a.alloc(3)
    a('MUL', x[0], x[0], l0); a('UMULH', x[0], x[0], x[0])
    a('MUL', x[1], x[1], t); a('UMULH', x[1], x[1], x[1])
    a('LSR', '$63', r[5], top)                   # double without touching the flags
    for i in range(5, 0, -1): a('EXTR', '$63', r[i-1], r[i], r[i])
    a('LSL', '$1', r[0], r[0])
    a('ADDS', x[0], r[0])
    a('MUL', x[2], x[2], x[0]); a('UMULH', x[2], x[2], x[2])
    a('ADCS', t, r[1]); a('ADCS', x[1], r[2])
    a('MUL', x[3], x[3], x[1]); a('UMULH', x[3], x[3], x[3])
    a('ADCS', x[0], r[3]); a('ADCS', x[2], r[4]); a('ADCS', x[1], r[5]); a('ADC', x[3], top)
    a.free(t, *x)
    yield 4
    yield from reduce(a, [l0] + r[:3], r[3:] + [top])
    finish(a, [l0] + r[:3], dst)

def addsub(a, s, d, x, y):
    """s = x+y and d = x-y; a carry or borrow is worth 38 and is folded back twice."""
    x, y = load(a, x), load(a, y)
    q = a.alloc(4); t = a.alloc()[0]
    for i in range(4): a('ADCS' if i else 'ADDS', y[i], x[i], q[i])
    a('CSEL', 'CS', C38, 'ZR', t)
    for i in range(4): a('SBCS' if i else 'SUBS', y[i], x[i], x[i])
    a.free(*y); u = a.alloc()[0]
    a('CSEL', 'CC', C38, 'ZR', u)
    a('ADDS', t, q[0])
    for i in range(1, 4): a('ADCS', 'ZR', q[i])
    a('CSEL', 'CS', C38, 'ZR', t)
    a('SUBS', u, x[0])
    for i in range(1, 4): a('SBCS', 'ZR', x[i])
    a('CSEL', 'CC', C38, 'ZR', u)
    a('ADD', t, q[0]); a('SUB', u, x[0])
    a.free(t, u)
    finish(a, q, s); finish(a, x, d)

def suba24(a, e, f, S, T):
    """e = S-T and f = 121666*e + T for S = (x+z)^2, T = (x-z)^2.

    The subtraction cannot borrow a second time: that needs S < T-2p, so S < 38,
    so x+z <= 6 without a carry, and then (x-z)^2 <= S. Folding f once, after the
    addition, gives the same bytes as folding the product and the sum: a folded
    value is the integer itself below 2^256, else the representative >= 38."""
    x, y = load(a, S), load(a, T)
    k = a.alloc()[0]
    for i in range(4): a('SBCS' if i else 'SUBS', y[i], x[i], x[i])
    a('CSEL', 'CC', C38, 'ZR', k)
    a('SUBS', k, x[0]); a('SBCS', 'ZR', x[1]); a('SBCS', 'ZR', x[2]); a('SBC', 'ZR', x[3])
    a('MOVD', '$121666', k)
    r = a.alloc(4)
    for i in range(4): a('MUL', k, x[i], r[i])
    for i in range(4): a('ADCS' if i else 'ADDS', y[i], r[i])
    a('ADC', 'ZR', 'ZR', y[3])
    for i in range(3): a('UMULH', k, x[i], y[i])
    a('UMULH', k, x[3], k)
    a('ADDS', y[0], r[1]); a('ADCS', y[1], r[2]); a('ADCS', y[2], r[3]); a('ADC', y[3], k)
    a.free(*y)
    fold(a, r, k)
    finish(a, x, e); finish(a, r, f)

def schedule(a, ops, lanes):
    """ops: name -> (coroutine factory, dependencies), in order of preference.
    Keeps up to `lanes` operations in flight; an operation starts when all it
    depends on are finished."""
    waiting, active, done, last = list(ops), [], set(), ''
    while waiting or active:
        while len(active) < lanes:
            n = next((n for n in waiting if done.issuperset(ops[n][1])), None)
            if n is None: break
            waiting.remove(n); active.append([n, ops[n][0](), 13])
        moved = False
        for t in list(active):
            if len(a.pool) < t[2]: continue
            moved = True
            if t[0] != last: a.note(t[0])
            last = t[0]
            try: t[2] = next(t[1]) or 0
            except StopIteration: active.remove(t); done.add(t[0])
        if not moved: raise RuntimeError('out of registers')

def once(f, *args):
    f(*args); return; yield

W = [Mem('R0', 32*i) for i in range(5)]
FR = [Mem('RSP', 32*i) for i in range(6)]

def select(a, cond, x, y):
    for p, q in zip(x, y): a('CSEL', cond, p, q, p)

def ladderStep(a):
    A, B, C, D = [], [], [], []
    a('MOVD', 'w+0(FP)', 'R0'); a('MOVD', 'b+8(FP)', 'R1'); a('MOVD', '$38', C38)
    a('SUB', '$192', 'RSP')
    a.pool.remove('R1')
    a.note('A = x2+z2, B = x2-z2, C = x3+z3, D = x3-z3')
    addsub(a, W[1], B, W[1], W[2]); store(a, W[2], B)
    addsub(a, C, D, W[3], W[4]); store(a, W[3], C); store(a, W[4], D)
    a.note('(G, H) = b == 0 ? (A, B) : (C, D), chosen without a branch')
    A = load(a, W[1])
    a('CMP', '$0', 'R1'); a.free('R1')
    select(a, 'EQ', A + B, C + D)
    store(a, FR[0], A); store(a, FR[1], B); a.free(*A, *B, *C, *D)
    schedule(a, {
        'P = A*D': (lambda: mul(a, FR[2], W[1], W[4], FR[2]), []),
        'Q = C*B': (lambda: mul(a, FR[3], W[3], W[2], FR[3]), []),
        'S = G^2': (lambda: sqr(a, FR[0], FR[0]), []),
        'T = H^2': (lambda: sqr(a, FR[1], FR[1]), []),
        'P+Q, P-Q': (lambda: once(addsub, a, FR[2], FR[3], FR[2], FR[3]), ['P = A*D', 'Q = C*B']),
        'x3 = (P+Q)^2': (lambda: sqr(a, W[3], FR[2]), ['P+Q, P-Q']),
        'E = S-T, F = 121666*E+T': (lambda: once(suba24, a, FR[4], FR[5], FR[0], FR[1]), ['S = G^2', 'T = H^2']),
        'R = (P-Q)^2': (lambda: sqr(a, FR[3], FR[3]), ['P+Q, P-Q']),
        'z2 = E*F': (lambda: mul(a, W[2], FR[4], FR[5], W[2]), ['E = S-T, F = 121666*E+T']),
        'z3 = R*x1': (lambda: mul(a, W[4], FR[3], W[0], W[4]), ['R = (P-Q)^2']),
        'x2 = S*T': (lambda: mul(a, W[1], FR[0], FR[1], W[1]), ['E = S-T, F = 121666*E+T']),
    }, 2)
    a.out.append('')
    a('ADD', '$192', 'RSP')

def double(a):
    x, z = Mem('R0', 0), Mem('R1', 0)
    a.pool.remove('R1')
    a('MOVD', 'x+0(FP)', 'R0'); a('MOVD', 'z+8(FP)', 'R1'); a('MOVD', '$38', C38)
    a('SUB', '$64', 'RSP')
    a.note('A = x+z, B = x-z')
    addsub(a, A := [], B := [], x, z)
    schedule(a, {
        'S = A^2': (lambda: sqr(a, x, A), []),
        'T = B^2': (lambda: sqr(a, z, B), []),
        'E = S-T, F = 121666*E+T': (lambda: once(suba24, a, FR[0], FR[1], x, z), ['S = A^2', 'T = B^2']),
        'x = S*T': (lambda: mul(a, x, x, z, x), ['E = S-T, F = 121666*E+T']),
        'z = E*F': (lambda: mul(a, z, FR[0], FR[1], FR[0]), ['E = S-T, F = 121666*E+T']),
    }, 1)
    a.out.append('')
    a('ADD', '$64', 'RSP')

def diffAdd(a):
    a('MOVD', 'w+0(FP)', 'R0'); a('MOVD', 'b+8(FP)', 'R1'); a('MOVD', '$38', C38)
    a.pool.remove('R1')
    a.note('exchange (x1, z1) and (x2, z2) if b != 0, without a branch')
    a('CMP', '$0', 'R1'); a.free('R1')
    v = [load(a, m) for m in W[1:5]]
    t = a.alloc()[0]
    for p, q in ((0, 2), (1, 3)):
        for i in range(4):
            x, y = v[p][i], v[q][i]
            a('CSEL', 'EQ', x, y, t); a('CSEL', 'EQ', y, x, y); a('MOVD', t, x)
    a.free(t)
    store(a, W[3], v[2]); store(a, W[4], v[3]); a.free(*v[2], *v[3])
    a.note('A = x1+z1, B = x1-z1')
    B, P, Q = [], [], []
    addsub(a, W[1], B, v[0], v[1])
    schedule(a, {
        'M = B*mu': (lambda: mul(a, W[2], B, W[0], W[2]), []),
        'P = A+M, Q = A-M': (lambda: once(addsub, a, P, Q, W[1], W[2]), ['M = B*mu']),
        'R = P^2': (lambda: sqr(a, W[1], P), ['P = A+M, Q = A-M']),
        'V = Q^2': (lambda: sqr(a, W[2], Q), ['P = A+M, Q = A-M']),
        'x1 = R*z2': (lambda: mul(a, W[1], W[1], W[4], W[1]), ['R = P^2']),
        'z1 = V*x2': (lambda: mul(a, W[2], W[2], W[3], W[2]), ['V = Q^2']),
    }, 1)

FUNCS = {
    'ladderStep': (ladderStep, 'w *[5]Elt, b uint', 'w = (x1,x2,z2,x3,z3). Constant time: b only drives CSEL.'),
    'double': (double, 'x, z *Elt', '(x,z) = 2*(x,z), constant time.'),
    'diffAdd': (diffAdd, 'w *[5]Elt, b uint', 'w = (mu,x1,z1,x2,z2). Constant time: b only drives CSEL.'),
}

if __name__ == '__main__':
    name = sys.argv[1]
    f, params, doc = FUNCS[name]
    a = Asm(['R0', C38])
    f(a)
    print('// Code generated by csrc/gen.py. DO NOT EDIT.\n\n//go:build arm64\n\n#include "textflag.h"\n')
    print(f'// func {name}({params})\n// {doc}\n// R25 = 38.' + (' Two field operations at a time are interleaved chain by chain.' if name == 'ladderStep' else ''))
    print(f'TEXT ·{name}(SB), NOSPLIT, $0-16')
    print('\n'.join(a.out) + '\n\tRET')
