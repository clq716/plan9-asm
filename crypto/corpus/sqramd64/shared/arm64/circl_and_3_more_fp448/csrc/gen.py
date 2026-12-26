#!/usr/bin/env python3
"""Prints one arm64 function for arithmetic modulo p = 2^448-2^224-1 (Curve448).

usage: python3 csrc/gen.py mul > mul_arm64.s

Field elements are seven 64-bit limbs, any value below 2^448. 2^448 = 2^224+1
(mod p), so a carry k out of the top limb is worth k at limb 0 plus k<<32 at limb 3."""
import sys

N = 7

class Asm:
    def __init__(s, used=()):
        s.out = []
        s.pool = [f'R{i}' for i in [*range(0, 18), *range(19, 27)] if f'R{i}' not in used]
    def alloc(s, n=1):
        if len(s.pool) < n: raise RuntimeError('out of registers')
        return [s.pool.pop(0) for _ in range(n)]
    def free(s, *r):
        for x in r:
            assert x not in s.pool and x.startswith('R'), x
        s.pool += r
    def __call__(s, op, *a): s.out.append('\t' + op + ('\t' + ', '.join(a) if a else ''))
    def note(s, t): s.out.append('\n\t// ' + t)

class Mem:
    def __init__(s, base, off=0): s.base, s.off = base, off
    def at(s, i): return f'{s.off + 8*i}({s.base})'

class Saved(Mem):
    """an element whose address is stored in memory"""

def load(a, v):
    if isinstance(v, list): return v
    r = a.alloc(N)
    for i in range(0, N-1, 2): a('LDP', v.at(i), f'({r[i]}, {r[i+1]})')
    a('MOVD', v.at(N-1), r[N-1])
    return r

def store(a, v, r):
    for i in range(0, N-1, 2): a('STP', f'({r[i]}, {r[i+1]})', v.at(i))
    a('MOVD', r[N-1], v.at(N-1))

def finish(a, r, dst):
    """Result r goes to memory, or stays in registers if dst is a list."""
    if isinstance(dst, list): dst[:] = r
    elif isinstance(dst, Saved):
        p, = a.alloc()
        a('MOVD', dst.at(0), p); store(a, Mem(p), r); a.free(p, *r)
    else:
        store(a, dst, r); a.free(*r)

def chain(a, op, first, src, dst):
    """dst += src (op ADC) or dst -= src (op SBC) as one carry chain"""
    for i, (s, d) in enumerate(zip(src, dst)):
        a(first if i == 0 else op + 'S', s, d)

def fold(a, l, k, sub=False, twice=True):
    """l += k*(2^224+1), or l -= ..., for a carry (borrow) k < 2^32, which is freed.
    After a second carry the value is below 4*2^224 (after a second borrow it is
    above 2^448-2^225), so that one ends in limb 3."""
    op, first = ('SBC', 'SUBS') if sub else ('ADC', 'ADDS')
    t, = a.alloc()
    for again in range(1 + twice):
        a('LSL', '$32', k, t)
        n = 4 if again else N
        chain(a, op, first, ([k, 'ZR', 'ZR', t] + ['ZR'] * 3)[:n-1], l)
        last = not twice or again
        a(op + ('' if last else 'S'), t if n == 4 else 'ZR', l[n-1])
        if not last: a('CSET', 'LO' if sub else 'HS', k)
    a.free(t, k)

def reduce(a, l, h):
    """l = l + h*2^448 mod p; h is freed. With h = u + v*2^224:
    h*2^448 = (u + 2v*2^224) + (v + u*2^224) + v*2^448 - v*2^448, that is
    h*(2^224+1) = u + 2v*2^224 + v + u*2^224 (mod p)."""
    d3, d4, d5, d6, top = a.alloc(5)
    a('AND', '$0xffffffff00000000', h[3], d3)
    a('EXTR', '$63', h[3], h[4], d4)
    a('ADD', h[3], d3)
    a('EXTR', '$63', h[4], h[5], d5)
    a('EXTR', '$63', h[5], h[6], d6)
    a('LSR', '$63', h[6], top)
    chain(a, 'ADC', 'ADDS', h[:3] + [d3, d4, d5, d6], l)
    a('ADC', 'ZR', top)
    a.free(d3, d4, d5, d6)
    r = a.alloc(1) + h[4:7] + h[:3]
    for d, x in zip(r, (3, 4, 5, 6, 0, 1, 2)): a('EXTR', '$32', h[x], h[(x+1) % N], d)
    chain(a, 'ADC', 'ADDS', r, l)
    a('ADC', 'ZR', top)
    a.free(h[3], *r)
    fold(a, l, top)

