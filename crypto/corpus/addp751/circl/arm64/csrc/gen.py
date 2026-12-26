#!/usr/bin/env python3
"""Generates the small arm64 kernels of the SIDH fields p503 and p751 (cloudflare/circl).

usage: python3 csrc/gen.py <kernel> [options] > <kernel>_arm64.s
kernels: add sub mod adl sul cswap cmov, each with the suffix P503 or P751.
options (variants measured while tuning; the opt.json gen entry names the one in use):
  --late      load the constant table after the first carry chain
  --imm       build the constants with MOVZ/MOVK instead of loading them
  --ahead N   pairs of words loaded ahead in the streamed carry chains
  --var a|b|c|d  cswap on q registers: a EOR/AND/EOR/EOR, b BIT on a second copy of x,
              c BSL on copies of the mask, d EOR + BIT + EOR
  --gpr --blk N  cswap/cmov with CSEL on general registers, N words per block
  --name F    function name

add/sub/mod/sul: the correction by p or 2p is a second carry chain that runs beside the
first one and CSEL picks the result, instead of a mask that waits for the final borrow.
The low words of p (2^64-1) and 2p (2^64-2, 2^64-1) are folded into ADDS/SUBS of a small
immediate and ADCS/SBCS ZR; the next word is the complement of a MOVZ constant; the other
words come from a table in RODATA."""
import os
import re
import sys

M = (1 << 64) - 1
PRIMES = {'P503': (2**250 * 3**159 - 1, 8), 'P751': (2**372 * 3**239 - 1, 12)}
POOL = [f'R{i}' for i in [*range(3, 18), *range(19, 27)]]


DOC = {
    'add': '''z = x + y, minus 2*{p} unless that borrows, modulo 2^{bits} like the official code.
Subtracting 2p is a second carry chain on the sum that need not wait for the end of the
first one; CSEL then keeps the sum or the difference. The low words of 2p are 2^64-2 and
2^64-1: subtracting them gives the carries of adding 2 and of ADCS ZR. The next word is
the complement of a MOVZ constant (SBCS c is ADCS ^c), the others come from a table.''',
    'sub': '''z = x - y, plus 2*{p} if that borrows, modulo 2^{bits} like the official code.
Adding 2p is a second carry chain on the difference that need not wait for the borrow;
CSEL then keeps the difference or the sum. The low words of 2p are 2^64-2 and 2^64-1:
adding them gives the carries of subtracting 2 and of SBCS ZR. The next word is the
complement of a MOVZ constant (ADCS c is SBCS ^c), the others come from a table.''',
    'mod': '''x = x - {p} unless that borrows, like the official code.
CSEL keeps x or x - p. The low words of p are 2^64-1: subtracting them gives the carries
of adding 1 and of ADCS ZR. The next word is the complement of a MOVZ constant (SBCS c is
ADCS ^c), the others come from a table.''',
    'adl': '''z = x + y over {n} words.''',
    'sul': '''z = x - y over {n} words, plus {p} times 2^{half} if that borrows, like the official code.
Adding p to the upper half is a second carry chain that need not wait for the borrow; CSEL
then keeps the difference or the sum. The low words of p are 2^64-1: adding them gives the
carries of subtracting 1 and of SBCS ZR. The next word is the complement of a MOVZ
constant (ADCS c is SBCS ^c), the others come from a table.''',
    'cswap': '''Swaps x and y ({n} words) if choice is not zero (any nonzero byte, like the official
code), without branches: on q registers t = x^y, BIT inserts y into x under the mask, and
y = t^x.''',
    'cmov': '''x = y ({n} words) if choice is not zero (any nonzero byte, like the official code),
without branches: BIT on q registers under a mask of all ones or zeros.''',
}


def words(v, n):
    return [(v >> (64 * i)) & M for i in range(n)]


def movz(v):
    """v fits one MOVZ"""
    return any(v & ~(0xFFFF << s) & M == 0 for s in range(0, 64, 16))


