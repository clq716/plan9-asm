#!/usr/bin/env python3
"""Generates 4x64-bit Montgomery multiplication, squaring and reduction for arm64.

usage: python3 csrc/gen.py mul carry|nocarry   (gfpMul)
       python3 csrc/gen.py sqr                 (gfpSqr: n squarings)
       python3 csrc/gen.py frommont            (gfpFromMont)

Written for this port from the definition of Montgomery multiplication.
The product a*b (or a*a) is computed row by row; the low half is reduced in a
four-word window with the reduction digits taken two at a time,
m0 + m1*2^64 = (t0 + t1*2^64) * np mod 2^128, so that the second digit does not
wait for the first one's products; then the high half is added and p is
subtracted once if that does not borrow. The modulus and np come from the
package's own ·p2 and ·np. Everything is straight-line code without branches
or loads that depend on the data.

Option nosched (used for gfpMul) keeps the construction order: each row's
MUL/UMULH directly before its carry chains, which measured best on the Kunpeng
920B. Without it a small list scheduler orders the instructions (two multipliers
and two flag-setting adders, at most three of both per cycle, MUL/UMULH latency
3); carry chains stay contiguous in program order because they share the flags.
Registers are allocated in program order. Options: one (one reduction digit at
a time), nocmp, name=X; mul2 is an experimental order.
"""
import sys

REGS = [f'R{i}' for i in [*range(0, 18), *range(19, 27)]]

MULOPS = {'MUL', 'UMULH', 'MADD'}
LAT = {'MUL': 3, 'UMULH': 3, 'MADD': 3, 'LDP': 4, 'MOVD': 4, 'STP': 1}


class Val:
    __slots__ = ('name', 'node', 'uses', 'reg', 'fixed')

    def __init__(s, name):
        s.name, s.node, s.uses, s.reg, s.fixed = name, None, [], None, None

    def __repr__(s):
        return s.name


class Node:
    def __init__(s, op, dst, src, fin, fout, text):
        s.op, s.dst, s.src, s.fin, s.fout, s.text = op, dst, src, fin, fout, text
        s.chain = None
        s.idx = 0
        s.succ = []    # (node, latency)
        s.pred = []
        s.height = 0
        s.earliest = 0
        if op in MULOPS:
            s.unit = 'mul'
        elif op in ('LDP', 'MOVD'):
            s.unit = 'load'
        elif op == 'STP':
            s.unit = 'store'
        elif fout:
            s.unit = 'flag'
        else:
            s.unit = 'alu'


class G:
    def __init__(s):
        s.nodes, s.n = [], 0
        s.cur = None      # open chain while building

    def val(s, name=None):
        s.n += 1
        return Val(name or f'v{s.n}')

    def emit(s, op, dst, src, text, fin=False, fout=False):
        nd = Node(op, dst, src, fin, fout, text)
        for v in dst:
            if v is not None:
                v.node = nd
        for v in src:
            if isinstance(v, Val):
                v.uses.append(nd)
        if fin or fout:
            if s.cur is None:
                raise RuntimeError('flag op outside a chain: ' + op)
            nd.chain = s.cur
            s.cur.append(nd)
        nd.idx = len(s.nodes)
        s.nodes.append(nd)
        return nd

    # ---- chains
    def begin(s):
        s.cur = []

    def end(s):
        c, s.cur = s.cur, None
        return c

    # ---- operations (Plan 9 operand order is generated in the text)
    def mul(s, a, b, name=None):
        d = s.val(name)
        s.emit('MUL', [d], [a, b], 'MUL\t{1}, {0}, {d0}')
        return d

    def umulh(s, a, b, name=None):
        d = s.val(name)
        s.emit('UMULH', [d], [a, b], 'UMULH\t{1}, {0}, {d0}')
        return d

    def add(s, a, b):
        d = s.val()
        s.emit('ADD', [d], [a, b], 'ADD\t{1}, {0}, {d0}')
        return d

    def adds(s, a, b, keep=True):   # d = a + b, sets carry
        d = s.val() if keep else None
        s.emit('ADDS', [d], [a, b], 'ADDS\t{1}, {0}, {d0}', fout=True)
        return d

    def adcs(s, a, b, keep=True):
        d = s.val() if keep else None
        s.emit('ADCS', [d], [a, b], 'ADCS\t{1}, {0}, {d0}', fin=True, fout=True)
        return d

    def adc(s, a, b):
        d = s.val()
        s.emit('ADC', [d], [a, b], 'ADC\t{1}, {0}, {d0}', fin=True)
        return d

    def subs(s, a, b, keep=True):   # d = a - b
        d = s.val() if keep else None
        s.emit('SUBS', [d], [a, b], 'SUBS\t{1}, {0}, {d0}', fout=True)
        return d

    def sbcs(s, a, b, keep=True):
        d = s.val() if keep else None
        s.emit('SBCS', [d], [a, b], 'SBCS\t{1}, {0}, {d0}', fin=True, fout=True)
        return d

    def cmp1(s, a):                 # carry = a != 0
        s.emit('CMP', [], [a], 'CMP\t$1, {0}', fout=True)

    def csel(s, cond, a, b, fixed=None):   # d = cond ? a : b
        d = s.val()
        d.fixed = fixed
        s.emit('CSEL', [d], [a, b], 'CSEL\t' + cond + ', {0}, {1}, {d0}', fin=True)
        return d

    def lsl1(s, a):
        d = s.val()
        s.emit('LSL', [d], [a], 'LSL\t$1, {0}, {d0}')
        return d

    def lsr63(s, a):
        d = s.val()
        s.emit('LSR', [d], [a], 'LSR\t$63, {0}, {d0}')
        return d

    def extr63(s, hi, lo):          # d = hi<<1 | lo>>63
        d = s.val()
        s.emit('EXTR', [d], [lo, hi], 'EXTR\t$63, {0}, {1}, {d0}')
        return d

    def ldp(s, addr, base=None, names=(None, None)):
        a, b = s.val(names[0]), s.val(names[1])
        src = [base] if base is not None else []
        s.emit('LDP', [a, b], src, 'LDP\t' + addr + ', ({d0}, {d1})')
        return a, b

    def movd(s, addr, name=None):
        d = s.val(name)
        s.emit('MOVD', [d], [], 'MOVD\t' + addr + ', {d0}')
        return d

    def stp(s, a, b, base, off):
        s.emit('STP', [], [a, b, base], 'STP\t({0}, {1}), ' + str(off) + '({2})')