def mul(a, dst, x, y, done=()):
    """dst = x*y. y is read limb by limb; registers in done are free after that."""
    x = load(a, x); lows = []
    for i in range(N):
        yi, *t = a.alloc(3)
        a('MOVD', y.at(i), yi)
        if i == N-1: a.free(*done)
        if i == 0:
            acc = a.alloc(N)
            for j in range(N): a('MUL', yi, x[j], acc[j])
            hi0 = 1
            carry = None
        else:
            for j in range(N):
                if j == 0: a('MUL', yi, x[0], t[0])
                if j < N-1: a('MUL', yi, x[j+1], t[(j+1) % 2])
                a('ADCS' if j else 'ADDS', t[j % 2], acc[j])
            carry, = a.alloc()
            a('CSET', 'HS', carry)
        for j in range(N-1):
            if j == 0: a('UMULH', yi, x[0], t[0])
            a('UMULH', yi, x[j+1], t[(j+1) % 2] if j < N-2 else yi)
            a('ADCS' if j else 'ADDS', t[j % 2], acc[j+1])
        a('ADC', carry or 'ZR', yi)
        a.free(*t, *([carry] if carry else []))
        lows.append(acc[0]); acc = acc[1:] + [yi]
    a.free(*x)
    reduce(a, lows, acc)
    finish(a, lows, dst)

def sqr(a, dst, x):
    """dst = x^2: the 21 mixed products once, doubled, plus the seven squares."""
    x = load(a, x)
    r = a.alloc(N+1)                             # r[k] is limb k; mixed products start at limb 1
    t = a.alloc(2)
    for j in range(1, N): a('MUL', x[0], x[j], r[j])
    for j in range(1, N):
        d = t[j % 2] if j < N-1 else r[N]
        a('UMULH', x[0], x[j], d)
        if j < N-1: a('ADDS' if j == 1 else 'ADCS', d, r[j+1])
    a('ADC', 'ZR', r[N])
    for i in range(1, N-1):
        for j in range(i+1, N):
            a('MUL', x[i], x[j], t[j % 2])
            a('ADDS' if j == i+1 else 'ADCS', t[j % 2], r[i+j])
        carry = 'ZR'
        if i < N-2:
            carry, = a.alloc()
            a('CSET', 'HS', carry)
        for j in range(i+1, N-1):
            a('UMULH', x[i], x[j], t[j % 2])
            a('ADDS' if j == i+1 else 'ADCS', t[j % 2], r[i+j+1])
        r += a.alloc()
        a('UMULH', x[i], x[N-1], r[i+N])
        a('ADC', carry, r[i+N])
        if carry != 'ZR': a.free(carry)
    r += a.alloc()                               # double without touching the flags
    a('LSR', '$63', r[12], r[13])
    for k in range(12, 1, -1): a('EXTR', '$63', r[k-1], r[k], r[k])
    a('LSL', '$1', r[1], r[1])
    a('MUL', x[0], x[0], r[0])
    for i in range(N):
        a('UMULH', x[i], x[i], t[1])
        if i:
            a('MUL', x[i], x[i], t[0])
            a('ADCS', t[0], r[2*i])
        a('ADDS' if i == 0 else 'ADCS' if i < N-1 else 'ADC', t[1], r[2*i+1])
    a.free(*t, *x)
    reduce(a, r[:N], r[N:])
    finish(a, r[:N], dst)

