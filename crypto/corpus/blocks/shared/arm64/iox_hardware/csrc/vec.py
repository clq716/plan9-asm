"""Register allocation for NEON code that keeps more values than there are registers.

The code is a list of Op in the order in which it is to be executed. Every
value has a number and is defined once. First the values that are needed last
are stored to the stack until the rest fits, then the values get registers. At
the end of a loop body every value must be back in the register, or in the stack
slot, in which the next iteration expects it."""
import random

REGS = range(32)
FAR = 1 << 30
LIMIT = 31      # one register stays free, otherwise a loop body may need extra moves
TRIES = 30


class Op:
    """text.format(d, s0, s1, ...) is the instruction, d the result or None. If
    tied, the instruction overwrites its first source."""

    def __init__(self, text, d, src, tied):
        self.text, self.d, self.src, self.tied = text, d, src, tied


class Values:
    """Builds the list of operations. slot is the place of a value on the stack."""

    def __init__(self, base=None):
        self.n = base.n if base else 0
        self.slot = dict(base.slot) if base else {}
        self.ops = []

    def new(self, slot=None):
        self.n += 1
        if slot is not None:
            self.slot[self.n] = slot
        return self.n

    def op(self, text, *src, slot=None, tied=False, d=True):
        r = self.new(slot) if d else None
        self.ops.append(Op(text, r, src, tied))
        return r

    def add(self, a, b, **k):
        return self.op("VADD V{2}.S4, V{1}.S4, V{0}.S4", a, b, **k)

    def eor(self, a, b, **k):
        return self.op("VEOR V{2}.B16, V{1}.B16, V{0}.B16", a, b, **k)

    def rol(self, v, n, **k):
        t = self.op(f"VSHL ${n}, V{{1}}.S4, V{{0}}.S4", v)
        return self.op(f"VSRI ${32-n}, V{{2}}.S4, V{{0}}.S4", t, v, tied=True, **k)

    def transpose(self, x):
        def trn(k, s, a, b):
            return self.op(f"VTRN{k} V{{2}}.{s}, V{{1}}.{s}, V{{0}}.{s}", a, b)
        p, q = trn(1, "S4", x[0], x[1]), trn(2, "S4", x[0], x[1])
        u, v = trn(1, "S4", x[2], x[3]), trn(2, "S4", x[2], x[3])
        return [trn(1, "D2", p, u), trn(1, "D2", q, v), trn(2, "D2", p, u), trn(2, "D2", q, v)]

    def xor2(self, o, a, b):
        """32 bytes at offset o: R3 = R1 ^ (a, b)."""
        m = [self.op(f"FMOVQ {o + 16 * j}(R1), F{{0}}") for j in (0, 1)]
        y = [self.eor(m[0], a), self.eor(m[1], b)]
        for j in (0, 1):
            self.op(f"FMOVQ F{{1}}, {o + 16 * j}(R3)", y[j], d=False)


def spill(g, at_start, next_iter, clean):
    """Inserts ("ld", value) and ("st", value). at_start is the set of values in registers
    at the start, clean those that are in memory as well; next_iter maps a
    value at the end of a loop to its name at the start."""
    ops, uses = g.ops, {}
    for i, o in enumerate(ops):
        for x in o.src:
            uses.setdefault(x, []).append(i)

    def next_use(x, i):
        for p in uses.get(x, ()):
            if p >= i:
                return p
        return len(ops) + uses[next_iter[x]][0] if x in next_iter else FAR

    inreg, mem, out = set(at_start), set(clean), []

    def room(i, keep=()):
        while len(inreg) >= LIMIT:
            x = max((x for x in inreg if x not in keep and x in g.slot), key=lambda x: (next_use(x, i), x))
            if x not in mem:
                out.append(("st", x))
                mem.add(x)
            inreg.discard(x)

    for i, o in enumerate(ops):
        for x in o.src:
            if x not in inreg:
                room(i, o.src)
                out.append(("ld", x))
                inreg.add(x)
                mem.add(x)
        inreg -= {x for x in o.src if next_use(x, i + 1) == FAR}
        if o.d is not None:
            room(i + 1)
            inreg.add(o.d)
        out.append(o)
    return out, inreg


def color(code, at_start, start_reg, next_iter):
    """Assigns registers to the stretches of code in which a value stays in one."""
    cur, span = {}, []      # value -> its current stretch; [first, last, value, register]
    todo = []               # (instruction, stretch of the result, stretches of the sources)

    def new(x, t):
        span.append([t, t, x, None])
        cur[x] = len(span) - 1
        return cur[x]

    for x in sorted(at_start):
        new(x, -1)
    for t, o in enumerate(code):
        if isinstance(o, tuple):
            if o[0] == "ld":
                todo.append((o, new(o[1], t), []))
            else:
                span[cur[o[1]]][1] = t
                todo.append((o, None, [cur[o[1]]]))
            continue
        s = [cur[x] for x in o.src]
        for k in s:
            span[k][1] = t
        if o.tied:
            cur[o.d] = s[0]
        elif o.d is not None:
            new(o.d, t)
        todo.append((o, cur.get(o.d), s))
    back = {cur[x]: next_iter[x] for x in code.end if x in next_iter}
    rng = random.Random(1)
    for _ in range(TRIES):
        first = dict(start_reg or zip(sorted(at_start), rng.sample(REGS, len(at_start))))
        tried = [list(x) for x in span]
        if assign(tried, back, first, rng):
            return todo, {k: x[3] for k, x in enumerate(tried)}, first
    raise SystemExit("no register assignment found")


