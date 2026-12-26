#!/usr/bin/env python3
"""Generates multiplication and repeated squaring modulo the order n of P-256 and SM2 for arm64.

usage: python3 csrc/gen.py mul|sqr p256|sm2 [slice] [lazy] [sched ahead=N margin=N]

slice: the parameters are []uint64. lazy (sqr): inside the loop n is subtracted only when the
sum reaches 2^256. sched: carry chains in the order of their ideal start, instructions of the
next N chains moved up; without it the order in which the code below creates them. The
options in use measured best on the Kunpeng 920B.

Written for this port from the definition of Montgomery multiplication, R = 2^256.
Both orders are n = 2^256 - 2^224 + (2^192 or 0) - c with c < 2^128, so a reduction digit needs
products with c only; the rest are shifts. Two digits M = m0 + m1*2^64 are taken at a time,
M = (w0 + w1*2^64) / c mod 2^128, which removes the lower half of the window w exactly:

    (w + M*n) / 2^128 = (w2 + w3*2^64) + 2^64*M*(2^64 - 2^32 [+ 1]) - Q,   Q = floor(M*c / 2^128).

The lowest word of M*c is known to be w0 and the next one w1, so two of the eight products of M*c
are not computed. Straight-line code: no branches or addresses depend on the data.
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


# ------------------------------------------------------------------ the orders

ORD = {'p256': 0xffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551,
       'sm2': 0xfffffffeffffffffffffffffffffffff7203df6b21c6052b53bbf40939d54123}
B64 = (1 << 64) - 1


def consts(kind):
    n = ORD[kind]
    c = (1 << 128) - n % (1 << 128)
    k = pow(c, -1, 1 << 128)
    top = (1 << 128) - (n >> 128) - 1      # 2^256 - n = top*2^128 + c
    assert top & B64 == 0 and (1 << 256) - n == (top << 128) + c
    return [c & B64, c >> 64, k & B64, k >> 64], top >> 64


def shl32(g, a):
    d = g.val()
    g.emit('LSL', [d], [a], 'LSL\t$32, {0}, {d0}')
    return d


def shr32(g, a):
    d = g.val()
    g.emit('LSR', [d], [a], 'LSR\t$32, {0}, {d0}')
    return d


def extr32(g, hi, lo):              # hi<<32 | lo>>32
    d = g.val()
    g.emit('EXTR', [d], [lo, hi], 'EXTR\t$32, {0}, {1}, {d0}')
    return d


def sbc(g, a, b):
    d = g.val()
    g.emit('SBC', [d], [a, b], 'SBC\t{1}, {0}, {d0}', fin=True)
    return d


LAZY = False


class Step:
    """two reduction digits; the methods are called in the intended program order"""
    def __init__(s, g, K, kind):
        s.g, s.c, s.k, s.kind = g, K[:2], K[2:4], kind

    def digit0(s, w0):
        g = s.g
        s.m0 = g.mul(w0, s.k[0])
        s.u = g.umulh(w0, s.k[0])
        s.v = g.mul(w0, s.k[1])

    def prod0(s):
        g = s.g
        s.h00 = g.umulh(s.m0, s.c[0])
        s.l01 = g.mul(s.m0, s.c[1])
        s.h01 = g.umulh(s.m0, s.c[1])

    def digit1(s, w1):
        g = s.g
        x = g.mul(w1, s.k[0])
        s.m1 = g.add(g.add(s.u, s.v), x)

    def prod1(s):
        g = s.g
        s.h10 = g.umulh(s.m1, s.c[0])
        s.l11 = g.mul(s.m1, s.c[1])
        s.h11 = g.umulh(s.m1, s.c[1])

    def result(s, w1, w2, w3):
        """w2 + w3*2^64 + 2^64*M*(2^64 - 2^32 [+ 1]) - floor(M*c / 2^128), four words"""
        g, m0, m1 = s.g, s.m0, s.m1
        if s.kind == 'p256':
            g.begin()
            p1 = g.adds(w3, m0)
            p2 = g.adcs(m0, m1)
            p3 = g.adc(m1, 'ZR')
            g.end()
        else:
            p1, p2, p3 = w3, m0, m1
        a, b, c = shl32(g, m0), extr32(g, m1, m0), shr32(g, m1)
        g.begin()
        t = g.adds(s.l01, s.h00)
        q0 = g.adcs(s.l11, s.h01)
        q1 = g.adc(s.h11, 'ZR')
        g.end()
        g.begin()
        y0 = g.subs(w2, s.h10)
        y1 = g.sbcs(p1, a)
        y2 = g.sbcs(p2, b)
        y3 = sbc(g, p3, c)
        g.end()
        # word 1 of M*c is w1, so adding the product left out carries if t > w1
        g.begin()
        g.subs(w1, t, keep=False)
        r = [g.sbcs(y0, q0), g.sbcs(y1, q1), g.sbcs(y2, 'ZR'), sbc(g, y3, 'ZR')]
        g.end()
        return r


def finish_ord(g, r, th, K, e, ones, fixed=None):
    """r + th (257 bits), minus n once if that is not negative: adding 2^256 - n carries out"""
    g.begin()
    s = [g.adds(r[0], th[0])] + [g.adcs(r[j], th[j]) for j in range(1, 4)]
    top = g.adc('ZR', 'ZR')
    g.end()
    g.begin()
    d = [g.adds(s[0], K[0]), g.adcs(s[1], K[1]), g.adcs(s[2], 'ZR'), g.adcs(s[3], e)]
    g.adcs(top, ones, keep=False)
    o = [g.csel('CS', d[j], s[j], fixed[j] if fixed else None) for j in range(4)]
    g.end()
    return o


def mul_ord(g, a, b, K, kind):
    """8-word product with the first two digits started as early as possible"""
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
    s1 = Step(g, K, kind)
    t0 = l(0, 0)
    s1.digit0(t0)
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
    def rowhi(j, top):
        g.begin()
        acc[j + 1] = g.adds(acc[j + 1], H[j][0])
        acc[j + 2] = g.adcs(acc[j + 2], H[j][1])
        acc[j + 3] = g.adcs(acc[j + 3], H[j][2])
        acc.append(g.adc(top, 'ZR'))
        g.end()
    top = row(1)
    s1.digit1(acc[1])
    s1.prod0()
    for i in (0, 1, 2):
        h(i, 1)
    rowhi(1, top)
    s1.prod1()
    for j in (2, 3):
        for i in range(4):
            l(i, j)
        h(3, j)
        top = row(j)
        for i in range(3):
            h(i, j)
        rowhi(j, top)
    return acc, s1


def reduce_ord(g, t, K, kind, s1=None):
    if s1 is None:
        s1 = Step(g, K, kind)
        s1.digit0(t[0]); s1.digit1(t[1]); s1.prod0(); s1.prod1()
    w = s1.result(*t[1:4])
    s2 = Step(g, K, kind)
    s2.digit0(w[0]); s2.digit1(w[1]); s2.prod0(); s2.prod1()
    return s2.result(*w[1:4])


def finish_lazy(g, r, th, K, e, ones, fixed):
    """like finish_ord, but subtracts n only if r + th >= 2^256; the result may still be >= n.
    r + th - n is formed at the same time as r + th, from th - n"""
    g.begin()
    u = [g.adds(th[0], K[0]), g.adcs(th[1], K[1]), g.adcs(th[2], 'ZR'), g.adc(th[3], e)]
    g.end()
    g.begin()
    d = [g.adds(r[0], u[0]), g.adcs(r[1], u[1]), g.adcs(r[2], u[2]), g.adc(r[3], u[3])]
    g.end()
    g.begin()
    s = [g.adds(r[0], th[0])] + [g.adcs(r[j], th[j]) for j in range(1, 4)]
    o = [g.csel('CS', d[j], s[j], fixed[j]) for j in range(4)]
    g.end()
    return o


AHEAD = MARGIN = None


def order_of(g, nregs, live_in=()):
    if AHEAD is None:
        return best_schedule(g.nodes, nregs, live_in)
    order = chain_order(g.nodes, live_in, nregs, AHEAD, MARGIN)
    if maxlive(order, live_in) > nregs:
        raise RuntimeError('does not fit the registers')
    return order, ooo(order)[0]


def data(kind):
    K, _ = consts(kind)
    return [f'DATA {kind}ordc<>+{8 * i}(SB)/8, $0x{v:016x}' for i, v in enumerate(K)] + [f'GLOBL {kind}ordc<>(SB), RODATA|NOPTR, $32']


def fn_mul_ord(kind, sl, sched, early=False):
    off = (0, 24, 48, 72) if sl else (0, 8, 16, 24)
    names = ('res', 'in1', 'in2')
    g = G()
    ap, bp = g.movd(f'in1+{off[1]}(FP)', 'ap'), g.movd(f'in2+{off[2]}(FP)', 'bp')
    a01, b01 = g.ldp('({0})', ap), g.ldp('({0})', bp)
    K = list(g.ldp(f'{kind}ordc<>+0(SB)', names=('c0', 'c1'))) + list(g.ldp(f'{kind}ordc<>+16(SB)', names=('k0', 'k1')))
    a23, b23 = g.ldp('16({0})', ap), g.ldp('16({0})', bp)
    a, b = list(a01) + list(a23), list(b01) + list(b23)
    t, s1 = mul_ord(g, a, b, K, kind) if early else (product(g, a, b), None)
    r = reduce_ord(g, t[:4], K, kind, s1)
    _, ev = consts(kind)
    e = g.val('e'); g.emit('MOVI', [e], [], f'MOVD\t$0x{ev:x}, {{d0}}')
    ones = g.val('ones'); g.emit('MOVI', [ones], [], 'MOVD\t$-1, {d0}')
    o = finish_ord(g, r, t[4:], K, e, ones)
    cp = g.movd('res+0(FP)', 'cp')
    cp.node.earliest = 12
    g.stp(o[0], o[1], cp, 0)
    g.stp(o[2], o[3], cp, 16)
    if sched:
        order, cyc = order_of(g, len(REGS))
    else:
        order = g.nodes
        cyc, _ = ooo(order)
    ml = maxlive(order)
    allocate(order)
    sys.stderr.write(f'mul {kind}: {len(order)} instructions, max live {ml}, estimated {cyc} cycles\n')
    return 'p256OrdMul', 'res, in1, in2 ' + ('[]uint64' if sl else '*p256OrdElement'), f'$0-{off[3]}', emit(order)


def fn_sqr_ord(kind, sl, sched, early=False):
    XR = ['R3', 'R4', 'R5', 'R6']
    KR = ['R7', 'R8', 'R9', 'R10']
    ER, ONE, CNT = 'R11', 'R12', 'R13'
    K, ev = consts(kind)
    off = (24, 48, 56) if sl else (8, 16, 24)
    pro = [f'\tMOVD\tin+{off[0]}(FP), R0', f'\tMOVD\tn+{off[1]}(FP), ' + CNT,
           f'\tLDP\t{kind}ordc<>+0(SB), ({KR[0]}, {KR[1]})', f'\tLDP\t{kind}ordc<>+16(SB), ({KR[2]}, {KR[3]})',
           f'\tMOVD\t$0x{ev:x}, {ER}', f'\tMOVD\t$-1, {ONE}',
           f'\tLDP\t(R0), ({XR[0]}, {XR[1]})', f'\tLDP\t16(R0), ({XR[2]}, {XR[3]})', '', 'loop:']
    g = G()
    x = [g.val(f'x{i}') for i in range(4)]
    k = [g.val(f'k{i}') for i in range(4)]
    e, ones = g.val('e'), g.val('ones')
    for v, r in zip(x + k + [e, ones], XR + KR + [ER, ONE]):
        v.reg = r
    t = square(g, x)
    r = reduce_ord(g, t[:4], k, kind)
    o = (finish_lazy if LAZY else finish_ord)(g, r, t[4:], k, e, ones, fixed=XR)
    pool = [r for r in REGS if r not in KR + [CNT, ER, ONE] + XR]
    if sched:
        order, cyc = order_of(g, len(pool) + 4, x)
    else:
        order = g.nodes
        cyc, _ = ooo(order)
    for v in k + [e, ones]:
        v.uses = []
    allocate(order, live_in=x, pool=XR + pool)
    epi = [f'\tSUB\t$1, {CNT}', f'\tCBNZ\t{CNT}, loop', '']
    if LAZY:                                # the last conditional subtraction
        epi += [f'\tADDS\t{KR[0]}, {XR[0]}, R14', f'\tADCS\t{KR[1]}, {XR[1]}, R15', f'\tADCS\tZR, {XR[2]}, R16', f'\tADCS\t{ER}, {XR[3]}, R17']
        epi += [f'\tCSEL\tCS, R{14 + j}, {XR[j]}, {XR[j]}' for j in range(4)]
    epi += ['\tMOVD\tres+0(FP), R0',
           f'\tSTP\t({XR[0]}, {XR[1]}), (R0)', f'\tSTP\t({XR[2]}, {XR[3]}), 16(R0)']
    sys.stderr.write(f'sqr {kind}: {len(order)} instructions in the loop, estimated {cyc} cycles\n')
    return 'p256OrdSqr', 'res, in ' + ('[]uint64' if sl else '*p256OrdElement') + ', n int', f'$0-{off[2]}', pro + emit(order) + epi


def main():
    global LAZY, AHEAD, MARGIN
    what, kind = sys.argv[1:3]
    opts = sys.argv[3:]
    LAZY = 'lazy' in opts
    for o in opts:
        if o.startswith('ahead='):
            AHEAD = int(o[6:])
        if o.startswith('margin='):
            MARGIN = int(o[7:])
    f = {'mul': fn_mul_ord, 'sqr': fn_sqr_ord}[what]
    name, sig, frame, body = f(kind, 'slice' in opts, 'sched' in opts, 'early' in opts)
    for o in opts:
        if o.startswith('name='):
            name = o[5:]
    nl = '\n'
    print(f"""// Code generated by csrc/gen.py {' '.join(sys.argv[1:])}; DO NOT EDIT.

//go:build arm64 && !purego

#include "textflag.h"

{nl.join(data(kind))}

// func {name}({sig})
TEXT ·{name}(SB), NOSPLIT|NOFRAME, {frame}""")
    print('\n'.join(body))
    print('\tRET')


if __name__ == '__main__':
    main()