# ------------------------------------------------------------------ arithmetic

def product(g, a, b):
    """8-word a*b, row by row: list of 8 values"""
    acc = []
    for j in range(4):
        L = [g.mul(a[i], b[j]) for i in range(4)]
        H = [g.umulh(a[i], b[j]) for i in range(4)]
        if j == 0:
            acc = [L[0]]
            g.begin()
            acc.append(g.adds(L[1], H[0]))
            acc.append(g.adcs(L[2], H[1]))
            acc.append(g.adcs(L[3], H[2]))
            acc.append(g.adc(H[3], 'ZR'))
            g.end()
            continue
        g.begin()
        acc[j] = g.adds(acc[j], L[0])
        acc[j + 1] = g.adcs(acc[j + 1], L[1])
        acc[j + 2] = g.adcs(acc[j + 2], L[2])
        acc[j + 3] = g.adcs(acc[j + 3], L[3])
        top = g.adc(H[3], 'ZR')
        g.end()
        g.begin()
        acc[j + 1] = g.adds(acc[j + 1], H[0])
        acc[j + 2] = g.adcs(acc[j + 2], H[1])
        acc[j + 3] = g.adcs(acc[j + 3], H[2])
        acc.append(g.adc(top, 'ZR'))
        g.end()
    return acc


def square(g, x):
    """8-word x*x: cross products once, doubled with EXTR, then the squares"""
    c = {}
    for (i, j) in [(0, 1), (0, 2), (0, 3), (1, 2), (1, 3), (2, 3)]:
        c[i, j] = (g.mul(x[i], x[j]), g.umulh(x[i], x[j]))
    acc = [None] * 7  # positions 1..6
    acc[1] = c[0, 1][0]
    g.begin()
    acc[2] = g.adds(c[0, 2][0], c[0, 1][1])
    acc[3] = g.adcs(c[0, 3][0], c[0, 2][1])
    acc[4] = g.adc(c[0, 3][1], 'ZR')
    g.end()
    g.begin()
    acc[3] = g.adds(acc[3], c[1, 2][0])
    acc[4] = g.adcs(acc[4], c[1, 3][0])
    acc[5] = g.adc(c[1, 3][1], 'ZR')
    g.end()
    g.begin()
    acc[4] = g.adds(acc[4], c[1, 2][1])
    acc[5] = g.adcs(acc[5], c[2, 3][0])
    acc[6] = g.adc(c[2, 3][1], 'ZR')
    g.end()
    d = [None] * 8
    d[1] = g.lsl1(acc[1])
    for k in range(2, 7):
        d[k] = g.extr63(acc[k], acc[k - 1])
    d[7] = g.lsr63(acc[6])
    sq = [(g.mul(x[i], x[i]), g.umulh(x[i], x[i])) for i in range(4)]
    t = [sq[0][0]]
    g.begin()
    t.append(g.adds(d[1], sq[0][1]))
    t.append(g.adcs(d[2], sq[1][0]))
    t.append(g.adcs(d[3], sq[1][1]))
    t.append(g.adcs(d[4], sq[2][0]))
    t.append(g.adcs(d[5], sq[2][1]))
    t.append(g.adcs(d[6], sq[3][0]))
    t.append(g.adc(d[7], sq[3][1]))
    g.end()
    return t


NOCMP = False


def nonzero(g, x):
    """1 if x != 0 else 0, without flags"""
    n = g.val()
    g.emit('NEG', [n], [x], 'NEG\t{0}, {d0}')
    o = g.val()
    g.emit('ORR', [o], [x, n], 'ORR\t{1}, {0}, {d0}')
    return g.lsr63(o)


def redstep(g, w, m, p):
    """w (4 words) + m*p, divided by 2^64; the lowest word cancels, its carry is w[0] != 0.
    Exact because w < 2^256 and p < 2^256 - 2^192."""
    lo = [None] + [g.mul(m, p[j]) for j in range(1, 4)]
    hi = [g.umulh(m, p[j]) for j in range(4)]
    if NOCMP:
        hi[0] = g.add(hi[0], nonzero(g, w[0]))
        g.begin()
        n1 = g.adds(w[1], lo[1])
    else:
        g.begin()
        g.cmp1(w[0])
        n1 = g.adcs(w[1], lo[1])
    n2 = g.adcs(w[2], lo[2])
    n3 = g.adcs(w[3], lo[3])
    n4 = g.adc(hi[3], 'ZR')
    g.end()
    g.begin()
    n1 = g.adds(n1, hi[0])
    n2 = g.adcs(n2, hi[1])
    n3 = g.adcs(n3, hi[2])
    n4 = g.adc(n4, 'ZR')
    g.end()
    return [n1, n2, n3, n4]