class A:
    def __init__(s, sym):
        s.out, s.free, s.sym, s.data = [], list(POOL), sym, []

    def __call__(s, mn, *ops):
        s.out.append('\t' + mn + ('\t' + ', '.join(ops) if ops else ''))

    def c(s, text):
        s.out.append('\t// ' + text)

    def get(s, n=1):
        r = [s.free.pop(0) for _ in range(n)]
        return r if n > 1 else r[0]

    def put(s, *rs):
        for r in rs:
            assert r not in s.free and r in POOL + ['R0', 'R1', 'R2'], r
            s.free.append(r)
        s.free.sort(key=lambda r: (r in ('R0', 'R1', 'R2'), int(r[1:])))

    def ldp(s, base, off, regs):
        """loads len(regs) words from off(base) by pairs"""
        for i in range(0, len(regs) - 1, 2):
            s('LDP', f'{off + 8 * i}({base})', f'({regs[i]}, {regs[i + 1]})')
        if len(regs) % 2:
            s('MOVD', f'{off + 8 * (len(regs) - 1)}({base})', regs[-1])

    def stp(s, base, off, regs):
        for i in range(0, len(regs) - 1, 2):
            s('STP', f'({regs[i]}, {regs[i + 1]})', f'{off + 8 * i}({base})')
        if len(regs) % 2:
            s('MOVD', regs[-1], f'{off + 8 * (len(regs) - 1)}({base})')


class Mod:
    """the words of a modulus c (p or 2p) for a chain that adds or subtracts it:
    low: words 0..zl-1 (word 0 is 2^64-1 or 2^64-2, the others 2^64-1),
    mid: word zl whose complement fits one MOVZ, table: the rest, loaded"""

    def __init__(s, c, n):
        w = words(c, n)
        s.w0 = w[0]
        zl = 1
        while w[zl] == M:
            zl += 1
        s.zl = zl
        assert movz(~w[zl] & M)
        s.mid = ~w[zl] & M
        s.table = w[zl + 1:]


IMM = '--imm' in sys.argv


def load_table(a, mod, name):
    if IMM:  # MOVZ and three MOVK each, no loads
        regs = a.get(len(mod.table))
        for r, v in zip(regs, mod.table):
            a('MOVD', f'$0x{v:016x}', r)
        k = a.get()
        a('MOVD', f'$0x{mod.mid:016x}', k)
        return regs, k
    a.data = [f'DATA\t{name}<>+0x{8 * i:02x}(SB)/8, $0x{v:016x}' for i, v in enumerate(mod.table)]
    a.data.append(f'GLOBL\t{name}<>(SB), RODATA|NOPTR, ${8 * len(mod.table)}')
    p = a.get()
    a('MOVD', f'${name}<>(SB)', p)
    regs = a.get(len(mod.table))
    a.ldp(p, 0, regs)
    a.put(p)
    k = a.get()
    a('MOVD', f'$0x{mod.mid:016x}', k)
    return regs, k


def chain2(a, mod, s, tab, k, sub, last_flags):
    """t = s - c (sub) or s + c; returns the registers of t. The table and k registers
    receive the words of t."""
    n = len(s)
    t = [a.get() for _ in range(mod.zl)] + [k] + tab
    d0 = (1 << 64) - mod.w0  # 1 or 2
    if sub:  # s - c: subtracting 2^64-d0 gives the carries of adding d0
        a('ADDS', f'${d0}', s[0], t[0])
        for i in range(1, mod.zl):
            a('ADCS', 'ZR', s[i], t[i])
        ops = ['ADCS'] + ['SBCS'] * len(tab)  # SBCS c = ADCS ^c
    else:    # s + c: adding 2^64-d0 gives the carries of subtracting d0
        a('SUBS', f'${d0}', s[0], t[0])
        for i in range(1, mod.zl):
            a('SBCS', 'ZR', s[i], t[i])
        ops = ['SBCS'] + ['ADCS'] * len(tab)
    for j, (mn, r) in enumerate(zip(ops, [k] + tab)):
        i = mod.zl + j
        if i == n - 1 and not last_flags:
            mn = mn[:-1]  # ADC / SBC
        a(mn, r, s[i], t[i])
    return t


