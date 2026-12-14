"""What the avatars hold out at you. `at` is the hand, `d` which way is up."""

import math
import random

from clay import Blob, ball, clay, facing, lathe, metal, ring, spin, upright, wire
from mathutils import Quaternion, Vector


def kazoo(at, d, s=1.0):
    """The instrument the whole app sounds like."""
    d = Vector(d).normalized()
    red, gold = clay("#e8323c", rough=0.25, coat=0.6), metal("#ffc93c")
    turn, o = upright(d), Vector(at) - d * 0.55 * s
    # A thin tail to blow in, a fat belly, and an open end.
    outline = ((0, 0), (0.08, 0), (0.1, 0.15), (0.2, 0.6), (0.21, 0.8), (0.19, 1.15), (0.15, 1.15), (0.14, 0.95), (0, 0.95))
    lathe([(r * s, z * s) for r, z in outline], red, o, turn, soft=0.02)
    ring(o + d * 1.15 * s, 0.17 * s, 0.032 * s, gold, turn)
    ring(o + d * 0.02 * s, 0.07 * s, 0.028 * s, gold, turn)
    # The little turret on top, which is what makes it a kazoo.
    side = Vector((0, -0.45, 1))
    side = (side - d * side.dot(d)).normalized()
    turret = ((0, 0), (0.14, 0), (0.14, 0.12), (0.18, 0.13), (0.18, 0.2), (0.12, 0.2), (0.12, 0.14), (0, 0.14))
    lathe([(r * s, z * s) for r, z in turret], gold, o + d * 0.68 * s + side * 0.14 * s, upright(side), soft=0.01)


def lollipop(at, d, s=1.0):
    """A swirl as big as its owner's head."""
    d, at = Vector(d).normalized(), Vector(at)
    wire([at - d * 0.3 * s, at + d * 0.6 * s], 0.035 * s, clay("#fffaf0"))
    c = at + d * 0.88 * s
    ball(c, (0.4 * s, 0.12 * s, 0.4 * s), clay("#ff5fa2", rough=0.15, coat=0.9))
    swirl = []
    for i in range(90):
        t = i / 89
        a, r = t * math.tau * 2.6, 0.02 + 0.34 * t
        front = -0.118 * math.sqrt(max(0, 1 - (r / 0.41) ** 2))
        swirl.append(c + Vector((r * math.cos(a), front, r * math.sin(a))) * s)
    wire(swirl, 0.036 * s, clay("#ffffff", rough=0.15, coat=0.9), n=200)


def balloon(at, s=1.0, lean=0.0):
    """A cactus's worst idea."""
    at = Vector(at)
    c = at + Vector((lean, 0, 1.12 * s))
    string = [at, at + Vector((0.05, 0, 0.3 * s)), at + Vector((lean * 0.8 - 0.03, 0, 0.5 * s)), c - Vector((0, 0, 0.5 * s))]
    wire(string, 0.012, clay("#ffffff"))
    red = clay("#ff3b4e", rough=0.12, coat=1.0, sss=0.3)
    skin = Blob().ball(c, (0.38 * s, 0.38 * s, 0.42 * s)).ball(c - Vector((0, 0, 0.3 * s)), 0.17 * s)
    skin.done(red, voxel=0.02)
    lathe([(0, 0.09 * s), (0.025 * s, 0.09 * s), (0.075 * s, 0), (0, 0)], red, c - Vector((0, 0, 0.53 * s)))


def microphone(at, d, s=1.0):
    """For a ghost who only knows sad songs."""
    d = Vector(d).normalized()
    turn, o = upright(d), Vector(at) - d * 0.4 * s
    handle = clay("#2b2638", rough=0.35)
    lathe([(0, 0), (0.075 * s, 0), (0.11 * s, 0.75 * s), (0, 0.75 * s)], handle, o, turn, soft=0.02)
    ring(o + d * 0.76 * s, 0.12 * s, 0.035 * s, metal("#ffc93c"), turn)
    head, grid = o + d * 0.93 * s, metal("#8d90a3")
    ball(head, 0.2 * s, metal("#c9ccd8"))
    for k in range(4):
        ring(head, 0.2 * s, 0.008, grid, turn @ spin("z", k * math.pi / 4) @ spin("x", math.pi / 2))
    for z in (-0.1, 0, 0.1):
        ring(head + d * z * s, math.sqrt(0.04 - z * z) * s, 0.008, grid, turn)