def assign(span, back, first, rng):
    """Fills in the registers. The stretches in back reach the end of a loop and
    need the register that first gives to their name in the next iteration."""
    used = {r: [] for r in REGS}    # register -> its stretches so far
    due = {first[y]: span[k][0] for k, y in back.items()}

    def last(r):
        return max((span[k][1] for k in used[r]), default=-1)

    def swaps(c, r):
        """Times after which the stretches of two registers can be swapped."""
        both = [span[k] for k in used[c] + used[r]]
        fixed = max((span[k][0] for k in used[c] + used[r] if k in back or span[k][0] < 0), default=-1)
        return [t for t in sorted({x[1] for x in both}) if t > fixed and not any(x[0] < t < x[1] for x in both)]

    def swap(c, r, t):
        for q, new in ((c, [k for k in used[r] if span[k][0] >= t]), (r, [k for k in used[c] if span[k][0] >= t])):
            for k in new:
                span[k][3] = q
        both = used[c] + used[r]
        for q in (c, r):
            used[q] = [k for k in both if span[k][3] == q]

    def make_free(c, s):
        """Moves stretches to other registers until c is free at s."""
        for _ in range(3000):
            for r in REGS:
                t = [t for t in swaps(c, r) if t <= s] if r != c and last(r) <= s else []
                if t:
                    swap(c, r, rng.choice(t))
                    return True
            for _ in range(10):
                a, b = rng.sample(REGS, 2)
                t = [t for t in swaps(a, b) if t <= s]
                if t:
                    swap(a, b, rng.choice(t))
            if last(c) <= s:
                return True
        return False

    for k, (s, e, x, _) in enumerate(span):
        if s < 0:
            r = first[x]
            if k in back and r != first[back[k]]:
                return False
        else:
            free = [r for r in REGS if last(r) <= s]
            rng.shuffle(free)
            if k in back:
                r = first[back[k]]
                if r not in free and not make_free(r, s):
                    return False
            else:
                # the register that is reserved for the next iteration soonest, but not too soon
                r = min(free, key=lambda r: (due.get(r, FAR) < e, due.get(r, FAR)))
        span[k][3] = r
        used[r].append(k)
        if k in back:
            span[k][1] = FAR
    return True


class Code(list):
    end = ()


def verify(g, code, todo, reg, at, first, next_iter, clean):
    """Follows the values through the registers and slots."""
    r = {first[x]: x for x in at}
    outside = {x for o in g.ops for x in o.src} - {o.d for o in g.ops}
    m = {g.slot[x]: x for x in outside if x not in at or x in clean}
    for c, (o, d, s) in zip(code, todo):
        if isinstance(c, tuple):
            if c[0] == "ld":
                assert m[g.slot[c[1]]] == c[1]
                r[reg[d]] = c[1]
            else:
                assert r[reg[s[0]]] == c[1]
                m[g.slot[c[1]]] = c[1]
            continue
        assert [r[reg[k]] for k in s] == list(c.src)
        if c.d is not None:
            r[reg[d]] = c.d
    for x, y in next_iter.items():
        assert r.get(first[y]) == x if y in first else m[g.slot[y]] == x


def finish(g, todo, reg, off):
    out = []
    for o, d, s in todo:
        if isinstance(o, tuple):
            m = off(g.slot[o[1]])
            out.append(f"FMOVQ {m}, F{reg[d]}" if o[0] == "ld" else f"FMOVQ F{reg[s[0]]}, {m}")
        else:
            out.append(o.text.format(reg.get(d), *(reg[k] for k in s)))
    return out


def loop(g, start, end, off, clean=()):
    """Returns the loop body and the registers at its start; the other values of start
    are then expected in their slots."""
    next_iter = dict(zip(end, start))
    order = [x for o in g.ops for x in o.src]
    at = set(sorted(start, key=order.index)[:len(REGS)])
    best = None
    for _ in range(20):     # tries the set that the loop ended with as the set to start with
        out, inreg = spill(g, at, next_iter, clean)
        new = {next_iter[x] for x in inreg}
        name = {y: x for x, y in next_iter.items()}
        out += [("st", name[y]) for y in sorted(new - at)] + [("ld", name[y]) for y in sorted(at - new)]
        if best is None or len(out) < len(best[0]):
            best = out, at
        if new == at:
            break
        at = new
    out, at = best
    code = Code(out)
    code.end = {name[y] for y in at}
    todo, reg, first = color(code, at, None, next_iter)
    verify(g, code, todo, reg, at, first, next_iter, clean)
    return finish(g, todo, reg, off), first


def straight(g, start_reg, off):
    """Code without a loop that starts with the given registers."""
    out, _ = spill(g, set(start_reg), {}, ())
    todo, reg, _ = color(Code(out), set(start_reg), start_reg, {})
    verify(g, out, todo, reg, set(start_reg), start_reg, {}, ())
    return finish(g, todo, reg, off)


def pairs(lines):
    """Merges neighbouring loads or stores of 16 bytes."""
    out = []
    for l in lines:
        if out and out[-1].startswith("FMOVQ ") and l.startswith("FMOVQ ") and "SB" not in out[-1] + l:
            a, b = out[-1][6:].split(", "), l[6:].split(", ")
            store = a[0][0] == "F"
            if store == (b[0][0] == "F"):
                (r, m), (r2, m2) = (a, b) if store else (a[::-1], b[::-1])
                (o, p), (o2, p2) = m.split("("), m2.split("(")
                if p == p2 and abs(int(o or 0) - int(o2 or 0)) == 16 and r != r2:
                    if int(o or 0) > int(o2 or 0):
                        r, r2, m = r2, r, m2
                    out[-1] = f"FSTPQ ({r}, {r2}), {m}" if store else f"FLDPQ {m}, ({r}, {r2})"
                    continue
        out.append(l)
    return out