def prologue(a, fn, frame, args):
    decl = open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'decl_arm64.go')).read()
    a.out.append('// ' + re.search(rf'^func {fn}\(.*', decl, re.M)[0])
    a.out.append(f'TEXT ·{fn}(SB), NOSPLIT, ${frame}')
    for name, reg in args:
        a('MOVD' if not name.startswith('choice') else 'MOVBU', name, reg)


def stream_chain(a, x, y, n, first, rest, last, ahead, keep_from=None, store=None):
    """x[i] op y[i] over n words, loading by pairs `ahead` pairs in advance. Words below
    keep_from are stored to store=(base, off) as soon as a pair is done; the others
    are returned in registers."""
    out = [None] * n
    pending = []
    loaded = 0

    def load_next():
        nonlocal loaded
        if loaded >= n:
            return
        c = min(2, n - loaded)
        xr, yr = a.get(c) if c > 1 else [a.get()], a.get(c) if c > 1 else [a.get()]
        xr, yr = list(xr), list(yr)
        a.ldp(x, 8 * loaded, xr)
        a.ldp(y, 8 * loaded, yr)
        pending.append((loaded, xr, yr))
        loaded += c

    for _ in range(ahead):
        load_next()
    while pending:
        i0, xr, yr = pending.pop(0)
        for j, (xa, ya) in enumerate(zip(xr, yr)):
            i = i0 + j
            mn = first if i == 0 else last if i == n - 1 else rest
            a(mn, ya, xa)
            out[i] = xa
        a.put(*yr)
        if keep_from is not None and i0 + len(xr) <= keep_from:
            a.stp(store[0], store[1] + 8 * i0, xr)
            a.put(*xr)
        load_next()
    return out