def croissant(at, s=1.0, tilt=0.0):
    """Proof, according to the toast, of where it comes from."""
    b, turn = Blob(), spin("y", tilt)
    for i in range(7):
        t = i / 3 - 1
        a, r = t * 1.25, (0.25 - 0.15 * abs(t) ** 1.4) * s
        p = Vector((0.42 * s * math.sin(a), 0, 0.12 * s - 0.36 * s * (1 - math.cos(a))))
        b.ball(Vector(at) + turn @ p, (r * 0.72, r, r * 1.12), (0, a + tilt, 0))
    # Barely softened, so the rolls still show.
    b.done(clay("#d98a35", rough=0.35, coat=0.45, sss=0.2), voxel=0.014, smooth=2)


def donut(at, s=1.0):
    """Pink, with sprinkles."""
    at, turn = Vector(at), facing((0.15, -1, 0.25))
    flat = turn @ spin("x", math.pi / 2)
    ring(at, 0.27 * s, 0.155 * s, clay("#d9954e", rough=0.6), flat)
    icing = clay("#ff8ac4", rough=0.15, coat=0.9)
    ring(at + turn @ Vector((0, -0.035 * s, 0)), 0.27 * s, 0.15 * s, icing, flat)
    rnd = random.Random(4)
    colours = [clay(c, rough=0.3) for c in ("#ffffff", "#ffd60a", "#3ec7ff", "#7be04b")]
    for i in range(34):
        a, b, t = rnd.uniform(0, math.tau), rnd.uniform(-0.9, 0.9), rnd.uniform(0, math.pi)
        r = (0.27 + 0.15 * math.sin(b)) * s
        p = Vector((r * math.cos(a), -(0.15 * math.cos(b) + 0.04) * s, r * math.sin(a)))
        half = Vector((math.cos(t), 0, math.sin(t))) * 0.028 * s
        wire([at + turn @ (p - half), at + turn @ (p + half)], 0.013 * s, colours[i % 4])


def mug(at, s=1.0, turn=None):
    """Near the edge of a table, usually."""
    at, turn = Vector(at), turn or Quaternion()
    blue = clay("#35b6ff", rough=0.2, coat=0.7)
    outline = ((0, 0), (0.24, 0), (0.27, 0.04), (0.27, 0.52), (0.225, 0.52), (0.225, 0.1), (0, 0.1))
    lathe([(r * s, z * s) for r, z in outline], blue, at, turn, soft=0.015)
    lathe([(0, 0.43 * s), (0.226 * s, 0.43 * s)], clay("#5b3320", rough=0.1, coat=1), at, turn)
    handle = ((0.25, 0, 0.42), (0.43, 0, 0.4), (0.45, 0, 0.2), (0.25, 0, 0.12))
    wire([at + turn @ (Vector(p) * s) for p in handle], 0.04 * s, blue)
    # A heart: two eggs leaning against each other.
    for side in (-1, 1):
        x = side * 0.038
        p = Vector((x, -math.sqrt(0.268**2 - x * x), 0.28)) * s
        ball(at + turn @ p, (0.06 * s, 0.02, 0.1 * s), clay("#ffffff"), turn @ spin("y", side * 0.7))


def ice_cream(at, s=1.0):
    """Three scoops, in the snow."""
    at = Vector(at)
    cone = ((0, -0.45), (0.02, -0.45), (0.2, 0.1), (0.17, 0.1), (0, 0.05))
    lathe([(r * s, z * s) for r, z in cone], clay("#e0a458", rough=0.7), at, soft=0.01)
    scoops = (((-0.11, -0.02, 0.2), "#ff9ec7"), ((0.12, -0.02, 0.22), "#fff3d6"), ((0, -0.04, 0.45), "#8fe3c8"))
    for p, colour in scoops:
        p, r = Vector(p), 0.19
        b = Blob().ball(at + p * s, r * s)
        b.ball(at + (p - Vector((0, 0, 0.09))) * s, (r * 1.1 * s, r * 1.1 * s, r * 0.5 * s))
        b.done(clay(colour, rough=0.45, sss=0.3), voxel=0.016, smooth=4)
    ball(at + Vector((0, -0.05, 0.69)) * s, 0.075 * s, clay("#e8323c", rough=0.15, coat=0.9))
    stalk = ((0, -0.05, 0.74), (0.03, -0.04, 0.82), (0.08, -0.04, 0.87))
    wire([at + Vector(p) * s for p in stalk], 0.01 * s, clay("#4d7a2a"))