def digits2(g, w0, w1, np0, np1):
    """m0 + m1*2^64 = (w0 + w1*2^64) * np mod 2^128"""
    m0 = g.mul(w0, np0)
    u = g.umulh(w0, np0)
    v = g.mul(w0, np1)
    x = g.mul(w1, np0)
    m1 = g.add(g.add(u, v), x)
    return m0, m1


def reduce4(g, w, p, np0, np1, two=True):
    """the 4-word window w reduced: (w + m*p) / 2^256 with m = -w/p mod 2^256"""
    if two:
        m0, m1 = digits2(g, w[0], w[1], np0, np1)
        w = redstep(g, w, m0, p)
        w = redstep(g, w, m1, p)
        m2, m3 = digits2(g, w[0], w[1], np0, np1)
        w = redstep(g, w, m2, p)
        w = redstep(g, w, m3, p)
    else:
        for i in range(4):
            w = redstep(g, w, g.mul(w[0], np0), p)
    return w


def redstep5(g, v, top, m, p, carry=True):
    """like redstep on the five words v (positions 0..4) and a carry word above them"""
    lo = [None] + [g.mul(m, p[j]) for j in range(1, 4)]
    hi = [g.umulh(m, p[j]) for j in range(4)]
    g.begin()
    g.cmp1(v[0])
    n1 = g.adcs(v[1], lo[1])
    n2 = g.adcs(v[2], lo[2])
    n3 = g.adcs(v[3], lo[3])
    if carry:
        n4 = g.adcs(v[4], hi[3])
        n5 = g.adc(top, 'ZR')
    else:
        n4 = g.adc(v[4], hi[3])
    g.end()
    g.begin()
    n1 = g.adds(n1, hi[0])
    n2 = g.adcs(n2, hi[1])
    n3 = g.adcs(n3, hi[2])
    if carry:
        n4 = g.adcs(n4, 'ZR')
        n5 = g.adc(n5, 'ZR')
    else:
        n4 = g.adc(n4, 'ZR')
        n5 = None
    g.end()
    return [n1, n2, n3, n4], n5


def precombine(g, w, th, carry=True):
    """w (positions 0..3) + th (positions 1..4): five words and a carry word"""
    g.begin()
    v1 = g.adds(w[1], th[0])
    v2 = g.adcs(w[2], th[1])
    v3 = g.adcs(w[3], th[2])
    if carry:
        v4 = g.adcs(th[3], 'ZR')
        v5 = g.adc('ZR', 'ZR')
    else:
        v4 = g.adc(th[3], 'ZR')
        v5 = None
    g.end()
    return [w[0], v1, v2, v3, v4], v5


def mont_mul(g, a, b, p, np0, np1, carry):
    """a*b/2^256 mod p (one conditional subtraction), instructions created in the
    intended program order: what the reduction digits need first."""
    L = [[None] * 4 for _ in range(4)]
    H = [[None] * 4 for _ in range(4)]
    def l(i, j):
        if L[j][i] is None:
            L[j][i] = g.mul(a[i], b[j])
        return L[j][i]
    def h(i, j):
        if H[j][i] is None:
            H[j][i] = g.umulh(a[i], b[j])
        return H[j][i]
    t0 = l(0, 0)
    m0 = g.mul(t0, np0)
    u = g.umulh(t0, np0)
    v = g.mul(t0, np1)
    l(1, 0); h(0, 0); l(0, 1)
    for i in (2, 3):
        l(i, 0)
    for i in (1, 2, 3):
        h(i, 0)
    acc = [t0]
    g.begin()
    acc.append(g.adds(L[0][1], H[0][0]))
    acc.append(g.adcs(L[0][2], H[0][1]))
    acc.append(g.adcs(L[0][3], H[0][2]))
    acc.append(g.adc(H[0][3], 'ZR'))
    g.end()
    for i in (1, 2, 3):
        l(i, 1)
    h(3, 1)
    def row(j):
        g.begin()
        acc[j] = g.adds(acc[j], L[j][0])
        acc[j + 1] = g.adcs(acc[j + 1], L[j][1])
        acc[j + 2] = g.adcs(acc[j + 2], L[j][2])
        acc[j + 3] = g.adcs(acc[j + 3], L[j][3])
        top = g.adc(H[j][3], 'ZR')
        g.end()
        return top
    top = row(1)
    t1 = acc[1]
    x = g.mul(t1, np0)
    m1 = g.add(g.add(u, v), x)
    # products of the first two reduction digits
    q0 = [None] + [g.mul(m0, p[j]) for j in range(1, 4)]
    r0 = [g.umulh(m0, p[j]) for j in range(4)]
    for i in (0, 1, 2):
        h(i, 1)
    def rowhi(j, top):
        g.begin()
        acc[j + 1] = g.adds(acc[j + 1], H[j][0])
        acc[j + 2] = g.adcs(acc[j + 2], H[j][1])
        acc[j + 3] = g.adcs(acc[j + 3], H[j][2])
        acc.append(g.adc(top, 'ZR'))
        g.end()
    rowhi(1, top)
    q1 = [None] + [g.mul(m1, p[j]) for j in range(1, 4)]
    r1 = [g.umulh(m1, p[j]) for j in range(4)]
    for j in (2, 3):
        for i in range(4):
            l(i, j)
        h(3, j)
        top = row(j)
        for i in range(3):
            h(i, j)
        rowhi(j, top)
    def step(w, q, r):
        g.begin()
        g.cmp1(w[0])
        n1 = g.adcs(w[1], q[1])
        n2 = g.adcs(w[2], q[2])
        n3 = g.adcs(w[3], q[3])
        n4 = g.adc(r[3], 'ZR')
        g.end()
        g.begin()
        n1 = g.adds(n1, r[0])
        n2 = g.adcs(n2, r[1])
        n3 = g.adcs(n3, r[2])
        n4 = g.adc(n4, 'ZR')
        g.end()
        return [n1, n2, n3, n4]
    w = step(acc[0:4], q0, r0)
    w = step(w, q1, r1)
    m2, m3 = digits2(g, w[0], w[1], np0, np1)
    q2 = [None] + [g.mul(m2, p[j]) for j in range(1, 4)]
    r2 = [g.umulh(m2, p[j]) for j in range(4)]
    w = step(w, q2, r2)
    vv, vtop = precombine(g, w, acc[4:8], carry)
    s, stop = redstep5(g, vv, vtop, m3, p, carry)
    return s, stop