def overlapped(op, first, carry):
    """dst = x+y or x-y with low latency. The chains for the plain result r, for
    u = r +- (2^224+1) and for v = u +- (2^224+1) run one limb behind each other;
    the carries of the first two decide which one is the result. v differs from u
    only in the lower limbs, see fold."""
    def f(a, dst, x, y):
        x, y = load(a, x), load(a, y)
        phi, c = a.alloc(2)
        a('MOVD', '$1<<32', phi)
        chain(a, op, first, y, x)
        a('CSET', carry, c); a.free(*y)
        u = a.alloc(N)
        for i, k in enumerate(['$1', 'ZR', 'ZR', phi] + ['ZR'] * 3): a(op + 'S' if i else first, k, x[i], u[i])
        d, *v = a.alloc(5)
        a('CSET', carry, d)
        for i, k in enumerate(['$1', 'ZR', 'ZR', phi]): a((op + 'S' if i < 3 else op) if i else first, k, u[i], v[i])
        a('CMP', '$0', d)
        for p, q in zip(u, v): a('CSEL', 'EQ', p, q, p)
        a('CMP', '$0', c)
        for p, q in zip(x, u): a('CSEL', 'EQ', p, q, p)
        a.free(phi, c, d, *u, *v)
        finish(a, x, dst)
    return f

add = overlapped('ADC', 'ADDS', 'HS')
sub = overlapped('SBC', 'SUBS', 'LO')

def addsub(a, s, d, x, y):
    """s = x+y and d = x-y"""
    x, y = load(a, x), load(a, y)
    q = a.alloc(N); k, = a.alloc()
    for i in range(N): a('ADCS' if i else 'ADDS', y[i], x[i], q[i])
    a('CSET', 'HS', k)
    chain(a, 'SBC', 'SUBS', y, x)
    b = y.pop()
    a('CSET', 'LO', b); a.free(*y)
    fold(a, q, k); finish(a, q, s)
    fold(a, x, b, sub=True); finish(a, x, d)

A24 = 39082

def scale(a, x, plus=None):
    """returns 39082*x, or 39082*x + plus, in new registers; plus is freed"""
    k, = a.alloc()
    a('MOVD', f'${A24}', k)
    r = a.alloc(N); t = a.alloc(min(2, len(a.pool)))
    c = 'ZR'
    for i in range(N): a('MUL', k, x[i], r[i])
    if plus:
        chain(a, 'ADC', 'ADDS', plus, r)
        c = plus[0]
        a('CSET', 'HS', c); a.free(*plus[1:])
    for i in range(N):
        d = t[i % len(t)] if i < N-1 else k
        a('UMULH', k, x[i], d)
        if i < N-1: a('ADCS' if i else 'ADDS', d, r[i+1])
    a('ADC', c, k)
    if plus: a.free(c)
    a.free(*t)
    fold(a, r, k)
    return r

def mula24(a, dst, x):
    x = load(a, x)
    r = scale(a, x)
    a.free(*x)
    finish(a, r, dst)

def suba24(a, e, f, S, T):
    """e = S-T and f = 39082*e + T for S = (x+z)^2, T = (x-z)^2.

    The subtraction cannot borrow a second time. That needs T-S > p, so S <= 2^224.
    A folded product is that small only if it was not folded at all, so x+z <= 2^112
    had no carry and S = (x+z)^2. For x >= z then T <= S; for x < z the value x-z is
    p-(z-x), so T = (z-x)^2 + m*p, m <= 1, and T-S <= p.
    Folding f once, after the addition, gives the same bytes as folding the product
    and the sum: both yield the integer 39082*e + T itself if it is at most 2^224
    and otherwise the only representative between 2^224+1 and 2^448-1."""
    x, y = load(a, S), load(a, T)
    k, = a.alloc()
    chain(a, 'SBC', 'SUBS', y, x)
    a('CSET', 'LO', k)
    fold(a, x, k, sub=True, twice=False)
    if not isinstance(e, list): store(a, e, x)
    r = scale(a, x, y)
    if isinstance(e, list): e[:] = x
    else: a.free(*x)
    finish(a, r, f)

def binary(op):
    def f(a):
        a('MOVD', 'z+0(FP)', 'R0'); a('MOVD', 'x+8(FP)', 'R1'); a('MOVD', 'y+16(FP)', 'R2')
        x = load(a, Mem('R1')); a.free('R1')
        if op is mul: mul(a, Mem('R0'), x, Mem('R2'), ['R2'])
        else: op(a, Mem('R0'), x, Mem('R2'))
    return f

def unary(op):
    def f(a):
        a('MOVD', 'z+0(FP)', 'R0'); a('MOVD', 'x+8(FP)', 'R1')
        op(a, Mem('R0'), Mem('R1'))
    return f

