#!/usr/bin/env python3
"""Prints one arm64 function for multi-word multiplication or Montgomery reduction.

usage: python3 csrc/gen.py mulP434 | rdcP434 | mulAsm | mul > X_arm64.s

All of them work row by row: one word m of the first factor times the n words of the
second one is added to the accumulator in two carry chains, first the low halves of
the products, then the high halves one limb higher. MUL and UMULH leave the flags alone.
The Kunpeng 920B starts at most two multiplications, two flag-setting additions and three
of both kinds together per cycle; that limit is what these functions run at. Products
computed with SVE and handed over through the stack were not faster (measured)."""
import sys

REGS = [f'R{i}' for i in [*range(0, 18), *range(19, 27)]]

class Asm:
    def __init__(s): s.out, s.pool = [], list(REGS)
    def reg(s, n=None):
        if len(s.pool) < (n or 1): raise RuntimeError('out of registers')
        r = [s.pool.pop(0) for _ in range(n or 1)]
        return r if n else r[0]
    def free(s, *r): s.pool += r
    def __call__(s, op, *a): s.out.append('\t' + op + ('\t' + ', '.join(a) if a else ''))
    def note(s, t): s.out.append('\n\t// ' + t)
    def load(s, base, regs, off=0):
        for i in range(0, len(regs)-1, 2): s('LDP', f'{off+8*i}({base})', f'({regs[i]}, {regs[i+1]})')
        if len(regs) % 2: s('MOVD', f'{off+8*len(regs)-8}({base})', regs[-1])
    def store(s, base, regs, off=0):
        for i in range(0, len(regs)-1, 2): s('STP', f'({regs[i]}, {regs[i+1]})', f'{off+8*i}({base})')
        if len(regs) % 2: s('MOVD', regs[-1], f'{off+8*len(regs)-8}({base})')

def row0(a, m, y, t):
    """new accumulator of n+1 limbs = m*y"""
    n = len(y); acc = a.reg(n+1)
    for j in range(n): a('MUL', m, y[j], acc[j])
    for j in range(n-1):
        a('UMULH', m, y[j], t)
        a('ADCS' if j else 'ADDS', t, acc[j+1])
    a('UMULH', m, y[n-1], acc[n])
    a('ADC', 'ZR', acc[n])
    return acc

def row(a, m, y, acc, t, hook=None):
    """acc[0:n] += m*y, a new limb acc[n] is appended. hook runs as soon as acc[0] is final."""
    n = len(y); top = a.reg()
    for j in range(n):
        a('MUL', m, y[j], t)
        a('ADCS' if j else 'ADDS', t, acc[j])
        if j == 0 and hook: hook()
    a('CSET', 'HS', top)
    for j in range(n-1):
        a('UMULH', m, y[j], t)
        a('ADCS' if j else 'ADDS', t, acc[j+1])
    a('UMULH', m, y[n-1], t)
    a('ADC', t, top)
    acc.append(top)

def montrow(a, m, p, acc, t):
    """acc = (acc + m*p) / 2^64, where m makes the lowest limb zero: its carry is acc[0] != 0.
    p is a list of registers or the base register of the modulus in memory."""
    n = len(acc) - 1
    mem = isinstance(p, str)
    if mem: pr = a.reg(2)
    def word(j):
        if not mem: return p[j]
        if j % 2 == 0: a('LDP', f'{8*j}({p})', f'({pr[0]}, {pr[1]})')
        return pr[j % 2]
    if mem: a('MOVD', f'8({p})', pr[1])
    a('CMP', '$1', acc[0])
    for j in range(1, n):
        a('MUL', m, word(j) if j > 1 or not mem else pr[1], t)
        a('ADCS', t, acc[j])
    a('ADC', 'ZR', acc[n])
    for j in range(n-1):
        a('UMULH', m, word(j), t)
        a('ADCS' if j else 'ADDS', t, acc[j+1])
    a('UMULH', m, word(n-1), t)
    a('ADC', t, acc[n])
    if mem: a.free(*pr)
    a.free(acc.pop(0))

def mulP434(a):
    n = 7
    z, xp, yp, t = a.reg(4)
    a('MOVD', 'z+0(FP)', z); a('MOVD', 'x+8(FP)', xp); a('MOVD', 'y+16(FP)', yp)
    x = a.reg(n); a.load(xp, x); a.free(xp)
    m = a.reg(); low = []
    for i in range(n):
        a.note(f'x * y[{i}]')
        a('MOVD', f'{8*i}({yp})', m)
        if i == 0: acc = row0(a, m, x, t)
        else: row(a, m, x, acc, t)
        low.append(acc.pop(0))
        if len(low) == 2: a.store(z, low, 8*(i-1)); a.free(*low); low = []
    a.store(z, low + acc, 8*(n-1))