def finish(g, s, top, p, fixed=None):
    """s - p if that does not borrow (top: carry word above s, or None), else s"""
    g.begin()
    d = [g.subs(s[0], p[0])] + [g.sbcs(s[j], p[j]) for j in range(1, 4)]
    if top is not None:
        g.sbcs(top, 'ZR', keep=False)
    r = [g.csel('CS', d[j], s[j], fixed[j] if fixed else None) for j in range(4)]
    g.end()
    return r


def addhigh(g, w, t):
    g.begin()
    s = [g.adds(w[0], t[0])] + [g.adcs(w[j], t[j]) for j in range(1, 4)]
    top = g.adc('ZR', 'ZR')
    g.end()
    return s, top


# ------------------------------------------------------------------ scheduling

def build_deps(nodes):
    for n in nodes:
        n.succ, n.pred = [], []
    last_flag = {}
    for n in nodes:
        for v in n.src:
            if isinstance(v, Val) and v.node is not None:
                d = v.node
                lat = LAT.get(d.op, 1)
                d.succ.append((n, lat))
                n.pred.append((d, lat))
        if n.chain is not None:
            # a flag reader depends on the last flag writer before it in its chain
            i = n.chain.index(n)
            w = [m for m in n.chain[:i] if m.fout]
            if w and n.fin:
                p = w[-1]
                p.succ.append((n, 1))
                n.pred.append((p, 1))

    for n in reversed(nodes):
        n.height = LAT.get(n.op, 1) + max([h.height for h, _ in n.succ], default=0)


def schedule(nodes, nregs, live_in=(), window=1000):
    """cycle-by-cycle list scheduling; returns the order and the estimated cycles.
    Only values defined here or listed in live_in count against nregs."""
    build_deps(nodes)
    order = []
    ready_at = {}
    remaining = {id(n): len(n.pred) for n in nodes}
    uses_left = {}
    for n in nodes:
        for v in n.dst:
            if v is not None:
                uses_left[id(v)] = len(v.uses)
    for v in live_in:
        uses_left[id(v)] = len(v.uses)
    live = set(id(v) for v in live_in if v.uses)
    avail = [n for n in nodes if remaining[id(n)] == 0]
    for n in avail:
        ready_at[id(n)] = n.earliest
    # a chain may only start when every other chain that one of its instructions
    # depends on (directly or through multiplications) has been issued completely
    memo = {}
    def chdeps(n):
        if id(n) not in memo:
            s = set()
            for p, _ in n.pred:
                if p.chain is not None and p.chain is not n.chain:
                    s.add(id(p.chain))
                s |= chdeps(p)
            memo[id(n)] = s
        return memo[id(n)]
    chains = {}
    for n in nodes:
        if n.chain is not None:
            chains[id(n.chain)] = n.chain
    needs = {k: set().union(*[chdeps(n) for n in c]) - {k} for k, c in chains.items()}
    finished = set()
    open_chain = None
    cycle, stall = 0, 0
    while len(order) < len(nodes):
        used = {'mul': 0, 'flag': 0, 'alu': 0, 'load': 0, 'store': 0}
        issued = 0
        progress = True
        while progress and issued < 6:
            progress = False
            lowest = min((n.idx for n in avail), default=0)
            cands = [n for n in avail if ready_at[id(n)] <= cycle and n.idx <= lowest + window]
            cands.sort(key=lambda n: (-(n.chain is not None and n.chain is open_chain), -n.height, n.idx))
            for n in cands:
                u = n.unit
                ints = used['mul'] + used['flag'] + used['alu']
                if u == 'mul' and (used['mul'] >= 2 or used['mul'] + used['flag'] >= 3 or ints >= 4):
                    continue
                if u == 'flag' and (used['flag'] >= 2 or used['mul'] + used['flag'] >= 3 or ints >= 4):
                    continue
                if u == 'alu' and ints >= 4:
                    continue
                if u == 'load' and used['load'] >= 2:
                    continue
                if u == 'store' and used['store'] >= 1:
                    continue
                if n.chain is not None:
                    if open_chain is not None and n.chain is not open_chain:
                        continue
                    if open_chain is None and (n.chain[0] is not n or not needs[id(n.chain)] <= finished):
                        continue
                srcs = set(x for x in n.src if isinstance(x, Val) and id(x) in uses_left)
                freed = sum(1 for v in srcs if uses_left[id(v)] == sum(1 for x in n.src if x is v))
                new = sum(1 for v in n.dst if v is not None and v.uses)
                if len(live) - freed + new > nregs:
                    continue
                used[u] += 1
                issued += 1
                order.append(n)
                avail.remove(n)
                for v in n.src:
                    if isinstance(v, Val) and id(v) in uses_left:
                        uses_left[id(v)] -= 1
                        if uses_left[id(v)] == 0:
                            live.discard(id(v))
                for v in n.dst:
                    if v is not None and v.uses:
                        live.add(id(v))
                if n.chain is not None:
                    open_chain = None if n.chain[-1] is n else n.chain
                    if open_chain is None:
                        finished.add(id(n.chain))
                for s, lat in n.succ:
                    remaining[id(s)] -= 1
                    ready_at[id(s)] = max(ready_at.get(id(s), 0), cycle + lat, s.earliest)
                    if remaining[id(s)] == 0:
                        avail.append(s)
                progress = True
                break
        stall = 0 if issued else stall + 1
        cycle += 1
        if stall > 50:
            raise RuntimeError('scheduler stuck')
    return order, cycle