def addsub_(a):
    a('MOVD', 'x+0(FP)', 'R0'); a('MOVD', 'y+8(FP)', 'R1')
    addsub(a, Mem('R0'), Mem('R1'), Mem('R0'), Mem('R1'))

# SVE part, 256-bit vectors only. Go's assembler does not know SVE.

def reg(x): return 31 if x == 'RSP' else int(x[1:])

SVE = {  # text, encoding; d, n, m: vectors, i: immediate, x: base register
    'ld1d':  ('ld1d {{z{d}.d}}, p0/z, [{x}, {y}, lsl #3]', lambda d, x, y: 0xa5e04000 | reg(y) << 16 | reg(x) << 5 | d),
    'st1d':  ('st1d {{z{d}.d}}, p0, [{x}, {y}, lsl #3]', lambda d, x, y: 0xe5e04000 | reg(y) << 16 | reg(x) << 5 | d),
    'ptrue': ('ptrue p0.d', lambda: 0x25d8e3e0),
    'tbl':   ('tbl z{d}.b, {{z{n}.b}}, z{m}.b', lambda d, n, m: 0x05203000 | m << 16 | n << 5 | d),
    'ext':   ('ext z{d}.b, z{d}.b, z{m}.b, #{i}', lambda d, m, i: 0x05200000 | i >> 3 << 16 | (i & 7) << 10 | m << 5 | d),
    'mov':   ('movprfx z{d}, z{n}', lambda d, n: 0x0420bc00 | n << 5 | d),
    'dup':   ('mov z{d}.d, z{n}.d[{i}]', lambda d, n, i: 0x05282000 | (i >> 1) << 22 | (i & 1) << 20 | n << 5 | d),
    'add':   ('add z{d}.d, z{n}.d, z{m}.d', lambda d, n, m: 0x04e00000 | m << 16 | n << 5 | d),
    'sub':   ('sub z{d}.d, z{n}.d, z{m}.d', lambda d, n, m: 0x04e00400 | m << 16 | n << 5 | d),
    'lsl':   ('lsl z{d}.d, z{n}.d, #{i}', lambda d, n, i: 0x04a09c00 | (i >> 5) << 22 | (i & 31) << 16 | n << 5 | d),
    'asr':   ('asr z{d}.d, z{n}.d, #{i}', lambda d, n, i: 0x04a09000 | (64-i & 31) << 16 | n << 5 | d),
    'low':   ('and z{d}.d, z{d}.d, #0x1ffffffffffffff', lambda d: 0x05800000 | (1 << 12 | 56) << 5 | d),
    'cntd':  ('cntd {x}', lambda x: 0x04e0e3e0 | reg(x)),
    'mul':   ('mul z{d}.d, p0/m, z{d}.d, z{m}.d', lambda d, m: 0x04d00000 | m << 5 | d),
    'umulh': ('umulh z{d}.d, p0/m, z{d}.d, z{m}.d', lambda d, m: 0x04d30000 | m << 5 | d),
    'mla':   ('mla z{d}.d, p0/m, z{n}.d, z{m}.d', lambda d, n, m: 0x04c04000 | m << 16 | n << 5 | d),
}

IDX = 'R26'     # scratch register for addresses of the SVE part

class Vec:
    def __init__(s, a): s.a, s.pool = a, list(range(32))
    def alloc(s, n=1):
        r, s.pool = s.pool[:n], s.pool[n:]
        if len(r) < n: raise RuntimeError('out of vectors')
        return r if n > 1 else r[0]
    def free(s, *r): s.pool += r
    def __call__(s, op, **k):
        text, enc = SVE[op]
        name = {q: 'sp' if k[q] == 'RSP' else k[q].replace('R', 'x') for q in 'xy' if q in k}
        s.a('WORD', f'${enc(**k):#x} // ' + text.format(**{**k, **name}))
    def mem(s, op, d, m, i):
        """loads or stores four words at m.at(i)"""
        s.a('MOVD', f'${m.off // 8 + i}', IDX)
        s(op, d=d, x=m.base, y=IDX)

def vinit(a, v):
    """predicate and the two vectors that select the digits"""
    tab, = a.alloc()
    a('MOVD', '$digits<>(SB)', tab)
    v('ptrue'); v.idx = v.alloc(2)
    for i in range(2): v.mem('ld1d', v.idx[i], Mem(tab), 4*i)
    a.free(tab)

