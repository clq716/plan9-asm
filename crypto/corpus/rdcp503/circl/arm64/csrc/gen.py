#!/usr/bin/env python3
"""Generates the arm64 multiplication and Montgomery reduction of the SIDH fields p503 and p751.

usage: python3 csrc/gen.py mulP503|rdcP503|mulP751|rdcP751 [--build | --hoist N] [--mfirst]
            [--name Func] > X_arm64.s

The kernels are written once as a graph of instructions on virtual registers. The program
order is, by default, that of a list scheduler for the Kunpeng 920B (two multiplications,
two flag-setting additions, three of both kinds and about six instructions per cycle;
MUL/UMULH latency 3, loads 4), keeping every carry chain contiguous because there is only
one flags register, and preferring the instructions on the longest remaining path.
--build keeps the order in which the kernel was written; --hoist N keeps it but moves each
multiplication up to N instructions earlier. A linear-scan allocator then maps the values
to the 26 free general registers; values that do not fit wait in vector registers (FMOVD).

mul: one level of subtractive Karatsuba on halves of n/2 words. Each half product is rows
of MUL/UMULH added in two carry chains; the three are independent. --mfirst computes the
middle product first so that its additions overlap the outer products.
rdc: p+1 = Q * 2^(64*zl + sh) with a short Q, and p = -1 mod 2^64, so the Montgomery
quotient words are the words of x itself. The words are taken in groups of up to zl,
which do not depend on each other: x += (group * Q) << sh at word group + zl. The carry
out of each group's addition is added to the next group's product, where it cannot
overflow, so no addition runs to the top word more than once."""
import sys

FREE = [f'R{i}' for i in [*range(0, 18), *range(19, 27)]]


class V:
    """A virtual register."""
    n = 0

    def __init__(s, name=''):
        V.n += 1
        s.id, s.name = V.n, name

    def __repr__(s):
        return f'%{s.id}{s.name}'


class Op:
    def __init__(s, mn, fmt, dsts, srcs, cls, lat, rf=False, wf=False, mem=None):
        s.mn, s.fmt, s.dsts, s.srcs, s.cls, s.lat, s.rf, s.wf, s.mem = mn, fmt, dsts, srcs, cls, lat, rf, wf, mem
        s.preds, s.succs, s.chain = [], [], None


