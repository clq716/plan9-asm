#!/usr/bin/env python3
"""Prints fp384Mul in Go assembly: c = a*b/2^384 mod p for P-384, the same value as the official code.

usage: python3 csrc/gen.py > fp384Mul_arm64.s

T = a*b by rows (12 limbs). Montgomery reduction without multiplications: p = 2^384 - Q with Q = 2^128 + 2^96 - 2^32 + 1
and -1/p = 2^32 + 1 mod 2^64, so the digits of M (T + M*p = 0 mod 2^384) are m = r + (r << 32), where r is the current
limb t_i - k0. K = floor(M_i*Q / 2^(64 i)) (three limbs) carries everything that M*Q adds above limb i:
K' = K/2^64 + carry + floor(m*Q/2^64), and floor(m*Q/2^64) = m*2^64 + m*2^32 - w with w = (m >> 32) + [r_l + r_h >= 2^32].
The result V = (T + M*p)/2^384 = T_hi + M - K, minus p if V >= p (385-bit comparison, as the official code)."""
import re, sys

# ---- a small scheduler: virtual registers x[name], v[name], q[name], d[name] in GNU syntax, printed as Go assembly
TOK = re.compile(r'\b([xwvqd])\[([\w.]+)\]')
SETS = {'adds', 'subs', 'adcs', 'sbcs', 'cmp', 'cmn', 'ands', 'tst'}          # write the flags
READS = {'adcs', 'sbcs', 'adc', 'sbc', 'csel', 'cset', 'csetm'}               # read them
NODST = {'str', 'stp', 'cmp', 'cmn', 'tst'}
KEEPS = {'bit', 'bif', 'bsl', 'eor3k'}                                        # also read their destination; eor3k d, a, b: d ^= a ^ b

class Ins:
    def __init__(s, t, i):
        s.t, s.i, s.op = t, i, t.split()[0]
        names = [m[2] for m in TOK.finditer(t)]
        n = 0 if s.op in NODST else 2 if s.op == 'ldp' else 1
        s.defs, s.uses = names[:n], names if s.op in KEEPS else names[n:]
        vec = bool(re.search(r'\b[vqd]\[|\b[vqd]\d', t))
        s.load, s.store = s.op in ('ldr', 'ldp'), s.op in ('str', 'stp')
        s.uops = 2 if s.op == 'ldp' and vec else 1
        s.unit = ('L' if s.load else 'S' if s.store else 'X' if s.op[:4] == 'eor3' else 'V' if vec else
                  'M' if s.op in ('mul', 'umulh', 'madd') else 'F' if s.op in SETS else 'A')
        s.lat = (6 if vec else 4) if s.load else 3 if s.unit == 'M' or s.op == 'dup' else 2 if vec or re.search(r', (lsl|lsr) #', t) else 1