def unpack(v, x):
    """the element at x as eight 56-bit digits: two vectors of four"""
    r = v.alloc(2)
    for i in range(2): v.mem('ld1d', r[i], x, 3*i); v('tbl', d=r[i], n=r[i], m=v.idx[i])
    return r

def vmul(v, out, x, y):
    """writes the eight digits of x*y, each below 2^62, to memory at out.

    With t = 2^56, t^8 = t^4+1 (mod p). For each digit pair b_j, b_j+4 of y the vectors
    L + H*t^4 = x*t^j are multiplied by b_j + b_j+4*t^4:
    low half U+V, high half W-U with U = L*b_j, V = H*b_j+4, W = (L+H)*(b_j+b_j+4).
    A sum T of products is kept as its low 64 bits and as h, the sum of the products
    shifted right by 57 bits each. T/2^57 - h is less than 8 for U+V and between -4 and
    4 for W-U, so T - 2^57*h follows from the low 64 bits. No multiple of p is added:
    the digits represent the product with powers of t above 7 replaced, which is at
    most 2^224 only if x*y is, and so the packed result has the bytes of the scalar code."""
    l, h = unpack(v, x); b = unpack(v, y)
    s = v.alloc(); v('add', d=s, n=l, m=h)
    b.append(v.alloc()); v('add', d=b[2], n=b[0], m=b[1])
    c = v.alloc(3)
    for i in range(3): v('lsl', d=c[i], n=b[i], i=7)
    acc = [None] * 3
    for j in range(4):
        if j:
            L, H, M = v.alloc(3)
            v('mov', d=L, n=h); v('ext', d=L, m=l, i=32-8*j)
            v('mov', d=H, n=s); v('ext', d=H, m=h, i=32-8*j)
            v('add', d=M, n=L, m=H)
        else: L, H, M = l, h, s
        for i, X in enumerate((L, H, M)):
            t, u = v.alloc(2)
            v('dup', d=t, n=b[i], i=j); v('dup', d=u, n=c[i], i=j)
            v('umulh', d=u, m=X)
            if j == 0:
                v('mul', d=t, m=X); acc[i] = [t, u]
            else:
                v('mla', d=acc[i][0], n=X, m=t)
                v('add', d=acc[i][1], n=acc[i][1], m=u); v.free(t, u)
        if j: v.free(L, H, M)
    v.free(l, h, s, *b, *c)
    U, V, Z = acc
    for i in range(2):
        v('add', d=V[i], n=U[i], m=V[i]); v('sub', d=Z[i], n=Z[i], m=U[i])
    v.free(*U)
    t = v.alloc()
    v('lsl', d=t, n=V[1], i=57); v('sub', d=V[0], n=V[0], m=t)
    v('lsl', d=t, n=Z[1], i=57); v('sub', d=t, n=Z[0], m=t)
    v('asr', d=t, n=t, i=57); v('add', d=Z[1], n=Z[1], m=t); v('low', d=Z[0])
    for h in V[1], Z[1]: v('add', d=h, n=h, m=h) # 2^57*h is 2h at the next digit
    v('add', d=t, n=V[1], m=Z[1])
    v('ext', d=t, m=Z[1], i=24); v('add', d=Z[0], n=Z[0], m=t)
    v('ext', d=Z[1], m=V[1], i=24); v('add', d=V[0], n=V[0], m=Z[1])
    v.mem('st1d', V[0], out, 0); v.mem('st1d', Z[0], out, 4)
    v.free(t, *V, *Z)

def pack(a, dst, src):
    """the element with the eight digits at src, reduced below 2^448"""
    d = a.alloc(8); t, = a.alloc()
    for i in range(0, 8, 2): a('LDP', src.at(i), f'({d[i]}, {d[i+1]})')
    for i in range(N):
        a('LSL', f'${56-8*i}', d[i+1], t)
        a('LSR', f'${min(8*i+8, 56)}', d[i+1], d[i+1])
        a('ADCS' if i else 'ADDS', t, d[i])
    a('ADC', 'ZR', d[7]); a.free(t)
    fold(a, d[:7], d[7])
    finish(a, d[:7], dst)