def ooo(order, fetch=6, rob=160, prio=None):
    """Out-of-order execution of a program order: fetch in order, issue the oldest
    ready instructions (or by prio) within the units, flags renamed. Returns
    (cycles, issue cycle of every node)."""
    build_deps(order)
    pos = {id(n): i for i, n in enumerate(order)}
    done_at, issue = {}, {}
    fetched, retired, cycle = 0, 0, 0
    waiting = []
    while retired < len(order):
        # retire in order
        r = 0
        while retired < fetched and r < 6 and id(order[retired]) in done_at and done_at[id(order[retired])] <= cycle:
            retired += 1
            r += 1
        f = 0
        while fetched < len(order) and f < fetch and fetched - retired < rob:
            waiting.append(order[fetched])
            fetched += 1
            f += 1
        used = {'mul': 0, 'flag': 0, 'alu': 0, 'load': 0, 'store': 0}
        n_iss = 0
        ready = [n for n in waiting if all(id(p) in done_at and done_at[id(p)] <= cycle for p, _ in n.pred)]
        ready.sort(key=prio or (lambda n: pos[id(n)]))
        for n in ready:
            if n_iss >= 6:
                break
            u = n.unit
            ints = used['mul'] + used['flag'] + used['alu']
            if u == 'mul' and (used['mul'] >= 2 or used['mul'] + used['flag'] >= 3 or ints >= 4):
                continue
            if u == 'flag' and (used['flag'] >= 2 or used['mul'] + used['flag'] >= 3 or ints >= 4):
                continue
            if u == 'alu' and ints >= 4:
                continue
            if u == 'load' and used['load'] >= 2:
                continue
            if u == 'store' and used['store'] >= 1:
                continue
            used[u] += 1
            n_iss += 1
            waiting.remove(n)
            issue[id(n)] = cycle
            done_at[id(n)] = cycle + LAT.get(n.op, 1)
        cycle += 1
        if cycle > 10000:
            raise RuntimeError('simulation stuck')
    return max(done_at.values()), issue


def program_order(nodes, live_in=(), nregs=26, slack=0):
    """Ideal dataflow issue times (height first, unlimited fetch), then a topological
    order in which every carry chain is one block, sorted by those times."""
    build_deps(nodes)
    for n in nodes:
        n.earliest = n.earliest or 0
    _, t = ooo(nodes, fetch=10**6, rob=10**6, prio=lambda n: (-n.height, n.idx))
    key = {}
    for n in nodes:
        key[id(n)] = t[id(n)]
    # contract chains
    blocks, owner = [], {}
    for n in nodes:
        if n.chain is not None:
            if id(n.chain) in owner:
                continue
            b = list(n.chain)
        else:
            b = [n]
        for m in b:
            owner[id(m) if m.chain is None else id(m.chain)] = len(blocks)
        blocks.append(b)
    bid = lambda m: owner[id(m.chain) if m.chain is not None else id(m)]
    preds = [set() for _ in blocks]
    for i, b in enumerate(blocks):
        for m in b:
            for p, _ in m.pred:
                j = bid(p)
                if j != i:
                    preds[i].add(j)
    succs = [set() for _ in blocks]
    for i, ps in enumerate(preds):
        for j in ps:
            succs[j].add(i)
    bkey = [min(key[id(m)] for m in b) for b in blocks]
    left = [len(ps) for ps in preds]
    avail = [i for i in range(len(blocks)) if left[i] == 0]
    out = []
    # register pressure: values defined so far that still have uses left
    uses_left = {}
    for n in nodes:
        for v in n.dst:
            if v is not None:
                uses_left[id(v)] = len(v.uses)
    for v in live_in:
        uses_left[id(v)] = len(v.uses)
    live = set(id(v) for v in live_in if v.uses)
    def net(i):
        """registers a block adds (positive) or frees (negative), and its peak"""
        tmp = {}
        cur, peak = 0, 0
        for m in blocks[i]:
            for v in set(x for x in m.src if isinstance(x, Val) and id(x) in uses_left):
                k = tmp.get(id(v), uses_left[id(v)]) - sum(1 for x in m.src if x is v)
                tmp[id(v)] = k
                if k == 0:
                    cur -= 1
            for v in m.dst:
                if v is not None and v.uses:
                    tmp[id(v)] = len(v.uses)
                    cur += 1
                    peak = max(peak, cur)
        return cur, peak
    while avail:
        avail.sort(key=lambda i: (bkey[i], blocks[i][0].idx))
        pick = None
        for i in avail:
            c, pk = net(i)
            if len(live) + pk <= nregs - slack or c <= 0:
                pick = i
                break
        if pick is None:
            pick = min(avail, key=lambda i: net(i))
        i = pick
        avail.remove(i)
        for m in blocks[i]:
            for v in m.src:
                if isinstance(v, Val) and id(v) in uses_left:
                    uses_left[id(v)] -= 1
                    if uses_left[id(v)] == 0:
                        live.discard(id(v))
            for v in m.dst:
                if v is not None and v.uses:
                    live.add(id(v))
        out += blocks[i]
        for j in succs[i]:
            left[j] -= 1
            if left[j] == 0:
                avail.append(j)
    assert len(out) == len(nodes)
    return out