class Prog:
    """Instructions in single assignment form with their dependencies."""
    def __init__(s, text):
        s.pair, s.ins = {}, []
        for l in text:
            if l.startswith('#pair'): a, b = l.split()[1:]; s.pair[a] = b       # b must follow a in the register file
            else: s.ins.append(Ins(l, len(s.ins)))
        cur, cnt, s.same = {}, {}, {}
        for x in s.ins:
            u = [cur.get(n, n + '.0') for n in x.uses]
            for n in x.defs: cnt[n] = cnt.get(n, 0) + 1; cur[n] = f'{n}.{cnt[n]}'
            d = [cur[n] for n in x.defs]
            if x.op in KEEPS: s.same[d[0]] = u[0]
            new = iter(d + (u[1:] if x.op in KEEPS else u))
            x.t = TOK.sub(lambda m: f'{m[1]}[{next(new)}]', x.t)
            x.defs, x.uses = d, u
        s.pair = {f'{a}.{k}': f'{b}.{k}' for a, b in s.pair.items() for k in range(1, cnt.get(a, 0) + 1)}
        n = len(s.ins); s.pred, s.succ = [set() for _ in s.ins], [set() for _ in s.ins]
        where, readers, s.chain, c, flags, loads = {}, {}, [None] * n, -1, None, []
        for i, x in enumerate(s.ins):
            for u in x.uses:
                if u in where: s.pred[i].add(where[u])
            for d in x.defs:
                where[d] = i
                if d in s.same: s.pred[i].update(readers.get(s.same[d], []))
            for u in x.uses: readers.setdefault(u, []).append(i)
            if x.op in SETS and x.op not in READS: c += 1
            if x.op in SETS or x.op in READS: s.chain[i] = c
            if x.op in READS: s.pred[i].add(flags)
            if x.op in SETS: flags = i
            if x.load: loads.append(i)
            if x.store: s.pred[i].update(loads)                                # the result may overlap the inputs
            s.pred[i].discard(i)
        for i in range(n):
            for p in s.pred[i]: s.succ[p].add(i)
        behind = [set() for _ in s.ins]                                        # flag chains an instruction depends on
        for i in range(n):
            for p in s.pred[i]: behind[i] |= behind[p] | ({s.chain[p]} - {None})
        s.need = {k: set().union(*[behind[i] for i in range(n) if s.chain[i] == k]) - {k} for k in range(c + 1)}
        s.path = [0] * n
        for i in reversed(range(n)): s.path[i] = s.ins[i].lat + max([s.path[j] for j in s.succ[i]], default=0)

    def schedule(s, pull, live, cap, window=999):
        """Issue order of a machine with six slots per cycle and the units in cap. pull: weight of the original order against
        the critical path; live: values in registers; window: how far an instruction may move ahead of the oldest waiting one."""
        n = len(s.ins); left = [len(p) for p in s.pred]; ready = [0] * n
        avail, out, cyc, idle = [i for i in range(n) if not left[i]], [], 0, 0
        todo = {k: s.chain.count(k) for k in s.need}; owner, uses = None, {}
        for x in s.ins:
            for u in x.uses: uses[u] = uses.get(u, 0) + 1
        inuse = 0
        while len(out) < n:
            used, slots, any_ = dict.fromkeys(cap, 0), 0, False
            oldest = min(set(range(n)) - set(out))
            while True:
                pick = None
                for i in sorted(avail, key=lambda i: pull * i - s.path[i]):
                    x, c = s.ins[i], s.chain[i]
                    if ready[i] > cyc or i > oldest + window or slots + x.uops > 6 or used[x.unit] >= cap[x.unit]: continue
                    if x.unit in 'MF' and used['M'] + used['F'] >= 3 or x.unit in 'VX' and used['V'] + used['X'] >= 4: continue
                    if c is not None and x.op in SETS and x.op not in READS and (owner is not None or any(todo[k] for k in s.need[c])): continue
                    gone = sum(1 for u in set(x.uses) if uses[u] == x.uses.count(u))
                    if inuse + len(x.defs) - gone > live and len(x.defs) > gone and idle < 40: continue
                    pick = i; break
                if pick is None: break
                x, c = s.ins[pick], s.chain[pick]; avail.remove(pick); out.append(pick); any_ = True
                slots += x.uops; used[x.unit] += 1
                if c is not None:
                    owner = c; todo[c] -= 1
                    if not todo[c]: owner = None
                for u in x.uses:
                    uses[u] -= 1
                    if not uses[u] and not u.endswith('.0'): inuse -= 1
                inuse += sum(1 for d in x.defs if uses.get(d))
                for j in s.succ[pick]:
                    left[j] -= 1; ready[j] = max(ready[j], cyc + x.lat)
                    if not left[j]: avail.append(j)
            cyc += 1; idle = 0 if any_ else idle + 1
            if idle > 60: return None
        return out

    def allocate(s, order, pool, fixed, hold=()):
        """Physical registers in the given order. fixed: registers set before this block and kept; hold: names that are live after it."""
        kind = {m[2]: 'x' if m[1] in 'xw' else 'v' for x in s.ins for m in TOK.finditer(x.t)}
        last = {u: k for k, i in enumerate(order) for u in s.ins[i].uses}
        free, reg, held, out = {k: sorted(v) for k, v in pool.items()}, {f'{n}.0': r for n, r in fixed.items()}, {}, []
        first = {b: a for a, b in s.pair.items()}
        for k, i in enumerate(order):
            x = s.ins[i]; use = {u: reg[u] for u in x.uses}
            for u in dict.fromkeys(x.uses):
                if last[u] == k and not u.endswith('.0') and not (x.defs and s.same.get(x.defs[0]) == u): free[kind[u]].append(use[u])
            for d in x.defs:
                f = sorted(free[kind[d]])
                if d in s.same: reg[d] = use[s.same[d]]; continue
                if d in held: reg[d] = held.pop(d); continue
                if d in s.pair or d in first:
                    lo = [r for r in f if r + 1 in f]
                    if not lo: return None
                    r = min(lo, key=lambda r: (r % 2, r)); two = (r, r + 1) if d in s.pair else (r + 1, r)
                    reg[d] = two[0]; held[s.pair.get(d) or first[d]] = two[1]
                    free[kind[d]] = [q for q in f if q not in two]
                    continue
                if not f: return None
                r = next((r for r in f if s.pair and r ^ 1 not in f), f[-1] if s.pair else free[kind[d]][0])
                free[kind[d]].remove(r); reg[d] = r
            now = {**use, **{d: reg[d] for d in x.defs}}
            for d in x.defs:
                if d not in last and d.split('.')[0] not in hold: free[kind[d]].append(reg[d])
            out.append(TOK.sub(lambda m: m[1] + str(now[m[2]]), x.t))
        s.reg = reg
        return out

