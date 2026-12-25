# pack[m]: byte indexes that move the items whose bit is set in m to the front,
# in order; the other positions hold 0.
import sys
w = int(sys.argv[1])
print("/* written by pack.py %d */" % w)
print("static const uint8_t pack[256][%d] = {" % (8 * w))
for m in range(256):
    k = [i for i in range(8) if m >> i & 1]
    b = [i * w + j for i in k for j in range(w)]
    print("  {" + ", ".join(map(str, b + [0] * (8 * w - len(b)))) + "},")
print("};")