def chain_order(nodes, live_in=(), nregs=26, ahead=1, margin=0):
    """Carry chains in the order of their ideal start times; the instructions a chain
    needs are placed just before it, and those of the next `ahead` chains too while
    the registers allow."""
    build_deps(nodes)
    _, t = ooo(nodes, fetch=10**6, rob=10**6, prio=lambda n: (-n.height, n.idx))
    chains = []
    seen = set()
    for n in nodes:
        if n.chain is not None and id(n.chain) not in seen:
            seen.add(id(n.chain))
            chains.append(n.chain)
    # topological order of chains by start time
    cdeps = {}
    for c in chains:
        need = set()
        stack = [p for m in c for p, _ in m.pred if p.chain is not c]
        vis = set()
        while stack:
            p = stack.pop()
            if id(p) in vis:
                continue
            vis.add(id(p))
            if p.chain is not None:
                need.add(id(p.chain))
            else:
                stack += [q for q, _ in p.pred]
        cdeps[id(c)] = need
    corder, done = [], set()
    while len(corder) < len(chains):
        ok = [c for c in chains if id(c) not in done and cdeps[id(c)] <= done]
        c = min(ok, key=lambda c: (t[id(c[0])], c[0].idx))
        corder.append(c)
        done.add(id(c))
    out, emitted = [], set()
    uses_left = {}
    for n in nodes:
        for v in n.dst:
            if v is not None:
                uses_left[id(v)] = len(v.uses)
    for v in live_in:
        uses_left[id(v)] = len(v.uses)
    live = set(id(v) for v in live_in if v.uses)

    def put(n):
        emitted.add(id(n))
        out.append(n)
        for v in n.src:
            if isinstance(v, Val) and id(v) in uses_left:
                uses_left[id(v)] -= 1
                if uses_left[id(v)] == 0:
                    live.discard(id(v))
        for v in n.dst:
            if v is not None and v.uses:
                live.add(id(v))

    def preds_of(c):
        """non-chain instructions not yet placed that the chain needs, in time order"""
        res, vis = [], set()
        stack = [p for m in c for p, _ in m.pred if p.chain is None]
        while stack:
            p = stack.pop()
            if id(p) in vis or id(p) in emitted:
                continue
            vis.add(id(p))
            res.append(p)
            stack += [q for q, _ in p.pred if q.chain is None]
        res.sort(key=lambda n: (t[id(n)], n.idx))
        # topological within the set; instructions that wait for a chain not yet
        # placed are left for later
        placed, outl = set(), []
        progress = True
        while progress:
            progress = False
            for n in res:
                if id(n) in placed:
                    continue
                if all(id(q) in emitted or id(q) in placed for q, _ in n.pred):
                    placed.add(id(n))
                    outl.append(n)
                    progress = True
                    break
        return outl

    def cost(ns):
        return sum(1 for n in ns for v in n.dst if v is not None and v.uses)

    for k, c in enumerate(corder):
        for n in preds_of(c):
            put(n)
        for n in c:
            put(n)
        for c2 in corder[k + 1:k + 1 + ahead]:
            ps = preds_of(c2)
            if len(live) + cost(ps) <= nregs - margin:
                for n in ps:
                    put(n)
    rest = [n for n in nodes if id(n) not in emitted]
    rest.sort(key=lambda n: (t[id(n)], n.idx))
    while rest:
        for n in rest:
            if all(id(q) in emitted for q, _ in n.pred):
                put(n)
                rest.remove(n)
                break
    assert len(out) == len(nodes)
    return out


def alap_order(nodes, live_in=(), nregs=26):
    """Topological order with carry chains as blocks, the block with the longest
    path to the end first: critical instructions are older and win the oldest-first
    selection; the rest fills the gaps."""
    build_deps(nodes)
    blocks, owner = [], {}
    for n in nodes:
        k = id(n.chain) if n.chain is not None else id(n)
        if k in owner:
            continue
        owner[k] = len(blocks)
        blocks.append(list(n.chain) if n.chain is not None else [n])
    bid = lambda m: owner[id(m.chain) if m.chain is not None else id(m)]
    preds = [set() for _ in blocks]
    for i, b in enumerate(blocks):
        for m in b:
            for p, _ in m.pred:
                if bid(p) != i:
                    preds[i].add(bid(p))
    succs = [set() for _ in blocks]
    for i, ps in enumerate(preds):
        for j in ps:
            succs[j].add(i)
    prio = [max(m.height for m in b) for b in blocks]
    left = [len(ps) for ps in preds]
    avail = [i for i in range(len(blocks)) if left[i] == 0]
    out = []
    uses_left = {}
    for n in nodes:
        for v in n.dst:
            if v is not None:
                uses_left[id(v)] = len(v.uses)
    for v in live_in:
        uses_left[id(v)] = len(v.uses)
    live = set(id(v) for v in live_in if v.uses)
    def net(i):
        tmp, cur, peak = {}, 0, 0
        for m in blocks[i]:
            for v in set(x for x in m.src if isinstance(x, Val) and id(x) in uses_left):
                k = tmp.get(id(v), uses_left[id(v)]) - sum(1 for x in m.src if x is v)
                tmp[id(v)] = k
                if k == 0:
                    cur -= 1
            for v in m.dst:
                if v is not None and v.uses:
                    cur += 1
                    peak = max(peak, cur)
        return cur, peak
    while avail:
        avail.sort(key=lambda i: (-prio[i], blocks[i][0].idx))
        pick = None
        for i in avail:
            c, pk = net(i)
            if len(live) + pk <= nregs or c <= 0:
                pick = i
                break
        if pick is None:
            pick = min(avail, key=lambda i: net(i)[0])
        avail.remove(pick)
        for m in blocks[pick]:
            for v in m.src:
                if isinstance(v, Val) and id(v) in uses_left:
                    uses_left[id(v)] -= 1
                    if uses_left[id(v)] == 0:
                        live.discard(id(v))
            for v in m.dst:
                if v is not None and v.uses:
                    live.add(id(v))
        out += blocks[pick]
        for j in succs[pick]:
            left[j] -= 1
            if left[j] == 0:
                avail.append(j)
    assert len(out) == len(nodes)
    return out