def go(line):
    """One instruction from GNU to Go syntax."""
    op, _, rest = line.partition(' ')
    a = [x.strip() for x in re.findall(r'\{[^}]*\}|\[[^\]]*\]|[^,\s][^,]*', rest)]
    def r(x):
        m = re.fullmatch(r'v(\d+)\.(\d+)([bhsd])', x)
        if m: return f'V{m[1]}.{m[3].upper()}{m[2]}'
        m = re.fullmatch(r'v(\d+)\.d\[(\d)\]', x)
        if m: return f'V{m[1]}.D[{m[2]}]'
        if x.startswith('{'): return '[' + ', '.join(r(y.strip()) for y in x[1:-1].split(',')) + ']'
        if x.startswith('['):
            y = [z.strip() for z in x[1:-1].split(',')]
            return (y[1][1:] if len(y) > 1 and y[1] != '#0' else '') + f'({r(y[0])})'
        if x in ('xzr', 'wzr'): return 'ZR'
        if x[0] == '#': return '$' + x[1:]
        return {'x': 'R', 'w': 'R', 'q': 'F', 'd': 'F'}[x[0]] + x[1:]
    vec = rest[0] in 'vqd'
    if op == 'eor3k': op = 'eor3'; a.insert(1, a[0])
    if op == 'ldp': return f"{'FLDPQ' if vec else 'LDP'}\t{r(a[2])}, ({r(a[0])}, {r(a[1])})"
    if op == 'stp': return f"{'FSTPQ' if vec else 'STP'}\t({r(a[0])}, {r(a[1])}), {r(a[2])}"
    mem = {'q': 'FMOVQ', 'd': 'FMOVD', 'x': 'MOVD'}
    if op == 'ldr': return f'{mem[rest[0]]}\t{r(a[1])}, {r(a[0])}'
    if op == 'str': return f'{mem[rest[0]]}\t{r(a[0])}, {r(a[1])}'
    if vec:
        n = {'movi': 'VMOVI', 'sub': 'VSUB', 'add': 'VADD'}.get(op, 'V' + op.upper())
        return f'{n}\t' + ', '.join(r(x) for x in reversed(a))
    cond = {'hi': 'HI', 'cs': 'CS', 'cc': 'CC', 'ls': 'LS', 'lo': 'LO', 'hs': 'HS', 'eq': 'EQ', 'ne': 'NE'}
    if op == 'csel': return f'CSEL\t{cond[a[3]]}, {r(a[1])}, {r(a[2])}, {r(a[0])}'
    if op in ('cset', 'csetm'): return f'{op.upper()}\t{cond[a[1]]}, {r(a[0])}'
    if op in ('cmp', 'cmn'): return f'{op.upper()}\t{r(a[1])}, {r(a[0])}'
    if op == 'extr': return f'EXTR\t{r(a[3])}, {r(a[2])}, {r(a[1])}, {r(a[0])}'
    if len(a) == 4 and re.match(r'ls[lr] #', a[3]):                             # shifted operand
        return f"{op.upper()}\t{r(a[2])}{'<<' if a[3][2] == 'l' else '>>'}{a[3][5:]}, {r(a[1])}, {r(a[0])}"
    return f'{op.upper()}\t' + ', '.join(r(x) for x in reversed(a))

CAP = {'L': 2, 'S': 2, 'M': 2, 'F': 2, 'A': 4, 'V': 4, 'X': 1}