TABLE = """
// Selects seven bytes for every 64-bit lane: digits 0-3 from bytes 0-31 of an element
// and digits 4-7 from bytes 24-55.
DATA digits<>+0x00(SB)/8, $0xff06050403020100
DATA digits<>+0x08(SB)/8, $0xff0d0c0b0a090807
DATA digits<>+0x10(SB)/8, $0xff14131211100f0e
DATA digits<>+0x18(SB)/8, $0xff1b1a1918171615
DATA digits<>+0x20(SB)/8, $0xff0a090807060504
DATA digits<>+0x28(SB)/8, $0xff11100f0e0d0c0b
DATA digits<>+0x30(SB)/8, $0xff18171615141312
DATA digits<>+0x38(SB)/8, $0xff1f1e1d1c1b1a19
GLOBL digits<>(SB), RODATA|NOPTR, $64
"""

class Both:
    """A scalar and an SVE instruction stream, merged so that both kinds of execution
    units stay busy. Tasks of one stream run in the given order; a task that reads or
    overwrites memory of the other stream must name that task in after."""
    def __init__(s, a, v):
        s.a, s.v, s.tasks = a, v, []
    def run(s, name, f, *args, after=()):
        start = len(s.a.out)
        f(s.v if f is vmul else s.a, *args)
        s.tasks.append((name, f is vmul, s.a.out[start:], after)); del s.a.out[start:]
    def merge(s, scalar=0.3, simple=0.65, wait=10):
        """scalar, simple: estimated cycles per scalar instruction and per SVE instruction
        that is not a multiplication; wait: between dependent tasks. Tuned on the machine."""
        clock, end, out = [0, 0], {}, []
        for name, sve, lines, after in s.tasks:
            t = max([clock[sve]] + [end[x] + wait for x in after])
            out.append((t, len(out), '\n\t// ' + ('SVE: ' if sve else '') + name))
            for l in lines:
                out.append((t, len(out), l))
                if not sve: t += scalar
                elif any(x in l for x in ('// mul', '// umulh', '// mla')): t += 1
                elif 'MOVD' not in l and 'movprfx' not in l: t += simple
            clock[sve] = end[name] = t
        s.a.out += [l for _, _, l in sorted(out)]

W = [Mem('R0', 56*i) for i in range(5)]           # the array w
FR = [Mem('RSP', 8 + 56*i) for i in range(6)]     # stack frame
X = [Mem('RSP', 8 + 56*6 + 64*i) for i in range(3)]

def select(a, x, y):
    """x = EQ ? x : y"""
    for p, q in zip(x, y): a('CSEL', 'EQ', p, q, p)

def ladder_select(a, b):
    a('CMP', '$0', b); a.free(b)
    for i in 0, 1:
        y, x = load(a, W[3+i]), load(a, W[1+i])
        select(a, x, y); a.free(*y); store(a, FR[i], x); a.free(*x)

def arg(a, name, off):
    r, = a.alloc()
    a('MOVD', f'{name}+{off}(FP)', r)
    return r

def ladder(a, v):
    b = arg(a, 'b', 8)
    both = Both(a, v); r = both.run
    r('A = x2+z2, B = x2-z2', addsub, W[1], W[2], W[1], W[2])
    r('C = x3+z3, D = x3-z3', addsub, W[3], W[4], W[3], W[4])
    r('P = A*D', vmul, X[0], W[1], W[4], after=['C = x3+z3, D = x3-z3'])
    r('(G, H) = b == 0 ? (A, B) : (C, D), chosen without a branch', ladder_select, b)
    r('S = G^2', sqr, FR[0], FR[0])
    r('Q = C*B', vmul, X[1], W[3], W[2])
    r('T = H^2', sqr, FR[1], FR[1])
    r('E = S-T, F = 39082*E+T', suba24, FR[4], FR[5], FR[0], FR[1])
    r('reduce P', pack, FR[2], X[0], after=['P = A*D'])
    r('reduce Q', pack, FR[3], X[1], after=['Q = C*B'])
    r('P+Q, P-Q', addsub, FR[2], FR[3], FR[2], FR[3])
    r('x2 = S*T', vmul, X[0], FR[0], FR[1], after=['T = H^2', 'reduce P'])
    r('R = (P-Q)^2', sqr, FR[3], FR[3])
    r('z3 = R*x1', vmul, X[2], FR[3], W[0], after=['R = (P-Q)^2'])
    r('x3 = (P+Q)^2', sqr, W[3], FR[2])
    r('reduce x2', pack, W[1], X[0], after=['x2 = S*T'])
    r('z2 = E*F', mul, W[2], FR[4], FR[5])
    r('reduce z3', pack, W[4], X[2], after=['z3 = R*x1'])
    both.merge()