def maxlive(order, live_in=()):
    pos = {id(n): i for i, n in enumerate(order)}
    live = sum(1 for v in live_in if v.uses)
    mx = live
    for i, n in enumerate(order):
        for v in set(x for x in n.src if isinstance(x, Val)):
            if (v.node is not None or v in live_in) and v.uses and max(pos[id(u)] for u in v.uses) == i:
                live -= 1
        for v in n.dst:
            if v is not None and v.uses:
                live += 1
        mx = max(mx, live)
    return mx


def best_schedule(nodes, nregs, live_in=()):
    best = None
    for ahead in range(0, 5):
        for margin in range(0, 6):
            order = chain_order(nodes, live_in, nregs, ahead, margin)
            ml = maxlive(order, live_in)
            if ml > nregs:
                continue
            cyc, _ = ooo(order)
            if best is None or cyc < best[1]:
                best = (order, cyc, ml, ahead, margin)
    if best is None:
        raise RuntimeError('does not fit the registers')
    sys.stderr.write(f'max live {best[2]} (ahead {best[3]}, margin {best[4]}), estimated {best[1]} cycles; ')
    return best[0], best[1]


def allocate(order, live_in=(), pool=REGS):
    """linear scan in program order. Values that already have a register outside the
    pool (constants) are left alone; values with .fixed get that register, and no other
    value may hold it across the point where the fixed one is defined."""
    pos = {id(n): i for i, n in enumerate(order)}
    last = {}
    for v in live_in:
        last[id(v)] = max([pos[id(u)] for u in v.uses], default=-1)
    for n in order:
        for v in n.dst:
            if v is not None:
                last[id(v)] = max([pos[id(u)] for u in v.uses], default=pos[id(n)])
    fixed_at = {}
    for n in order:
        for v in n.dst:
            if v is not None and v.fixed:
                fixed_at.setdefault(v.fixed, []).append(pos[id(n)])
    busy = {v.reg: v for v in live_in if v.uses}
    for i, n in enumerate(order):
        for v in set(x for x in n.src if isinstance(x, Val)):
            if id(v) in last and last[id(v)] == i and busy.get(v.reg) is v:
                del busy[v.reg]
        for v in n.dst:
            if v is None:
                continue
            if v.fixed:
                if v.fixed in busy:
                    raise RuntimeError(f'{v.fixed} busy at {i}: {busy[v.fixed]}')
                v.reg = v.fixed
            else:
                for r in pool:
                    if r in busy or any(i <= f < last[id(v)] for f in fixed_at.get(r, [])):
                        continue
                    v.reg = r
                    break
                else:
                    raise RuntimeError(f'out of registers at {i}')
            if v.uses or v.fixed:
                busy[v.reg] = v


def text(n):
    args = [x.reg if isinstance(x, Val) else x for x in n.src]
    d = {f'd{i}': (v.reg if v is not None else 'ZR') for i, v in enumerate(n.dst)}
    return n.text.format(*args, **d)


def emit(order):
    return ['\t' + text(n) for n in order]


# ------------------------------------------------------------------ functions

def loads_consts(g, two):
    p = list(g.ldp('·p2+0(SB)', names=('p0', 'p1'))) + list(g.ldp('·p2+16(SB)', names=('p2', 'p3')))
    if two:
        np0, np1 = g.ldp('·np+0(SB)', names=('np0', 'np1'))
    else:
        np0, np1 = g.movd('·np+0(SB)', 'np0'), None
    return p, np0, np1


def fn_mul2(variant):
    g = G()
    ap = g.movd('a+8(FP)', 'ap')
    bp = g.movd('b+16(FP)', 'bp')
    a01 = g.ldp('0({0})', ap)
    b01 = g.ldp('0({0})', bp)
    np0, np1 = g.ldp('·np+0(SB)', names=('np0', 'np1'))
    a23 = g.ldp('16({0})', ap)
    b23 = g.ldp('16({0})', bp)
    p = list(g.ldp('·p2+0(SB)', names=('p0', 'p1'))) + list(g.ldp('·p2+16(SB)', names=('p2', 'p3')))
    a, b = list(a01) + list(a23), list(b01) + list(b23)
    s, top = mont_mul(g, a, b, p, np0, np1, variant == 'carry')
    r = finish(g, s, top if variant == 'carry' else None, p)
    cp = g.movd('c+0(FP)', 'cp')
    g.stp(r[0], r[1], cp, 0)
    g.stp(r[2], r[3], cp, 16)
    order = g.nodes
    ml = maxlive(order)
    cyc, _ = ooo(order)
    allocate(order)
    sys.stderr.write(f'mul2 {variant}: {len(order)} instructions, max live {ml}, estimated {cyc} cycles\n')
    return 'gfpMul', 'c, a, b *gfP', '$0-24', emit(order)