def program():
    P = []; p = P.append
    p('ldrarg x[pa], #8'); p('ldrarg x[pb], #16')
    for i in range(6):                                                         # a is read again for every row: fewer registers
        for j in range(0, 6, 2): p(f'ldp x[a{j}], x[a{j+1}], [x[pa], #{8*j}]')
        p(f"ldr x[b{i}], [x[pb]{f', #{8*i}' if i else ''}]")
        for j in range(6):
            p(f"mul x[{'A0' if i == j == 0 else f'l{j}'}], x[a{j}], x[b{i}]"); p(f'umulh x[h{j}], x[a{j}], x[b{i}]')
        if i == 0:                                                             # A = a*b0
            p('adds x[A1], x[l1], x[h0]')
            for j in range(2, 6): p(f'adcs x[A{j}], x[l{j}], x[h{j-1}]')
            p('adc x[A6], x[h5], xzr')
        else:                                                                  # q = a*bi, A += q << 64i
            p('adds x[q1], x[l1], x[h0]')
            for j in range(2, 6): p(f'adcs x[q{j}], x[l{j}], x[h{j-1}]')
            p('adc x[q6], x[h5], xzr')
            p(f'adds x[A{i}], x[A{i}], x[l0]')
            for j in range(1, 6): p(f'adcs x[A{i+j}], x[A{i+j}], x[q{j}]')
            p(f'adc x[A{i+6}], x[q6], xzr')
        # reduction digit i: limb A_i is final
        r = f'A{i}'
        if i: p(f'sub x[r], x[A{i}], x[k0]'); r = 'r'
        p(f'lsr x[rh], x[{r}], #32'); p(f'lsl x[xs], x[{r}], #32'); p(f'add x[m{i}], x[{r}], x[{r}], lsl #32')
        p(f'adds w[h], w[{r}], w[rh]'); p('adc w[w], w[h], wzr')          # h = (r_l + r_h) mod 2^32, w = h + carry
        p(f'fmov d[mv{i}], x[m{i}]')                                           # kept in a vector register until the end
        if i == 0:                                                             # K = floor(m*Q/2^64) = (m*2^32 - w) + m*2^64
            p('subs x[k0], x[xs], x[w]'); p('sbc x[g1], x[h], xzr')
            p(f'adds x[k1], x[m{i}], x[g1]'); p('adc x[k2], xzr, xzr')
            continue
        p('subs x[g0], x[xs], x[w]'); p('sbc x[g1], x[h], xzr')           # G = m*2^32 - w
        p('add x[g1k], x[g1], x[k2]')
        p('cmn x[k0], x[r]')                                                   # carry = [A_i < k0]
        p('adcs x[k0], x[k1], x[g0]'); p(f'adcs x[k1], x[m{i}], x[g1k]'); p('adc x[k2], xzr, xzr')
    # V = T_hi + M - K, then minus p if V >= p
    for j in range(6): p(f'fmov x[mm{j}], d[mv{j}]')
    p('adds x[s0], x[A6], x[mm0]')
    for j in range(1, 6): p(f'adcs x[s{j}], x[A{6+j}], x[mm{j}]')
    p('adc x[s6], xzr, xzr')
    p('subs x[v0], x[s0], x[k0]'); p('sbcs x[v1], x[s1], x[k1]'); p('sbcs x[v2], x[s2], x[k2]')
    for j in range(3, 6): p(f'sbcs x[v{j}], x[s{j}], xzr')
    p('sbc x[v6], x[s6], xzr')
    p('mov x[p0], #0xffffffff'); p('mov x[p1], #0xffffffff00000000'); p('mov x[p2], #0xfffffffffffffffe')
    p('subs x[u0], x[v0], x[p0]'); p('sbcs x[u1], x[v1], x[p1]'); p('sbcs x[u2], x[v2], x[p2]')
    for j in range(3, 6): p(f'adcs x[u{j}], x[v{j}], xzr')                    # minus 2^64-1 with borrow
    p('sbcs x[top], x[v6], xzr')                                              # carry set: V >= p
    for j in range(6): p(f'csel x[o{j}], x[u{j}], x[v{j}], cs')
    p('ldrarg x[c], #0')
    for j in range(0, 6, 2): p(f'stp x[o{j}], x[o{j+1}], [x[c], #{8*j}]')
    return P