def ladder_scalar(a):
    b = arg(a, 'b', 8)
    a.note('A = x2+z2, B = x2-z2'); addsub(a, W[1], W[2], W[1], W[2])
    a.note('C = x3+z3, D = x3-z3'); addsub(a, W[3], W[4], W[3], W[4])
    a.note('(G, H) = b == 0 ? (A, B) : (C, D), chosen without a branch'); ladder_select(a, b)
    a.note('S = G^2'); sqr(a, FR[0], FR[0])
    a.note('T = H^2'); sqr(a, FR[1], FR[1])
    a.note('P = A*D'); mul(a, FR[2], W[1], W[4])
    a.note('Q = C*B'); mul(a, FR[3], W[3], W[2])
    a.note('E = S-T, F = 39082*E+T'); suba24(a, FR[4], FR[5], FR[0], FR[1])
    a.note('P+Q, P-Q'); addsub(a, FR[2], FR[3], FR[2], FR[3])
    a.note('x3 = (P+Q)^2'); sqr(a, W[3], FR[2])
    a.note('x2 = S*T'); mul(a, W[1], FR[0], FR[1])
    a.note('R = (P-Q)^2'); sqr(a, FR[3], FR[3])
    a.note('z2 = E*F'); mul(a, W[2], FR[4], FR[5])
    a.note('z3 = R*x1'); mul(a, W[4], FR[3], W[0])

XZ = Mem('R0'), Mem('R1')

def double(a, v):
    a('MOVD', 'z+8(FP)', 'R1')
    both = Both(a, v); r = both.run
    z = Saved('RSP', 8 + 56*4)
    r('A = x+z, B = x-z', addsub, FR[0], FR[1], *XZ)
    r('keep the address of z', lambda a: (a('MOVD', 'R1', z.at(0)), a.free('R1')))
    r('S = A^2', sqr, FR[0], FR[0])
    r('T = B^2', sqr, FR[1], FR[1])
    r('x = S*T', vmul, X[0], FR[0], FR[1], after=['T = B^2'])
    r('E = S-T, F = 39082*E+T', suba24, FR[2], FR[3], FR[0], FR[1])
    r('z = E*F', mul, z, FR[2], FR[3])
    r('reduce x', pack, XZ[0], X[0], after=['x = S*T'])
    both.merge()

def double_scalar(a):
    a('MOVD', 'z+8(FP)', 'R1')
    a.note('A = x+z, B = x-z'); addsub(a, FR[0], FR[1], *XZ)
    a.note('S = A^2'); sqr(a, FR[0], FR[0])
    a.note('T = B^2'); sqr(a, FR[1], FR[1])
    a.note('E = S-T, F = 39082*E+T'); suba24(a, FR[2], FR[3], FR[0], FR[1])
    a.note('x = S*T'); mul(a, XZ[0], FR[0], FR[1])
    a.note('z = E*F'); mul(a, XZ[1], FR[2], FR[3])

def exchange(a):
    """swaps (x1, z1) and (x2, z2) in memory if b != 0; returns x1, z1"""
    a.note('exchange (x1, z1) and (x2, z2) if b != 0, without a branch')
    b = arg(a, 'b', 8)
    a('CMP', '$0', b); a.free(b)
    keep = []
    for i in 1, 2:
        x, y = load(a, W[i]), load(a, W[i+2]); t, = a.alloc()
        for j in range(N):
            a('CSEL', 'EQ', x[j], y[j], t); a('CSEL', 'EQ', y[j], x[j], y[j])
            x[j], t = t, x[j]
        store(a, W[i+2], y); a.free(t, *y); keep.append(x)
    return keep