def gen(kernel, fn, opts):
    name, pr = kernel[:-4], kernel[-4:]
    p, n = PRIMES[pr]
    a = A(fn)
    late = '--late' in opts
    ahead = int(opts[opts.index('--ahead') + 1]) if '--ahead' in opts else (4 if n == 8 else 2)
    if name in ('add', 'sub'):
        prologue(a, fn, '0-24', [('z+0(FP)', 'R0'), ('x+8(FP)', 'R1'), ('y+16(FP)', 'R2')])
        a.free = list(POOL)
        mod = Mod(2 * p, n)
        if not late:
            tab, k = load_table(a, mod, 'p2')
        s = stream_chain(a, 'R1', 'R2', n, 'ADDS' if name == 'add' else 'SUBS',
                         'ADCS' if name == 'add' else 'SBCS', 'ADC' if name == 'add' else 'SBCS', ahead)
        a.put('R1', 'R2')
        if name == 'sub':
            m = a.get()
            a('CSETM', 'LO', m)
        if late:
            tab, k = load_table(a, mod, 'p2')
        if name == 'add':
            a.c('subtract 2p: the low words of 2p give the carries of adding 2, the next one is ^0x%x' % mod.mid)
            t = chain2(a, mod, s, tab, k, True, True)
            for si, ti in zip(s, t):
                a('CSEL', 'LO', si, ti, si)
        else:
            a.c('add 2p: the low words of 2p give the carries of subtracting 2, the next one is ^0x%x' % mod.mid)
            t = chain2(a, mod, s, tab, k, False, False)
            a('CMP', '$0', m)
            for si, ti in zip(s, t):
                a('CSEL', 'NE', ti, si, si)
        a.stp('R0', 0, s)
    elif name == 'mod':
        prologue(a, fn, '0-8', [('x+0(FP)', 'R0')])
        a.put('R1', 'R2')
        mod = Mod(p, n)
        tab, k = load_table(a, mod, 'p')
        s = a.get(n)
        a.ldp('R0', 0, s)
        a.c('subtract p: the low words of p give the carries of adding 1, the next one is ^0x%x' % mod.mid)
        t = chain2(a, mod, s, tab, k, True, True)
        for si, ti in zip(s, t):
            a('CSEL', 'LO', si, ti, si)
        a.stp('R0', 0, s)
    elif name == 'adl':
        prologue(a, fn, '0-24', [('z+0(FP)', 'R0'), ('x+8(FP)', 'R1'), ('y+16(FP)', 'R2')])
        stream_chain(a, 'R1', 'R2', 2 * n, 'ADDS', 'ADCS', 'ADC', ahead, keep_from=2 * n, store=('R0', 0))
    elif name == 'sul':
        prologue(a, fn, '0-24', [('z+0(FP)', 'R0'), ('x+8(FP)', 'R1'), ('y+16(FP)', 'R2')])
        mod = Mod(p, n)
        if not late:
            tab, k = load_table(a, mod, 'p')
        d = stream_chain(a, 'R1', 'R2', 2 * n, 'SUBS', 'SBCS', 'SBCS', ahead, keep_from=n, store=('R0', 0))[n:]
        a.put('R1', 'R2')
        m = a.get()
        a('CSETM', 'LO', m)
        if late:
            tab, k = load_table(a, mod, 'p')
        a.c('add p to the upper half: the low words of p give the carries of subtracting 1, the next one is ^0x%x' % mod.mid)
        t = chain2(a, mod, d, tab, k, False, False)
        a('CMP', '$0', m)
        for si, ti in zip(d, t):
            a('CSEL', 'NE', ti, si, si)
        a.stp('R0', 8 * n, d)
    elif name in ('cswap', 'cmov') and '--gpr' in opts:
        prologue(a, fn, '0-17', [('x+0(FP)', 'R0'), ('y+8(FP)', 'R1'), ('choice+16(FP)', 'R2')])
        a.c('any nonzero choice selects y, as in the official code')
        a('CMP', '$0', 'R2')
        blk = int(opts[opts.index('--blk') + 1]) if '--blk' in opts else n
        for b0 in range(0, n, blk):
            xs, ys = a.get(blk), a.get(blk)
            a.ldp('R0', 8 * b0, xs)
            a.ldp('R1', 8 * b0, ys)
            if name == 'cswap':
                nx, ny = a.get(blk), a.get(blk)
                for i in range(blk):
                    a('CSEL', 'EQ', xs[i], ys[i], nx[i])
                for i in range(blk):
                    a('CSEL', 'EQ', ys[i], xs[i], ny[i])
                a.stp('R0', 8 * b0, nx)
                a.stp('R1', 8 * b0, ny)
                a.put(*nx, *ny)
            else:
                for i in range(blk):
                    a('CSEL', 'EQ', xs[i], ys[i], xs[i])
                a.stp('R0', 8 * b0, xs)
            a.put(*xs, *ys)
    elif name in ('cswap', 'cmov'):
        prologue(a, fn, '0-17', [('x+0(FP)', 'R0'), ('y+8(FP)', 'R1'), ('choice+16(FP)', 'R2')])
        q = n // 2
        a.c('any nonzero choice selects y, as in the official code')
        a('CMP', '$0', 'R2')
        a('CSETM', 'NE', 'R2')
        a('VDUP', 'R2', 'V31.D2')
        X = [f'{i}' for i in range(q)]
        Y = [f'{i + 8}' for i in range(q)]
        for i in range(q):
            a('FMOVQ', f'{16 * i}(R0)', f'F{X[i]}')
        for i in range(q):
            a('FMOVQ', f'{16 * i}(R1)', f'F{Y[i]}')
        var = opts[opts.index('--var') + 1] if '--var' in opts else 'a'
        if name == 'cmov':
            for i in range(q):
                a('VBIT', 'V31.B16', f'V{Y[i]}.B16', f'V{X[i]}.B16')
            for i in range(q):
                a('FMOVQ', f'F{X[i]}', f'{16 * i}(R0)')
        elif var == 'a':
            T = [f'{i + 16}' for i in range(q)]
            for i in range(q):
                a('VEOR', f'V{X[i]}.B16', f'V{Y[i]}.B16', f'V{T[i]}.B16')
            for i in range(q):
                a('VAND', 'V31.B16', f'V{T[i]}.B16', f'V{T[i]}.B16')
            for i in range(q):
                a('VEOR', f'V{T[i]}.B16', f'V{X[i]}.B16', f'V{X[i]}.B16')
                a('VEOR', f'V{T[i]}.B16', f'V{Y[i]}.B16', f'V{Y[i]}.B16')
            for i in range(q):
                a('FMOVQ', f'F{X[i]}', f'{16 * i}(R0)')
            for i in range(q):
                a('FMOVQ', f'F{Y[i]}', f'{16 * i}(R1)')
        elif var == 'c':  # BSL on copies of the mask, made before the data arrive
            C1 = [f'{i + 16}' for i in range(q)]
            C2 = [f'{i + 24}' for i in range(q)]
            mask_copies = []
            for i in range(q):
                mask_copies.append(('VAND', 'V31.B16', 'V31.B16', f'V{C1[i]}.B16'))
                mask_copies.append(('VAND', 'V31.B16', 'V31.B16', f'V{C2[i]}.B16'))
            # put the copies before the loads
            loads = a.out[-2 * q:]
            del a.out[-2 * q:]
            for m in mask_copies:
                a(*m)
            a.out.extend(loads)
            for i in range(q):
                a('VBSL', f'V{X[i]}.B16', f'V{Y[i]}.B16', f'V{C1[i]}.B16')
                a('VBSL', f'V{Y[i]}.B16', f'V{X[i]}.B16', f'V{C2[i]}.B16')
            for i in range(q):
                a('FMOVQ', f'F{C1[i]}', f'{16 * i}(R0)')
            for i in range(q):
                a('FMOVQ', f'F{C2[i]}', f'{16 * i}(R1)')
        elif var == 'd':  # x ^ y, x = select, y = x ^ y ^ x
            T = [f'{i + 16}' for i in range(q)]
            for i in range(q):
                a('VEOR', f'V{X[i]}.B16', f'V{Y[i]}.B16', f'V{T[i]}.B16')
                a('VBIT', 'V31.B16', f'V{Y[i]}.B16', f'V{X[i]}.B16')
            for i in range(q):
                a('VEOR', f'V{T[i]}.B16', f'V{X[i]}.B16', f'V{Y[i]}.B16')
            for i in range(q):
                a('FMOVQ', f'F{X[i]}', f'{16 * i}(R0)')
            for i in range(q):
                a('FMOVQ', f'F{Y[i]}', f'{16 * i}(R1)')
        else:  # b: a second copy of x, VBIT twice
            T = [f'{i + 16}' for i in range(q)]
            for i in range(q):
                a('FMOVQ', f'{16 * i}(R0)', f'F{T[i]}')
            for i in range(q):
                a('VBIT', 'V31.B16', f'V{Y[i]}.B16', f'V{X[i]}.B16')
                a('VBIT', 'V31.B16', f'V{T[i]}.B16', f'V{Y[i]}.B16')
            for i in range(q):
                a('FMOVQ', f'F{X[i]}', f'{16 * i}(R0)')
            for i in range(q):
                a('FMOVQ', f'F{Y[i]}', f'{16 * i}(R1)')
    else:
        sys.exit(__doc__)
    a('RET')
    cmd = ' '.join(['csrc/gen.py', kernel] + [o for o in opts if o != '--name' and o != fn])
    head = [f'// Code generated by {cmd}. DO NOT EDIT.', '', '//go:build arm64 && !purego', '']
    nw = {'adl': 2 * n, 'sul': 2 * n}.get(name, n)
    head += ['// ' + l for l in DOC[name].format(n=nw, bits=64 * nw, p=pr.lower(), half=64 * n).split('\n')]
    head += ['', '#include "textflag.h"', '']
    if a.data:
        head += a.data + ['']
    return '\n'.join(head + a.out) + '\n'


if __name__ == '__main__':
    k = sys.argv[1]
    fn = sys.argv[sys.argv.index('--name') + 1] if '--name' in sys.argv else k
    sys.stdout.write(gen(k, fn, sys.argv[2:]))