class K:
    """Builds the instruction graph in a valid program order."""

    def __init__(s):
        s.ops, s.data = [], []

    def op(s, mn, fmt, dsts, srcs, cls='alu', lat=1, rf=False, wf=False, mem=None):
        o = Op(mn, fmt, dsts, [x for x in srcs if isinstance(x, V)], cls, lat, rf, wf, mem)
        s.ops.append(o)
        return o

    # operands: V or literal strings such as 'ZR'
    def _3(s, mn, a, b, cls='alu', lat=1, rf=False, wf=False, name=''):
        d = V(name)
        s.op(mn, lambda r, a=a, b=b, d=d: f'{mn}\t{r(b)}, {r(a)}, {r(d)}', [d], [a, b], cls, lat, rf, wf)
        return d

    def arg(s, name):
        d = V(name.split('+')[0])
        s.op('MOVD', lambda r: f'MOVD\t{name}, {r(d)}', [d], [], 'ld', 4)
        return d

    def addr(s, sym):
        d = V('p')
        s.op('MOVD', lambda r: f'MOVD\t${sym}(SB), {r(d)}', [d], [], 'alu', 1)
        return d

    def ldp(s, base, off, names=('', '')):
        a, b = V(names[0]), V(names[1])
        s.op('LDP', lambda r: f'LDP\t{off}({r(base)}), ({r(a)}, {r(b)})', [a, b], [base], 'ld', 4, mem=('ld', base, off, 16))
        return a, b

    def ld(s, base, off, name=''):
        a = V(name)
        s.op('MOVD', lambda r: f'MOVD\t{off}({r(base)}), {r(a)}', [a], [base], 'ld', 4, mem=('ld', base, off, 8))
        return a

    def load(s, base, n, off=0, name='x'):
        out = []
        for i in range(0, n - 1, 2):
            out += s.ldp(base, off + 8 * i, (f'{name}{i}', f'{name}{i+1}'))
        if n % 2:
            out.append(s.ld(base, off + 8 * n - 8, f'{name}{n-1}'))
        return out

    def stp(s, a, b, base, off):
        s.op('STP', lambda r: f'STP\t({r(a)}, {r(b)}), {off}({r(base)})', [], [a, b, base], 'st', 1, mem=('st', base, off, 16))

    def st(s, a, base, off):
        s.op('MOVD', lambda r: f'MOVD\t{r(a)}, {off}({r(base)})', [], [a, base], 'st', 1, mem=('st', base, off, 8))

    def store(s, vals, base, off=0):
        for i in range(0, len(vals) - 1, 2):
            s.stp(vals[i], vals[i + 1], base, off + 8 * i)
        if len(vals) % 2:
            s.st(vals[-1], base, off + 8 * len(vals) - 8)

    def mul(s, a, b, name=''): return s._3('MUL', a, b, 'mul', 3, name=name)
    def umulh(s, a, b, name=''): return s._3('UMULH', a, b, 'mul', 3, name=name)
    def adds(s, a, b): return s._3('ADDS', a, b, 'flag', 1, wf=True)
    def adcs(s, a, b): return s._3('ADCS', a, b, 'flag', 1, rf=True, wf=True)
    def adc(s, a, b): return s._3('ADC', a, b, 'alu', 1, rf=True)
    def subs(s, a, b): return s._3('SUBS', a, b, 'flag', 1, wf=True)   # a - b
    def sbcs(s, a, b): return s._3('SBCS', a, b, 'flag', 1, rf=True, wf=True)
    def sbc(s, a, b): return s._3('SBC', a, b, 'alu', 1, rf=True)
    def and_(s, a, b): return s._3('AND', a, b)
    def eor(s, a, b): return s._3('EOR', a, b)

    def sub1(s, a):
        """a - 1"""
        d = V('m')
        s.op('SUB', lambda r: f'SUB\t$1, {r(a)}, {r(d)}', [d], [a], 'alu', 1)
        return d

    def cmp1(s, a):
        """carry = 1 if a >= 1 (unsigned)"""
        s.op('CMP', lambda r: f'CMP\t$1, {r(a)}', [], [a], 'flag', 1, wf=True)

    def cset(s, cond, name='c'):
        d = V(name)
        s.op('CSET', lambda r: f'CSET\t{cond}, {r(d)}', [d], [], 'alu', 1, rf=True)
        return d

    def extr(s, lo, hi, n):
        """(hi:lo) >> n"""
        d = V()
        s.op('EXTR', lambda r: f'EXTR\t${n}, {r(lo)}, {r(hi)}, {r(d)}', [d], [lo, hi], 'alu', 1)
        return d

    def lsl(s, a, n):
        d = V()
        s.op('LSL', lambda r: f'LSL\t${n}, {r(a)}, {r(d)}', [d], [a], 'alu', 1)
        return d

    def lsr(s, a, n):
        d = V()
        s.op('LSR', lambda r: f'LSR\t${n}, {r(a)}, {r(d)}', [d], [a], 'alu', 1)
        return d

    def addsh(s, a, b, n):
        """a + (b << n)"""
        d = V()
        s.op('ADD', lambda r: f'ADD\t{r(b)}<<{n}, {r(a)}, {r(d)}', [d], [a, b], 'alu', 2)
        return d

    def neg(s, a):
        d = V('mask')
        s.op('NEG', lambda r: f'NEG\t{r(a)}, {r(d)}', [d], [a], 'alu', 1)
        return d

    # ------------------------------------------------------------ multi-word pieces

    def add_chain(s, a, b, carry_out=True, last_light=False, sub=False):
        """a + b (or a - b) word by word, len(a) >= len(b), missing words of b are ZR.
        Returns the words and the carry (CSET HS) if carry_out; last_light ends with ADC/SBC."""
        first, mid, light = (s.subs, s.sbcs, s.sbc) if sub else (s.adds, s.adcs, s.adc)
        out = []
        for j in range(len(a)):
            bj = b[j] if j < len(b) else 'ZR'
            if j == len(a) - 1 and last_light and j:
                out.append(light(a[j], bj))
            else:
                out.append((mid if j else first)(a[j], bj))
        return out, (s.cset('HS') if carry_out and not last_light else None)

    def rows(s, xs, ys, fold=None):
        """Product of the word lists xs (multipliers, one row each) and ys: len(xs)+len(ys) words.
        A multiplier may be a function that loads it. fold = (register, shift, word): adds
        register << shift at that word of the product. It is added to the high half of a
        product in the last row before that enters the carry chain; the caller makes sure
        this cannot overflow."""
        n, k = len(ys), len(xs)
        get = lambda m: m() if callable(m) else m

        def hi(r, m, j):
            v = s.umulh(m, ys[j], 'hi')
            if fold and r == k - 1 and r + j + 1 == fold[2]:
                v = s.addsh(v, fold[0], fold[1])
            return v

        m = get(xs[0])
        acc = [s.mul(m, ys[j], 'lo') for j in range(n)]
        top = hi(0, m, n - 1)
        for j in range(n - 1):
            acc[j + 1] = (s.adcs if j else s.adds)(acc[j + 1], hi(0, m, j))
        acc.append(s.adc(top, 'ZR') if n > 1 else top)
        out = [acc.pop(0)]
        for r in range(1, k):
            m = get(xs[r])
            for j in range(n):
                acc[j] = (s.adcs if j else s.adds)(acc[j], s.mul(m, ys[j], 'lo'))
            top = s.cset('HS', 't')
            for j in range(n - 1):
                acc[j + 1] = (s.adcs if j else s.adds)(acc[j + 1], hi(r, m, j))
            acc.append(s.adc(top, hi(r, m, n - 1)))
            out.append(acc.pop(0))
        return out + acc