def diffadd(a, v):
    x, z = exchange(a)
    both = Both(a, v); r = both.run
    r('A = x1+z1, B = x1-z1', addsub, W[1], W[2], x, z)
    r('M = B*mu', mul, W[2], W[2], W[0])
    r('P = A+M, Q = A-M', addsub, W[1], W[2], W[1], W[2])
    r('R = P^2', sqr, FR[0], W[1])
    r('x1 = R*z2', vmul, X[0], FR[0], W[4], after=['R = P^2'])
    r('V = Q^2', sqr, W[2], W[2])
    r('z1 = V*x2', mul, W[2], W[2], W[3])
    r('reduce x1', pack, W[1], X[0], after=['x1 = R*z2'])
    both.merge()

def diffadd_scalar(a):
    x, z = exchange(a)
    a.note('A = x1+z1, B = x1-z1'); addsub(a, W[1], W[2], x, z)
    a.note('M = B*mu'); mul(a, W[2], W[2], W[0])
    a.note('P = A+M, Q = A-M'); addsub(a, W[1], W[2], W[1], W[2])
    a.note('R = P^2'); sqr(a, W[1], W[1])
    a.note('V = Q^2'); sqr(a, W[2], W[2])
    a.note('x1 = R*z2'); mul(a, W[1], W[1], W[4])
    a.note('z1 = V*x2'); mul(a, W[2], W[2], W[3])

# name: (parameters, bytes of arguments, comment, body)
SIMPLE = {
    'mul': ('z, x, y *Elt', 24, 'z = x*y', binary(mul)),
    'add': ('z, x, y *Elt', 24, 'z = x+y', binary(add)),
    'sub': ('z, x, y *Elt', 24, 'z = x-y', binary(sub)),
    'sqr': ('z, x *Elt', 16, 'z = x^2', unary(sqr)),
    'mulA24': ('z, x *Elt', 16, 'z = 39082*x', unary(mula24)),
    'addsub': ('x, y *Elt', 16, 'x, y = x+y, x-y', addsub_),
}
# name: (parameters, comment, body for 256-bit SVE, frame size, scalar body, frame size)
CURVE = {
    'ladderStep': ('w *[5]Elt, b uint', 'one Montgomery ladder step on w = (x1,x2,z2,x3,z3)', ladder, 536, ladder_scalar, 336),
    'double': ('x, z *Elt', '(x,z) = 2*(x,z)', double, 408, double_scalar, 224),
    'diffAdd': ('w *[5]Elt, b uint', 'one fixed-base ladder step on w = (mu,x1,z1,x2,z2)', diffadd, 408, diffadd_scalar, 0),
}

def simple(name):
    params, args, doc, body = SIMPLE[name]
    a = Asm(['R0', 'R1', 'R2'][:args//8])
    body(a)
    print(f'// func {name}({params})\n// {doc} mod 2^448-2^224-1, constant time.')
    print(f'TEXT ·{name}(SB), NOSPLIT, $0-{args}')
    print('\n'.join(a.out) + '\n\tRET')

def curve(name):
    params, doc, body, sve_frame, scalar, frame = CURVE[name]
    first = f"\tMOVD\t{params.split(',')[0].split()[0]}+0(FP), R0"
    pointers = ['R0', 'R1'] if name == 'double' else ['R0']
    a = Asm(pointers + [IDX]); v = Vec(a); vinit(a, v)
    body(a, v)
    b = Asm(pointers)
    scalar(b)
    c = Asm(); w = Vec(c); w('cntd', x='R2')
    print(TABLE[1:])
    print(f"""// func {name}({params})
// {doc}, constant time.
TEXT ·{name}(SB), NOSPLIT, $0-16
{c.out[0]}
	CMP	$4, R2                      // 256-bit vectors?
	BNE	other
	B	{name}SVE<>(SB)
other:
	B	·{name}Scalar(SB)

// {name} for 256-bit vectors. Scalar and SVE instructions are independent streams
// that run side by side.
TEXT {name}SVE<>(SB), NOSPLIT, ${sve_frame}-16
{first}""")
    print('\n'.join(a.out) + '\n\tRET')
    print(f'\n// func {name}Scalar({params})\n// {doc} with general registers only, constant time.')
    print(f'TEXT ·{name}Scalar(SB), NOSPLIT, ${frame}-16\n{first}')
    print('\n'.join(b.out) + '\n\tRET')

if __name__ == '__main__':
    print('// Code generated by csrc/gen.py. DO NOT EDIT.\n\n//go:build arm64\n\n#include "textflag.h"\n')
    (simple if sys.argv[1] in SIMPLE else curve)(sys.argv[1])