def fn_mul(variant, two=True, sched=True):
    g = G()
    ap = g.movd('a+8(FP)', 'ap')
    bp = g.movd('b+16(FP)', 'bp')
    a = list(g.ldp('0({0})', ap)) + list(g.ldp('16({0})', ap))
    b = list(g.ldp('0({0})', bp)) + list(g.ldp('16({0})', bp))
    p, np0, np1 = loads_consts(g, two)
    t = product(g, a, b)
    w = reduce4(g, t[:4], p, np0, np1, two)
    s, top = addhigh(g, w, t[4:])
    r = finish(g, s, top if variant == 'carry' else None, p)
    cp = g.movd('c+0(FP)', 'cp')
    cp.node.earliest = 12
    g.stp(r[0], r[1], cp, 0)
    g.stp(r[2], r[3], cp, 16)
    nodes = g.nodes
    if sched:
        order, cyc = best_schedule(nodes, len(REGS))
    else:
        order, cyc = nodes, 0
    allocate(order)
    body = emit(order)
    sys.stderr.write(f'mul {variant}: {len(order)} instructions, scheduled {cyc} cycles\n')
    return 'gfpMul', 'c, a, b *gfP', '$0-24', body


def fn_frommont(two=True, sched=True):
    g = G()
    ip = g.movd('in+8(FP)', 'ip')
    w = list(g.ldp('0({0})', ip)) + list(g.ldp('16({0})', ip))
    p, np0, np1 = loads_consts(g, two)
    w = reduce4(g, w, p, np0, np1, two)
    # (in + m*p)/2^256 <= p: subtract p once if that does not borrow
    r = finish(g, w, None, p)
    rp = g.movd('res+0(FP)', 'rp')
    rp.node.earliest = 8
    g.stp(r[0], r[1], rp, 0)
    g.stp(r[2], r[3], rp, 16)
    order, cyc = best_schedule(g.nodes, len(REGS)) if sched else (g.nodes, 0)
    allocate(order)
    sys.stderr.write(f'frommont: {len(order)} instructions, scheduled {cyc} cycles\n')
    return 'gfpFromMont', 'res, in *gfP', '$0-16', emit(order)


def fn_sqr(two=True, sched=True):
    # prologue: pointers, constants and x in fixed registers
    XR = ['R3', 'R4', 'R5', 'R6']
    PR = ['R7', 'R8', 'R9', 'R10']
    NR = ['R11', 'R12']
    CNT = 'R13'
    pro = ['\tMOVD\tin+8(FP), R0', '\tMOVD\tn+16(FP), ' + CNT,
           f'\tLDP\t·p2+0(SB), ({PR[0]}, {PR[1]})', f'\tLDP\t·p2+16(SB), ({PR[2]}, {PR[3]})',
           f'\tLDP\t·np+0(SB), ({NR[0]}, {NR[1]})' if two else f'\tMOVD\t·np+0(SB), {NR[0]}',
           f'\tLDP\t0(R0), ({XR[0]}, {XR[1]})', f'\tLDP\t16(R0), ({XR[2]}, {XR[3]})', '', 'loop:']
    g = G()
    x = [g.val(f'x{i}') for i in range(4)]
    p = [g.val(f'p{i}') for i in range(4)]
    np0, np1 = g.val('np0'), g.val('np1')
    for v, r in zip(x + p + [np0, np1], XR + PR + NR):
        v.reg = r
    t = square(g, x)
    w = reduce4(g, t[:4], p, np0, np1 if two else None, two)
    s, top = addhigh(g, w, t[4:])
    r = finish(g, s, top, p, fixed=XR)
    live_in = x + p + [np0] + ([np1] if two else [])
    pool = [r for r in REGS if r not in PR + NR + [CNT] and r not in XR]
    order, cyc = best_schedule(g.nodes, len(pool) + 4, live_in=x) if sched else (g.nodes, 0)
    # the constants stay in their registers for the whole loop
    for v in p + [np0, np1]:
        v.uses = []
    allocate(order, live_in=x, pool=XR + pool)
    body = emit(order)
    epi = [f'\tSUB\t$1, {CNT}', f'\tCBNZ\t{CNT}, loop', '', '\tMOVD\tres+0(FP), R0',
           f'\tSTP\t({XR[0]}, {XR[1]}), 0(R0)', f'\tSTP\t({XR[2]}, {XR[3]}), 16(R0)']
    sys.stderr.write(f'sqr: {len(order)} instructions in the loop, scheduled {cyc} cycles\n')
    return 'gfpSqr', 'res, in *gfP, n int', '$0-24', pro + body + epi


def main():
    global NOCMP
    what = sys.argv[1]
    opts = sys.argv[2:]
    NOCMP = 'nocmp' in opts
    rename = [o[5:] for o in opts if o.startswith('name=')]
    two = 'one' not in opts
    sched = 'nosched' not in opts
    if what == 'mul2':
        name, sig, frame, body = fn_mul2('carry' if 'carry' in opts else 'nocarry')
    elif what == 'mul':
        name, sig, frame, body = fn_mul('carry' if 'carry' in opts else 'nocarry', two, sched)
    elif what == 'sqr':
        name, sig, frame, body = fn_sqr(two, sched)
    elif what == 'frommont':
        name, sig, frame, body = fn_frommont(two, sched)
    else:
        sys.exit('unknown function ' + what)
    if rename:
        name = rename[0]
    print(f'''// Code generated by csrc/gen.py {' '.join(sys.argv[1:])}; DO NOT EDIT.

//go:build arm64 && !purego

#include "textflag.h"

// func {name}({sig})
TEXT ·{name}(SB), NOSPLIT, {frame}''')
    print('\n'.join(body))
    print('\tRET')


if __name__ == '__main__':
    main()
