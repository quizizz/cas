import struct, sys, random, math
from decimal import Decimal, getcontext
from fractions import Fraction
getcontext().prec = 70
def f(bits): return struct.unpack(">d", bytes.fromhex(bits))[0]
def b(x): return struct.pack(">d", x).hex()
lines = [l for l in open(sys.argv[1]) if l.startswith("pow ")]
random.seed(int(sys.argv[3]))
random.shuffle(lines)
out = []
count = int(sys.argv[4])
hard = [(-24.0, 34.0), (28.0, 19.0), (8.0, 1/3), (1.1, 10.0), (23.0, 1.5), (10.0, -9.0), (6.25, 1.5), (81.0, 0.25), (16.0, 0.75), (2.0, 0.5), (10.0, 308.0), (10.0, -323.0), (2.0, -1074.0), (2.0, -1075.0), (1.0000000000000002, 4503599627370496.0), (0.9999999999999999, 9007199254740992.0), (3.0, 33.0), (3.0, 34.0), (5.0, 23.0), (5.0, 24.0), (1.5, 100.0), (0.1, 3.0), (9.0, 0.5), (2.25, 2.5), (1e-320, 0.5), (1e-310, 2.0), (1.7976931348623157e308, 1.0000000000000002), (10.0, 0.30102999566398114)]
pairs = hard[:]
for line in lines:
    p = line.split()
    pairs.append((f(p[1]), f(p[2])))
    if len(pairs) >= count: break
for x, y in pairs:
    if x != x or y != y or math.isinf(x) or math.isinf(y) or x == 0 or y == 0:
        continue
    yisint = (y == math.floor(y))
    if x < 0 and not yisint:
        continue
    neg = x < 0 and yisint and (abs(y) < 2**53) and (int(abs(y)) % 2 == 1)
    try:
        val = Decimal(abs(x)) ** Decimal(y)
    except Exception:
        continue
    fr = Fraction(val)
    try:
        cr = float(fr)
    except OverflowError:
        cr = math.inf
    if 0 < cr < 2.3e-308 or cr == 0:
        continue
    mid_check = abs((fr - Fraction(cr)) / Fraction(math.ulp(cr))) if cr != math.inf else 0
    if abs(abs(mid_check) - Fraction(1, 2)) < Fraction(1, 10**12) and not (yisint and abs(y) < 200):
        continue
    if yisint and abs(y) < 200 and cr != math.inf:
        exact = Fraction(abs(x)) ** int(y)
        cr = float(exact)
    out.append("pow %s %s %s" % (b(x), b(y), b(-cr if neg else cr)))
open(sys.argv[2], "w").write("\n".join(out) + "\n")
print("wrote", len(out))