# ---------------------------------------------------------------- kernels

def limbs(v, n):
    return [(v >> (64 * i)) & (2**64 - 1) for i in range(n)]


def rdc(k, n, zl, sh, p1, groups):
    """z = (x + m*p) / 2^(64n) for the n-word p with p+1 = Q*2^(64*zl+sh)"""
    q = p1 >> (64 * zl + sh)
    Q = limbs(q, (q.bit_length() + 63) // 64)
    k.data = Q
    xp = k.arg('x+8(FP)')
    qp = k.addr('q<>')
    qr = k.load(qp, len(Q), name='q')
    word = {}

    def w(i):
        if i not in word:
            j = i & ~1
            word[j], word[j + 1] = k.ldp(xp, 8 * j, (f'x{j}', f'x{j+1}'))
        return word[i]

    a, carry = 0, None
    for gi, g in enumerate(groups):
        last = gi == len(groups) - 1
        G = [w(a + i) for i in range(g)]
        # the carry of the previous group's addition belongs to word len(Q) of this product, bit 64-sh
        fold = (carry, 64 - sh, len(Q)) if carry else None
        if fold:
            j = len(Q) - g   # the high half of last row * Q[j] lands there, it is below Q[j]
            assert 0 <= j < len(Q) and Q[j] <= 2**64 - 2**(64 - sh)
        P = k.rows(G, qr, fold=fold)
        base = a + zl
        ns = len(P) + 1
        assert base + ns <= 2 * n and (not last or base + ns == 2 * n), (base, ns)
        for j in range(ns):
            s = k.lsl(P[0], sh) if j == 0 else k.lsr(P[-1], 64 - sh) if j == len(P) else k.extr(P[j - 1], P[j], 64 - sh)
            if j == ns - 1 and last:
                word[base + j] = k.adc(w(base + j), s)
            else:
                word[base + j] = (k.adcs if j else k.adds)(w(base + j), s)
        if not last:
            carry = k.cset('HS')
            assert ns - g == len(Q) + 1  # the carry lands on word len(Q) of the next product, bit 64-sh
        a += g
    assert a == n
    zp = k.arg('z+0(FP)')
    k.store([word[n + i] for i in range(n)], zp)


def absdiff(k, a, b):
    """|a - b| and 1 if a < b"""
    d, _ = k.add_chain(a, b, carry_out=False, sub=True)
    sign = k.cset('LO', 's')
    mask = k.neg(sign)
    e = [k.eor(x, mask) for x in d]
    r, _ = k.add_chain(e, [sign], carry_out=False)
    return r, sign


def mul(k, n, mfirst=False):
    """z = x*y with one level of subtractive Karatsuba: L = xl*yl, H = xh*yh,
    M = |xl-xh|*|yl-yh|, z = L + (L + H -+ M)*B + H*B^2 with B = 2^(64h).
    L and H wait in z. mfirst: M, then L and L -+ M, then H and the rest, so that
    the additions overlap the products."""
    h = n // 2
    zp, xp, yp = k.arg('z+0(FP)'), k.arg('x+8(FP)'), k.arg('y+16(FP)')
    lazy = lambda p, off: [lambda i=i: k.ld(p, off + 8 * i) for i in range(h)]

    def diffs():
        dx, ex = absdiff(k, k.load(xp, h, name='xl'), k.load(xp, h, 8 * h, name='xh'))
        dy, ey = absdiff(k, k.load(yp, h, name='yl'), k.load(yp, h, 8 * h, name='yh'))
        s = k.eor(ex, ey)          # 1: (xl-xh)(yl-yh) < 0, the middle term is L + H + M
        return dx, dy, k.sub1(s)   # all ones when M is subtracted

    def lmm(L, M, neg):
        """U = L + (M ^ neg) + (neg & 1): L - M or L + M in 2h+1 words"""
        k.cmp1(neg)
        U = [k.adcs(L[j], k.eor(M[j], neg)) for j in range(2 * h)]
        return U + [k.adc(neg, 'ZR')]

    def add_h(U, H):
        mid = [(k.adcs if j else k.adds)(U[j], H[j]) for j in range(2 * h)]
        return mid + [k.adc(U[2 * h], 'ZR')]

    if mfirst:
        dx, dy, neg = diffs()
        M = k.rows(dx, dy)
        L = k.rows(lazy(xp, 0), k.load(yp, h, name='yl'))
        k.store(L[:h], zp)
        U = lmm(L, M, neg)
        k.store(L[h:], zp, 8 * h)
        H = k.rows(lazy(xp, 8 * h), k.load(yp, h, 8 * h, name='yh'))
        mid = add_h(U, H)
        out, _ = k.add_chain(L[h:] + H, mid, carry_out=False, last_light=True)
        k.store(out, zp, 8 * h)
        return
    L = k.rows(lazy(xp, 0), k.load(yp, h, name='yl'))
    k.store(L, zp)
    H = k.rows(lazy(xp, 8 * h), k.load(yp, h, 8 * h, name='yh'))
    k.store(H, zp, 16 * h)
    dx, dy, neg = diffs()
    M = k.rows(dx, dy)
    U = lmm(k.load(zp, 2 * h, name='l'), M, neg)
    mid = add_h(U, k.load(zp, 2 * h, 16 * h, name='h'))
    out, _ = k.add_chain(k.load(zp, 3 * h, 8 * h, name='t'), mid, carry_out=False, last_light=True)
    k.store(out, zp, 8 * h)


# ---------------------------------------------------------------- scheduling

# per cycle: two MUL/UMULH, two flag-setting instructions, three of both kinds together,
# four simple ones, two loads, two stores, six in total. Time is counted in half cycles.
LIMIT = {'mul': 2, 'flag': 2, 'heavy': 3, 'alu': 4, 'ld': 2, 'st': 2, 'all': 6}


def graph(ops):
    """Dependencies (latencies in half cycles) and carry chains. A chain starts at an
    instruction that sets the flags without reading them; all that read them follow it."""
    defs, chains, cur, mems = {}, [], None, []
    for i, o in enumerate(ops):
        o.i, o.preds, o.succs, o.chain = i, [], [], None
        for v in o.srcs:
            p = defs[v]
            o.preds.append((p, 2 * p.lat))
        if o.mem:
            kind, base, off, size = o.mem
            for q in mems:   # same base register and overlapping bytes, at least one a store
                k2, b2, o2, s2 = q.mem
                if b2 is base and off < o2 + s2 and o2 < off + size and 'st' in (kind, k2):
                    o.preds.append((q, 14 if k2 == 'st' and kind == 'ld' else 1))
            mems.append(o)
        for v in o.dsts:
            defs[v] = o
        if o.wf and not o.rf:
            cur = [o]
            chains.append(cur)
            o.chain = cur
        elif o.rf:
            assert cur is not None, o.mn
            o.preds.append((cur[-1], 1))   # a carry chain runs at about two words per cycle
            cur.append(o)
            o.chain = cur
    for o in ops:
        for p, l in o.preds:
            p.succs.append((o, l))
    for o in reversed(ops):
        o.height = max([l + s.height for s, l in o.succs], default=2 * o.lat)
    return chains


def hoist(ops, dist):
    """Moves multiplications (and loads) up to dist[cls] instructions earlier, never above
    their inputs, so that they start before the carry chains that use them reach them.
    The chains themselves stay in place and contiguous."""
    pos = {o: i for i, o in enumerate(ops)}
    key = {}
    for i, o in enumerate(ops):
        d = dist.get(o.cls if o.mn not in ('MUL', 'UMULH') else 'mul', 0)
        lo = max([key[p] for p, _ in o.preds], default=-1)
        key[o] = max(lo + 1e-3, i - d) if d else max(lo + 1e-3, i)
        # keep the relative order of moved instructions
    out = sorted(ops, key=lambda o: (key[o], pos[o]))
    # the sort may not break dependencies: check
    seen = set()
    for o in out:
        assert all(p in seen for p, _ in o.preds), o.mn
        seen.add(o)
    return out


def ideal(ops, regs):
    """List schedule for an out-of-order core that renames the flags: the issue time of
    every instruction, longest remaining path first, with a bound on live values."""
    users = {}
    for o in ops:
        for v in o.srcs:
            users[v] = users.get(v, 0) + 1
    left = dict(users)
    ready_at = {o: 0 for o in ops}
    npred = {o: len(o.preds) for o in ops}
    ready = [o for o in ops if not o.preds]
    t, done, live = 0, 0, 0
    used = {}

    def grow(o):
        return sum(1 for v in o.dsts if users.get(v)) - sum(1 for v in set(o.srcs) if left[v] == o.srcs.count(v))

    while done < len(ops):
        u = used.setdefault(t // 2, dict.fromkeys(LIMIT, 0))
        cand = sorted([o for o in ready if ready_at[o] <= t], key=lambda o: (-o.height, o.i))
        issued = []
        for o in cand:
            c = o.cls
            if u['all'] >= LIMIT['all'] or u[c] >= LIMIT[c] or (c in ('mul', 'flag') and u['heavy'] >= LIMIT['heavy']):
                continue
            g = grow(o)
            if g > 0 and live + g > regs:
                continue
            u['all'] += 1
            u[c] += 1
            if c in ('mul', 'flag'):
                u['heavy'] += 1
            issued.append(o)
            live += g
            for v in o.srcs:
                left[v] -= 1
        if not issued and cand and all(ready_at[o] <= t for o in ready) and not any(
                ready_at[o] > t for o in ops if npred[o] == 0 and not hasattr(o, 'time') and o not in ready):
            # every ready instruction would exceed the register bound: take the best one anyway
            if all(u[k] == 0 for k in u):
                o = cand[0]
                issued.append(o)
                live += grow(o)
                for v in o.srcs:
                    left[v] -= 1
                u['all'] += 1
        for o in issued:
            o.time = t
            ready.remove(o)
            done += 1
            for s, l in o.succs:
                ready_at[s] = max(ready_at[s], t + l)
                npred[s] -= 1
                if npred[s] == 0:
                    ready.append(s)
        t += 1
    return max(o.time for o in ops)


def order(ops, chains):
    """Program order: a topological order with every carry chain contiguous, following the
    ideal issue times. A chain is placed once all chains it needs are placed; the simple
    instructions it needs are pulled in front of it."""
    placed, out = set(), []
    need = {}
    for ch in chains:
        seen, stack = set(), list(ch)
        while stack:
            x = stack.pop()
            for p, _ in x.preds:
                if p not in seen:
                    seen.add(p)
                    if p.chain is None:
                        stack.append(p)
        need[id(ch)] = [p for p in seen if p.chain is not None and p.chain is not ch]

    def free_of_chains(o):
        """o and its unplaced ancestors include no instruction of a chain"""
        seen, stack = set(), [o]
        while stack:
            x = stack.pop()
            for p, _ in x.preds:
                if p not in placed and p not in seen:
                    if p.chain is not None:
                        return False
                    seen.add(p)
                    stack.append(p)
        return True

    def pull(o):
        if o in placed:
            return
        for p, _ in sorted(o.preds, key=lambda pl: (pl[0].time, pl[0].i)):
            if p.chain is None:
                pull(p)
        placed.add(o)
        out.append(o)

    pending = sorted(ops, key=lambda o: (o.time, o.i))
    while pending:
        for o in pending:
            if o.chain is None:
                if free_of_chains(o):
                    pull(o)
                    break
            elif o.chain[0] is o and all(p in placed for p in need[id(o.chain)]):
                for m in o.chain:
                    pull(m)
                break
        else:
            raise RuntimeError('no instruction can be placed')
        pending = [o for o in pending if o not in placed]
    return out


# ---------------------------------------------------------------- registers

def allocate(ops, free=FREE):
    """Linear scan over the program order. Values without a register wait in D registers."""
    last, uses = {}, {}
    for i, o in enumerate(ops):
        for v in o.srcs:
            last[v] = i
            uses.setdefault(v, []).append(i)
    reg, pool, spill, fpool, lines = {}, list(free), {}, [f'F{i}' for i in range(32)], []

    def take(i, keep):
        if pool:
            return pool.pop(0)
        # move the value whose next use is farthest away to a D register
        def nxt(v):
            return min([j for j in uses.get(v, []) if j > i], default=1 << 30)
        v = max((v for v in reg if v not in keep), key=nxt)
        if v not in spill:
            spill[v] = fpool.pop(0)
            lines.append(f'FMOVD\t{reg[v]}, {spill[v]}')
        return reg.pop(v)

    for i, o in enumerate(ops):
        keep = set(o.srcs) | set(o.dsts)
        for v in o.srcs:
            if v not in reg:
                r = take(i, keep)
                lines.append(f'FMOVD\t{spill[v]}, {r}')
                reg[v] = r
        names = {v: reg[v] for v in o.srcs}
        dying = [v for v in dict.fromkeys(o.srcs) if last[v] == i]
        mem = o.cls in ('ld', 'st')
        if not mem:
            for v in dying:
                pool.insert(0, reg.pop(v))
        for v in o.dsts:
            r = take(i, keep)
            names[v] = r
            if v in last:
                reg[v] = r
            else:
                pool.insert(0, r)   # written, never read
        if mem:
            for v in dying:
                pool.insert(0, reg.pop(v))
        for v in dying:
            if v in spill:
                fpool.append(spill.pop(v))
        lines.append(o.fmt(lambda v: v if isinstance(v, str) else names[v]))
    return lines


def emit(name, sig, frame, k, ops, fn):
    print(f"""// Code generated by csrc/gen.py {' '.join(sys.argv[1:])}. DO NOT EDIT.

//go:build arm64 && !purego

#include "textflag.h"
""")
    if k.data:
        for i, w in enumerate(k.data):
            print(f'DATA\tq<>+{8*i:#04x}(SB)/8, ${w:#018x}')
        print(f'GLOBL\tq<>(SB), RODATA|NOPTR, ${8*len(k.data)}\n')
    print(f'// func {fn}({sig})')
    print(f'TEXT ·{fn}(SB), NOSPLIT, ${frame}')
    for l in allocate(ops):
        print('\t' + l)
    print('\tRET')


def main():
    name = sys.argv[1]
    arg = lambda f, d: sys.argv[sys.argv.index(f) + 1] if f in sys.argv else d
    k = K()
    p503 = 2**250 * 3**159 - 1
    p751 = 2**372 * 3**239 - 1
    if name == 'rdcP503':
        rdc(k, 8, 3, 56, p503 + 1, [3, 3, 2])
    elif name == 'rdcP751':
        rdc(k, 12, 5, 52, p751 + 1, [4, 4, 4])
    elif name == 'mulP503':
        mul(k, 8, '--mfirst' in sys.argv)
    elif name == 'mulP751':
        mul(k, 12, '--mfirst' in sys.argv)
    else:
        sys.exit(__doc__)
    ops = k.ops
    chains = graph(ops)
    if '--hoist' in sys.argv:
        ops = hoist(ops, {'mul': int(arg('--hoist', 0)), 'ld': 12})
    elif '--build' not in sys.argv:
        ideal(ops, 24)
        ops = order(ops, chains)
    sig = 'z *Fp, x *FpX2' if name.startswith('rdc') else 'z *FpX2, x, y *Fp'
    emit(name, sig, '0-16' if name.startswith('rdc') else '0-24', k, ops, arg('--name', name))


if __name__ == '__main__':
    main()