def simulate(P, a, b):
    """Runs the program in order on Python integers; returns the 6 stored limbs."""
    M64 = (1 << 64) - 1; reg = {}; C = 0; Z = 0; out = {}
    mem = {8: a, 16: b}
    def val(x):
        x = x.strip()
        if x in ('xzr', 'wzr'): return 0
        if x.startswith('#'): return int(x[1:], 0)
        m = re.fullmatch(r'([xw])\[(\w+)\]', x); v = reg[m[2]]
        return v & 0xffffffff if m[1] == 'w' else v
    for l in P:
        op, _, rest = l.partition(' ')
        a_ = [y.strip() for y in re.findall(r'\[[^\[\]]*\]\]?|[^,]+', rest)]
        a_ = [y for y in (z.strip() for z in re.split(r',(?![^\[]*\])', rest))]
        name = lambda x: re.fullmatch(r'[xw]\[(\w+)\]', x)[1]
        bits = 32 if a_[0].startswith('w') else 64; MK = (1 << bits) - 1
        if op == 'ldrarg': reg[name(a_[0])] = int(a_[1][1:]); continue
        if op == 'ldp':
            base, off = re.fullmatch(r'\[x\[(\w+)\](?:, #(\d+))?\]', a_[2]).groups()
            src = mem[reg[base]]; o = int(off or 0) // 8
            reg[name(a_[0])] = src[o]; reg[name(a_[1])] = src[o + 1]; continue
        if op == 'stp':
            base, off = re.fullmatch(r'\[x\[(\w+)\](?:, #(\d+))?\]', a_[2]).groups()
            o = int(off or 0) // 8; out[o] = val(a_[0]); out[o + 1] = val(a_[1]); continue
        if op == 'mov': reg[name(a_[0])] = val(a_[1]); continue
        if op == 'fmov': reg[re.fullmatch(r'[xwd]\[(\w+)\]', a_[0])[1]] = reg[re.fullmatch(r'[xwd]\[(\w+)\]', a_[1])[1]]; continue
        if op == 'ldr':
            base, off = re.fullmatch(r'\[x\[(\w+)\](?:, #(\d+))?\]', a_[1]).groups()
            reg[name(a_[0])] = mem[reg[base]][int(off or 0) // 8]; continue
        if op == 'csel':
            cond = {'cs': C == 1, 'cc': C == 0, 'ne': Z == 0, 'eq': Z == 1}[a_[3]]
            reg[name(a_[0])] = val(a_[1]) if cond else val(a_[2]); continue
        if op in ('cmn', 'cmp'):
            x, y = val(a_[0]), val(a_[1])
            s = x + y if op == 'cmn' else x + (y ^ MK) + 1
            C = s >> bits; Z = int(s & MK == 0); continue
        x = val(a_[1]); y = val(a_[2]) if len(a_) > 2 else 0
        if len(a_) == 4:
            sh, n = a_[3].split(' #'); y = (y << int(n)) & MK if sh == 'lsl' else y >> int(n)
        if op == 'lsl': r = (x << int(a_[2][1:])) & MK
        elif op == 'lsr': r = x >> int(a_[2][1:])
        elif op == 'mul': r = (x * y) & MK
        elif op == 'umulh': r = (x * y) >> 64
        elif op in ('add', 'adds'): s = x + y; r = s & MK
        elif op in ('adc', 'adcs'): s = x + y + C; r = s & MK
        elif op in ('sub', 'subs'): s = x + (y ^ MK) + 1; r = s & MK
        elif op in ('sbc', 'sbcs'): s = x + (y ^ MK) + C; r = s & MK
        else: raise SystemExit('unknown ' + op)
        if op in ('adds', 'adcs', 'subs', 'sbcs'): C = s >> bits; Z = int(r == 0)
        reg[name(a_[0])] = r
    return [out[j] for j in range(6)]

POOL = [r for r in range(27) if r != 18]
def emit(pull=2, live=22, window=40):
    g = Prog(program())
    order = g.schedule(pull, live, CAP, window)
    lines = order and g.allocate(order, {'x': POOL, 'v': list(range(32))}, {})
    if not lines: return None
    out = []
    for l in lines:
        op, _, rest = l.partition(' ')
        if op == 'ldrarg':
            off = int(rest.split('#')[1]); out.append(f"\tMOVD\t{['c', 'a', 'b'][off // 8]}+{off}(FP), R{rest.split(',')[0].strip()[1:]}")
        elif op == 'mov':
            d, imm = [x.strip() for x in rest.split(',')]; out.append(f'\tMOVD\t${imm[1:]}, R{d[1:]}')
        elif op == 'fmov':
            d, x = [y.strip() for y in rest.split(',')]
            out.append(f'\tFMOVD\tR{x[1:]}, F{d[1:]}' if d[0] == 'd' else f'\tFMOVD\tF{x[1:]}, R{d[1:]}')
        else:
            t = go(l)
            if rest.startswith('w'): t = t.replace('\t', 'W\t', 1)
            out.append('\t' + t)
    return out

if __name__ == '__main__':
    args = [float(x) for x in sys.argv[1:]] or [2, 22, 20]  # measured best: weight of the program order, values in flight, scheduler window
    out = emit(args[0], int(args[1]), int(args[2]))
    if not out: raise SystemExit('no register allocation')
    print('''// Generated by csrc/gen.py. DO NOT EDIT.

//go:build arm64

#include "textflag.h"

// func fp384Mul(c, a, b *fp384)
TEXT ·fp384Mul(SB), NOSPLIT, $0-24''')
    print('\n'.join(out))
    print('\tRET')