def rdcP434(a):
    """p+1 = q*2^192 with a four-word q whose top word is below 2^50, and p = -1 mod 2^64, so the
    multiplier of row i is limb i itself and x + m*p = x + m*q*2^192 - m has only zeros below 2^448."""
    n = 7
    z, xp, qp, t = a.reg(4)
    a('MOVD', 'x+8(FP)', xp); a('MOVD', '$·P434p1+24(SB)', qp)
    q = a.reg(4); a.load(qp, q)
    a.free(qp)
    x = a.reg(2*n); a.load(xp, x); a.free(xp); a.pool.append(z)
    k = a.reg()
    for i in range(n):
        a.note(f'x += x[{i}] * q * 2^{64*(i+3)}')
        c = x[i+3:i+8]
        for j in range(4):
            a('MUL', x[i], q[j], t)
            a('ADCS' if j else 'ADDS', t, c[j])
        if i == n-1:
            top = c[4]
            a('ADC', k, top)                       # carries out of limb 13 are dropped
            for j in range(4):
                a('UMULH', x[i], q[j], t)
                a('ADDS' if j == 0 else 'ADCS' if j < 3 else 'ADC', t, c[j+1])
            break
        # the top half is below 2^50, both carries fit
        h = a.reg()
        a('UMULH', x[i], q[3], h)
        a('ADC', k if i else 'ZR', h)
        for j in range(3):
            a('UMULH', x[i], q[j], t)
            a('ADCS' if j else 'ADDS', t, c[j+1])
        a('ADCS', h, c[4])
        a('CSET', 'HS', k)
        a.free(h)
    a('MOVD', 'z+0(FP)', t)
    a.store(t, x[n:])

def mulAsm(a):
    n = 8
    xp, pp, inv, t = a.reg(4)
    a('MOVD', 'y+16(FP)', t); a('MOVD', 'x+8(FP)', xp)
    y = a.reg(n); a.load(t, y)
    a('MOVD', '$·p(SB)', pp); a('MOVD', '·pNegInv(SB)', inv)
    mont(a, n, lambda i, r: a('MOVD', f'{8*i}({xp})', r), y, pp, inv, t, 'res')

def mul(a):
    n = 6
    ap, t, inv = a.reg(3)
    a('MOVD', 'b+16(FP)', t)
    y = a.reg(n); a.load(t, y)
    a('MOVD', '$·modulus(SB)', t)
    p = a.reg(n); a.load(t, p)
    a('MOVD', 'a+8(FP)', ap); a('MOVD', '·inp(SB)', inv)
    acc = mont(a, n, lambda i, r: a('MOVD', f'{8*i}({ap})', r), y, p, inv, t)
    a.note('subtract the modulus once if that is not negative')
    for j in range(n): a('SBCS' if j else 'SUBS', p[j], acc[j], p[j])
    for j in range(n): a('CSEL', 'LO', acc[j], p[j], acc[j])
    a('MOVD', 'c+0(FP)', t)
    a.store(t, acc)

def mont(a, n, scan, y, p, inv, t, res=None):
    m = a.reg()
    for i in range(n):
        a.note(f'word {i}: add the product row, then the multiple of the modulus that clears the lowest limb')
        w = a.reg()
        scan(i, w)
        if i == 0:
            acc = row0(a, w, y, t); a('MUL', inv, acc[0], m)
        else: row(a, w, y, acc, t, lambda: a('MUL', inv, acc[0], m))
        a.free(w)
        montrow(a, m, p, acc, t)
    if res:
        a('MOVD', f'{res}+0(FP)', t)
        a.store(t, acc)
    return acc

SIG = {'mulP434': 'z *FpX2, x, y *Fp', 'rdcP434': 'z *Fp, x *FpX2', 'mulAsm': 'res, x, y *fp', 'mul': 'c, a, b *fe'}

if __name__ == '__main__':
    name = sys.argv[1]
    a = Asm(); globals()[name](a); a('RET')
    size = 16 if name == 'rdcP434' else 24
    print(f'''// Generated by csrc/gen.py {name}. DO NOT EDIT.

//go:build arm64

#include "textflag.h"

// func {name}({SIG[name]})
TEXT ·{name}(SB), NOSPLIT, $0-{size}''')
    print('\n'.join(a.out))
