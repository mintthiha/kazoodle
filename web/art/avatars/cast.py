"""The eight avatars. Each function models one in a pose:

  offer  holding its prop out at you: the picture in the carousel
  cheer  arms in the air: shown once it has been picked
  icon   the same face with its arms down, cropped to a round icon

and returns what the icon's picture should show: ((x, y, z), height).

They are one family, and what makes them one is also what keeps them silly:
a single fuzzy lump for a body, stubby limbs, eyes far too big for it, and a mouth
with something wrong with it. Nobody is sleek, and nobody quite looks at you.
"""

import math
import random

import bpy
from clay import (
    Blob,
    ball,
    buck_tooth,
    clay,
    eye,
    facing,
    fang,
    felt,
    fur,
    grin,
    lathe,
    mouth,
    new_object,
    oval,
    parting,
    placed,
    ring,
    spin,
    spot,
    tongue,
    upright,
    wire,
)
from mathutils import Vector
from props import balloon, croissant, donut, ice_cream, kazoo, lollipop, microphone, mug


# ── limbs ──────────────────────────────────────────────────────────────────


def arms(b, pose, x, z, r=0.15):
    """Adds both arms to a body, with shoulders at (±x, z). Returns where the hand
    that holds the prop is, or None for an icon."""
    if pose == "icon":
        for s in (-1, 1):
            b.tube([(s * x, 0, z), (s * (x + 0.24), -0.1, z - 0.4), (s * (x + 0.2), -0.2, z - 0.7)], [r * 1.05, r, r])
        return None
    if pose == "cheer":
        hand, other = Vector((-x - 0.42, -0.35, z + 0.82)), Vector((x + 0.46, -0.3, z + 0.82))
        b.tube([(-x, 0, z), (-x - 0.34, -0.12, z + 0.22), hand], [r * 1.05, r, r * 0.95])
        b.tube([(x, 0, z), (x + 0.36, -0.12, z + 0.2), other], [r * 1.05, r, r * 0.95])
    else:
        # Far enough out that what it holds does not hide the face.
        hand, other = Vector((-0.78, -1.35, 0.88)), Vector((x + 0.06, -0.42, z - 0.52))
        b.tube([(-x, 0, z), (-x - 0.22, -0.62, z - 0.3), hand], [r * 1.05, r, r * 0.95])
        b.tube([(x, 0, z), (x + 0.3, -0.12, z - 0.32), other], [r * 1.05, r, r * 0.9])
    b.ball(hand, r * 1.35).ball(other, r * 1.3)
    return hand


def legs(b, pose, x, top, r=0.17, floor=0.0):
    """Adds legs to a body and returns the ankles. Cheering kicks one out."""
    left, right = Vector((-x, 0, floor + 0.16)), Vector((x, 0, floor + 0.16))
    if pose == "cheer":
        right = Vector((x + 0.34, -0.12, floor + 0.42))
    b.tube([(-x, 0, top), (-x, 0, (top + 0.16) / 2), left], [r * 1.1, r, r])
    b.tube([(x, 0, top), ((x + right.x) / 2 + 0.04, -0.03, (top + right.z) / 2), right], [r * 1.1, r, r])
    return left, right


def paws(b, pose, x, top, r=0.17, floor=0.1):
    """Legs that end in big soft feet, standing a little high, to leave room for
    the fur under them."""
    for ankle in legs(b, pose, x, top, r, floor):
        b.ball(ankle + Vector((0, -0.12, -0.02)), (0.25, 0.32, 0.15))


def flippers(pose, x, top, colour):
    """Bare flat feet, much too large, for birds."""
    b = Blob()
    for ankle in legs(b, pose, x, top, 0.085):
        for a in (-0.55, 0, 0.55):
            tip = ankle + Vector((math.sin(a) * 0.4, -math.cos(a) * 0.46, -0.08))
            b.tube([ankle, tip], [0.11, 0.1], n=10)
        b.ball(ankle + Vector((0, -0.24, -0.08)), (0.25, 0.24, 0.065))
    b.done(clay(colour), voxel=0.018)


# ── the cast ───────────────────────────────────────────────────────────────


def duck(pose):
    """Quackers: owns a swim ring, cannot swim."""
    cheer = pose == "cheer"

    def shape():
        b = Blob().ball((0, 0, 0.92), (0.76, 0.68, 0.62)).ball((0, 0, 1.45), (0.68, 0.6, 0.66))
        return b.ball((0, 0.5, 0.95), (0.3, 0.42, 0.24), (0.7, 0, 0))

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.6, 1.2, 0.15)
    for lean in (-0.2, 0.03, 0.24):
        b.tube([(lean * 0.2, 0, 2.0), (lean * 0.6, 0, 2.24), (lean * 1.2, -0.03, 2.4)], [0.09, 0.065, 0.045], n=18)

    def trim(p):
        if p.z > 2.1:
            return 0.45  # the tuft
        # Pressed flat where the swim ring squeezes it.
        return abs(p.z - 0.8) * 5 if abs(p.x) < 0.85 and p.y > -0.75 else 1

    fur(b.done(), "#ffee6a", 0.14, trim=trim)
    flippers(pose, 0.32, 0.5, "#ff8420")
    ring((0, 0, 0.8), 0.76, 0.18, clay("#ff4d5e"), spin("x", 0.08), clay("#fffaf2"))

    # One eye on you, one on something else.
    looks = {"offer": ((-0.45, 0.3), (0.5, -0.3)), "cheer": ((-0.5, 0.5), (0.55, 0.35)), "icon": ((-0.4, 0.3), (0.5, -0.25))}
    eye(face, -0.27, 1.82, 0.29, "#4aa8e8", looks[pose][0], out=0.2)
    eye(face, 0.29, 1.8, 0.25, "#4aa8e8", looks[pose][1], out=0.25)
    orange, under = clay("#ff8a1f"), clay("#e8650c")
    bill = Blob().ball((0, -0.72, 1.42), (0.42, 0.34, 0.085), (0.12, 0, 0)).ball((0, -0.64, 1.47), (0.2, 0.24, 0.11))
    bill.done(orange, voxel=0.016, smooth=5)
    drop = 1.2 if cheer else 1.27
    Blob().ball((0.03, -0.66, drop), (0.32, 0.28, 0.06), (0.4, 0.08, 0)).done(under, voxel=0.016, smooth=5)
    ball((0.03, -0.68, drop + 0.055), (0.2, 0.22, 0.05), clay("#ff7d8e", rough=0.6), spin("x", 0.35))
    if hand:
        kazoo(hand + Vector((0, -0.12, 0.1)), (0.9, -0.2, 0.45) if cheer else (0.9, -0.1, 0.4))
    return (0, 0, 1.6), 1.85


def frog(pose):
    """Sir Hops: knighted himself."""
    cheer = pose == "cheer"

    def shape():
        b = Blob().ball((0, 0, 0.82), (0.74, 0.64, 0.56)).ball((0, -0.02, 1.35), (0.88, 0.68, 0.55))
        return b.ball((-0.44, -0.08, 1.8), 0.29).ball((0.44, -0.08, 1.8), 0.29)

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.62, 1.0, 0.14)
    paws(b, pose, 0.38, 0.5, 0.16)

    def skin(p, n):
        if p.y < -0.2 and (p.x / 0.46) ** 2 + ((p.z - 0.72) / 0.36) ** 2 < 1:
            return "#e2f59a"
        return "#7ddb45"

    fur(b.done(), skin, 0.075, trim=parting(0, 1.3, 0.62, 0.26 if cheer else 0.16))

    looks = {"offer": ((0.5, -0.1), (-0.5, 0.15)), "cheer": ((-0.4, 0.5), (0.4, 0.5)), "icon": ((0.5, -0.1), (-0.5, 0.15))}
    eye(face, -0.45, 1.88, 0.3, "#ff9d1f", looks[pose][0], out=0.12)
    eye(face, 0.45, 1.88, 0.3, "#ff9d1f", looks[pose][1], out=0.12)
    tall = 0.36 if cheer else 0.17
    mouth(face, grin(0, 1.42, 0.6, tall), 0.065)
    buck_tooth(face, -0.07, 1.41, 0.1, 0.065, 0.1)
    buck_tooth(face, 0.07, 1.41, 0.1, 0.065, 0.13)
    if cheer:
        tongue(face, 0, 1.17, 0.26, 0.09, 0.085)
    else:
        at, normal = spot(face, 0.3, 1.24)
        ball(at + normal * 0.09 - Vector((0, 0, 0.06)), (0.1, 0.04, 0.17), clay("#ff7d8e", rough=0.6), spin("y", -0.12))

    # A paper crown, two sizes too small.
    gold, at, tilt = clay("#ffb300", sss=0), Vector((0.03, -0.02, 1.86)), spin("y", 0.2)
    n, rim = 10, []
    for k in range(n * 2 + 1):
        rim.append((k / (n * 2) * math.tau, 0.24 if k % 2 else 0.42))
    crown(at, tilt, 0.25, rim, gold)
    if hand:
        lollipop(hand, (-0.1, 0, 1), 0.85)
    return (0, 0, 1.55), 1.95


def crown(at, turn, r, rim, mat):
    """A band whose top edge zigzags through rim, a list of (angle, height)."""
    verts, faces = [], []
    for a, h in rim:
        verts += [(r * math.cos(a), r * math.sin(a), 0), (r * 1.12 * math.cos(a), r * 1.12 * math.sin(a), h)]
    for k in range(len(rim) - 1):
        faces.append((k * 2, k * 2 + 2, k * 2 + 3, k * 2 + 1))
    mesh = bpy.data.meshes.new("crown")
    mesh.from_pydata(verts, [], faces)
    o = placed(new_object(mesh, mat), at, turn)
    thick = o.modifiers.new("thick", "SOLIDIFY")
    thick.thickness = 0.03
    soft = o.modifiers.new("soft", "BEVEL")
    soft.width, soft.segments = 0.01, 3


def cactus(pose):
    """Hugo: just wants a hug."""
    cheer = pose == "cheer"

    def shape():
        return Blob().ball((0, 0, 1.6), (0.64, 0.6, 0.68)).ball((0, 0, 1.1), (0.62, 0.58, 0.6))

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.5, 1.25, 0.17)

    def ribs(p, n):
        on_trunk = p.x**2 + p.y**2 < 0.5 and p.z < 2.3
        return "#22a877" if on_trunk and math.cos(math.atan2(p.y, p.x) * 14) > 0.35 else "#45d699"

    fur(b.done(), ribs, 0.085, trim=parting(0, 1.3, 0.42, 0.26))

    spike, rnd = clay("#fff7e0"), random.Random(5)
    for i in range(14):
        a = (i + 0.5) / 14 * math.tau
        for z in (1.0, 1.28, 1.56, 1.84, 2.08):
            z += 0.12 if i % 2 else 0
            away = Vector((math.cos(a), math.sin(a), 0))
            hit, p, normal, _ = face.ray_cast(Vector((0, 0, z)) + away * 3, -away)
            on_face = p.y < -0.25 and 1.15 < z < 2.15 and abs(p.x) < 0.56
            if not hit or on_face:
                continue
            for _ in range(3):
                d = normal + Vector([rnd.uniform(-1, 1) for _ in range(3)]) * 0.4
                lathe([(0.02, 0), (0, 0.2)], spike, p, upright(d.normalized()), steps=8)

    lathe([(0, 0.3), (0.5, 0.3), (0.64, 0.78), (0, 0.78)], clay("#e2703a", rough=0.9), soft=0.03)
    rim = [(0.6, 0.74), (0.75, 0.74), (0.76, 0.94), (0.62, 0.94), (0.6, 0.86)]
    lathe(rim, clay("#ee8450", rough=0.9), soft=0.03)
    b = Blob()
    paws(b, pose, 0.28, 0.42, 0.12)
    fur(b.done(voxel=0.022), "#45d699", 0.085, count=2600)

    # Looking up, and please.
    look = (0, 0.45) if cheer else (-0.08, 0.3)
    for s in (-1, 1):
        eye(face, s * 0.27, 1.78, 0.275, "#8a5a2b", look, pupil=1.25, lid="#1c9c6c", shut=0.16, lean=s * 0.42)
    if cheer:
        mouth(face, grin(0, 1.4, 0.24, 0.26), 0.15)
        tongue(face, 0, 1.21, 0.13, 0.06, 0.17)
        buck_tooth(face, 0.06, 1.39, 0.18, 0.06, 0.08)
    else:
        mouth(face, grin(0, 1.36, 0.2, 0.15), 0.15)
        buck_tooth(face, 0.06, 1.36, 0.18, 0.055, 0.07)

    petal, middle, lean = clay("#ff5fa2", sss=0.3), Vector((0.14, -0.06, 2.3)), spin("y", 0.35)
    for i in range(6):
        a = i / 6 * math.tau
        p = Vector((0.17 * math.cos(a), 0.17 * math.sin(a), 0.07))
        ball(middle + lean @ p, (0.14, 0.11, 0.05), petal, lean @ spin("z", a) @ spin("y", -0.5))
    ball(middle + lean @ Vector((0, 0, 0.1)), 0.095, clay("#ffd60a"))
    if hand:
        balloon(hand + Vector((0, 0, 0.05)), 0.62 if cheer else 0.78, -0.1 if cheer else -0.2)
    return (0, 0, 1.68), 1.85


def ghost(pose):
    """Boris: afraid of the dark."""
    cheer = pose == "cheer"

    def shape():
        b = Blob().ball((0, 0, 1.6), (0.7, 0.62, 0.66)).ball((0, 0, 1.1), (0.76, 0.66, 0.6))
        b.ball((0, 0, 0.8), (0.86, 0.72, 0.32))
        for i in range(8):
            a = i / 8 * math.tau + math.pi / 8
            b.ball((0.72 * math.cos(a), 0.6 * math.sin(a), 0.6), (0.23, 0.23, 0.24))
        return b

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.58, 1.2, 0.16)
    parted = parting(0, 1.24, 0.32, 0.2)
    # Combed down, as if a sheet had grown a coat, and short at the hem.
    fur(b.done(), "#f5f2ff", 0.13, hang=0.8, trim=lambda p: min(parted(p), 0.45 + (p.z - 0.45) * 1.2))
    b = Blob()
    ankles = legs(b, pose, 0.29, 0.5, 0.085)
    b.done(clay("#3a3350"), voxel=0.02)
    for a in ankles:
        b = Blob().ball(a + Vector((0, -0.14, -0.03)), (0.23, 0.35, 0.16)).ball(a + Vector((0, 0.04, 0.05)), 0.2)
        felt(b.done(voxel=0.02, smooth=6), "#ff4d6d")

    # Wide open, with next to nothing in them.
    look = (0, 0.1) if cheer else (0.22, -0.05)
    eye(face, -0.29, 1.72, 0.31, "#7a5cff", look, pupil=0.62, out=0.45)
    eye(face, 0.31, 1.7, 0.27, "#7a5cff", look, pupil=0.55, out=0.45)
    if cheer:
        mouth(face, grin(0, 1.34, 0.26, 0.27), 0.12)
        tongue(face, 0, 1.14, 0.14, 0.06, 0.14)
        for x in (-0.1, 0.1):
            buck_tooth(face, x, 1.33, 0.15, 0.055, 0.07)
    else:
        # Chattering.
        mouth(face, oval(0, 1.25, 0.25, 0.115), 0.12)
        for i, x in enumerate((-0.15, -0.05, 0.05, 0.15)):
            buck_tooth(face, x, 1.33 - abs(x) * 0.12, 0.15, 0.05, 0.05 + 0.02 * (i % 2))
            buck_tooth(face, x, 1.22 + abs(x) * 0.12, 0.15, 0.05, 0.035 + 0.02 * (i % 2))

    at, lean = Vector((-0.16, 0, 2.14)), spin("y", -0.3)
    stripes = [clay(c) for c in ("#8a5cff", "#ffd60a")]
    for k in range(6):
        low, high = k / 6, (k + 1) / 6
        lathe([(0.3 * (1 - low), 0.62 * low), (0.3 * (1 - high), 0.62 * high)], stripes[k % 2], at, lean)
    fur(Blob().ball(at + lean @ Vector((0, 0, 0.64)), 0.07).done(voxel=0.014), "#ff5fa2", 0.09, count=700, hang=0)
    if hand:
        microphone(hand + Vector((0, -0.1, 0.1)), (0.35, -0.2, 1) if cheer else (0.3, -0.25, 0.9), 0.95)
    return (0, 0, 1.85), 2.15


def toast(pose):
    """Crusty: tells everyone he is a croissant."""
    cheer = pose == "cheer"

    def slice_of_bread():
        """A square with two round shoulders, not cut very straight."""
        b = Blob()
        # Close together, or the slice comes out quilted.
        for i in range(11):
            for k in range(9):
                b.ball((-0.56 + i * 0.112, 0, 0.66 + k * 0.1), (0.26, 0.27, 0.26))
        for x in (-0.5, -0.38, -0.25, -0.12, 0, 0.12, 0.25, 0.38, 0.5):
            b.ball((x, 0, 1.68 + x * 0.08), (0.42, 0.27, 0.36))
        return b

    face, b = slice_of_bread().done(), slice_of_bread()
    hand = arms(b, pose, 0.78, 1.15, 0.13)
    paws(b, pose, 0.36, 0.55, 0.14)

    def baked(p, n):
        crumb = p.y < -0.12 and abs(p.x) < 0.69 and 0.56 < p.z < 1.9 - 0.5 * max(0, abs(p.x) - 0.5)
        return "#fff0c8" if crumb and p.y > -0.4 else "#cf8a48"

    fur(b.done(), baked, 0.07, trim=parting(0.02, 0.92, 0.28, 0.2))

    eye(face, -0.27, 1.6, 0.31, "#5aa632", (0.1, 0.45) if cheer else (-0.35, -0.15))
    eye(face, 0.33, 1.62, 0.2, "#5aa632", (-0.1, 0.5) if cheer else (0.45, 0.3), out=0.4)
    # Drawn on the bread and then grown out: the pride of the bakery.
    b = Blob()
    for s in (-1, 1):
        curl = []
        for x, z in ((0, 1.25), (0.16, 1.2), (0.34, 1.23), (0.47, 1.36), (0.4, 1.45)):
            at, normal = spot(face, s * x + 0.02, z)
            curl.append(at + normal * 0.1)
        b.tube(curl, [0.06, 0.065, 0.045, 0.03, 0.02], n=30)
    fur(b.done(voxel=0.014, smooth=2), "#6b4028", 0.045, count=1800)
    if cheer:
        mouth(face, grin(0.02, 1.02, 0.25, 0.27), 0.1)
        tongue(face, 0.02, 0.82, 0.14, 0.06, 0.12)
        buck_tooth(face, 0.08, 1.01, 0.13, 0.07, 0.09)
    else:
        mouth(face, grin(0.02, 1.0, 0.24, 0.15), 0.1)
        buck_tooth(face, 0.07, 1.0, 0.13, 0.07, 0.09)

    at = Vector((-0.2, 0, 2.02))
    beret = Blob().ball(at + Vector((0, 0, 0.08)), (0.58, 0.46, 0.15), (0, -0.2, 0))
    beret.ball(at + Vector((-0.18, 0, 0.13)), (0.46, 0.42, 0.16), (0, -0.35, 0))
    beret.ball(at + Vector((-0.02, 0, 0.25)), 0.04).ball(at + Vector((0.0, 0, 0.32)), 0.04)
    felt(beret.done(voxel=0.02), "#e0263c")
    if hand:
        croissant(hand + Vector((0, -0.1, 0.16)), 0.75 if cheer else 0.95, 0.15)
    return (0, 0, 1.45), 2.0


def monster(pose):
    """Blinky: ate the remote. The one the others take after."""
    cheer = pose == "cheer"

    def shape():
        return Blob().ball((0, 0, 1.45), (0.74, 0.66, 0.72)).ball((0, 0, 0.95), (0.76, 0.68, 0.58))

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.62, 1.15, 0.15)
    paws(b, pose, 0.34, 0.5)
    fur(b.done(), "#b67aff", 0.15, hang=0.8, trim=parting(0, 1.04, 0.37, 0.26 if cheer else 0.14))

    look = {"offer": (0.05, -0.12), "cheer": (0, 0.2), "icon": (0.12, 0.05)}[pose]
    eye(face, 0, 1.64, 0.36, "#19c6b0", look)

    wide, tall, z = (0.34, 0.3, 1.14) if cheer else (0.3, 0.13, 1.1)
    mouth(face, grin(0, z, wide, tall), 0.1)
    if cheer:
        tongue(face, 0, z - 0.21, 0.17, 0.07, 0.12)
    for s in (-1, 1):
        fang(face, s * wide * 0.5, z, 0.125)
        horn = Blob().tube([(s * 0.36, 0, 2.0), (s * 0.52, 0, 2.24), (s * 0.5, -0.02, 2.46)], [0.15, 0.1, 0.03])
        horn.done(clay("#ffe2a8"), voxel=0.016, smooth=4)
    if hand:
        donut(hand + (Vector((0, -0.2, 0.25)) if cheer else Vector((0, -0.16, 0.2))), 0.95)
    return (0, 0, 1.58), 1.85


def cat(pose):
    """Beans: has seen the mug, has seen the edge of the table."""
    cheer = pose == "cheer"

    def shape():
        return Blob().ball((0, 0, 0.88), (0.7, 0.62, 0.58)).ball((0, -0.03, 1.5), (0.82, 0.66, 0.62))

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.56, 1.08, 0.15)
    paws(b, pose, 0.34, 0.5)
    for s in (-1, 1):
        b.tube([(s * 0.5, 0, 1.85), (s * 0.6, -0.02, 2.1), (s * 0.66, -0.03, 2.3)], [0.24, 0.14, 0.04])
    b.tube([(0.3, 0.4, 0.6), (0.9, 0.55, 0.55), (1.35, 0.45, 1.05), (1.15, 0.4, 1.75)], [0.13, 0.14, 0.15, 0.14])

    def tabby(p, n):
        if p.y > 0.2 and p.x > 0.75:  # the tail
            return "#fff0da" if p.z > 1.6 else "#d9600f" if math.sin(p.z * 17) > 0.35 else "#ffb45e"
        if p.y < -0.3 and ((p.x / 0.36) ** 2 + ((p.z - 1.27) / 0.2) ** 2 < 1 or (p.x / 0.4) ** 2 + ((p.z - 0.76) / 0.36) ** 2 < 1):
            return "#fff0da"
        crown_stripe = p.z > 1.86 and abs(p.x) < 0.36 and math.cos(p.x * 26) > 0.45
        side_stripe = abs(p.x) > 0.6 and p.z < 1.75 and math.sin(p.z * 21) > 0.45
        return "#d9600f" if crown_stripe or side_stripe else "#ffb45e"

    fur(b.done(), tabby, 0.11, trim=parting(0, 1.2, 0.26, 0.24 if cheer else 0.13))
    for s in (-1, 1):
        ear = Blob().tube([(s * 0.54, -0.19, 1.98), (s * 0.61, -0.17, 2.1), (s * 0.645, -0.13, 2.2)], [0.1, 0.07, 0.03])
        felt(ear.done(voxel=0.016, smooth=4), "#ff9fb0")

    # Half shut: it has seen you, and it does not care.
    look = (0, 0.3) if cheer else (-0.5, -0.2)
    if pose == "icon":
        look = (0.45, -0.05)
    eye(face, -0.3, 1.64, 0.28, "#c9d921", look, lid="#f08a26", shut=0.12 if cheer else 0.48, lean=0.08)
    eye(face, 0.31, 1.64, 0.28, "#c9d921", look, lid="#f08a26", shut=0.12 if cheer else 0.36, lean=-0.1)
    at, normal = spot(face, 0, 1.4)
    ball(at + normal * 0.13, (0.085, 0.05, 0.06), clay("#ff6f86"), facing(normal))
    if cheer:
        mouth(face, grin(0, 1.27, 0.22, 0.25), 0.15)
        tongue(face, 0, 1.09, 0.12, 0.06, 0.17)
        fang(face, -0.12, 1.26, 0.175, 0.8)
    else:
        mouth(face, grin(0.02, 1.27, 0.22, 0.1), 0.15)
        fang(face, -0.1, 1.26, 0.175, 1.05)
    fang(face, 0.13, 1.26, 0.175, 0.8 if cheer else 0.6)
    for s in (-1, 1):
        for dz in (0.08, -0.04, -0.16):
            at, normal = spot(face, s * 0.44, 1.3 + dz * 0.6)
            whisker = [at, at + Vector((s * 0.28, -0.2, dz * 0.5)), at + Vector((s * 0.56, -0.2, dz * 2.0 - 0.06))]
            wire(whisker, 0.012, clay("#5a2a10"))
    if hand and cheer:
        mug(hand + Vector((0, -0.05, 0.1)), 0.9, spin("y", -0.7))
    elif hand:
        mug(hand + Vector((0.02, -0.08, 0.02)), 0.95, spin("y", -0.38) @ spin("x", 0.2))
    return (0, 0, 1.55), 1.95


def penguin(pose):
    """Waddles: always cold, always eating ice cream."""
    cheer = pose == "cheer"

    def shape():
        return Blob().ball((0, 0, 0.9), (0.8, 0.7, 0.66)).ball((0, 0, 1.5), (0.68, 0.6, 0.64))

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.62, 1.12, 0.15)

    def coat(p, n):
        belly = (p.x / 0.52) ** 2 + ((p.z - 0.8) / 0.48) ** 2 < 1
        cheeks = (abs(p.x) - 0.2) ** 2 / 0.09 + ((p.z - 1.55) / 0.36) ** 2 < 1
        return "#ffffff" if p.y < -0.25 and (belly or cheeks) else "#5f8df5"

    fur(b.done(), coat, 0.11)
    flippers(pose, 0.32, 0.4, "#ff9a1f")

    # It only has eyes for the ice cream.
    look = {"offer": ((-0.15, -0.35), (-0.55, -0.3)), "cheer": ((-0.5, 0.4), (-0.6, 0.35)), "icon": ((0.4, -0.2), (-0.4, -0.2))}[pose]
    eye(face, -0.235, 1.62, 0.245, "#3b2a1e", look[0], out=0.4)
    eye(face, 0.245, 1.62, 0.245, "#3b2a1e", look[1], out=0.4)
    orange = clay("#ff9a1f")
    Blob().ball((0, -0.74, 1.41), (0.17, 0.22, 0.07), (0.15, 0, 0)).done(orange, voxel=0.014, smooth=5)
    low = Blob().ball((0.02, -0.69, 1.24 if cheer else 1.32), (0.13, 0.16, 0.05), (0.5 if cheer else 0.25, 0, 0))
    low.done(clay("#e87a0c"), voxel=0.014, smooth=5)

    # Knitted by someone who had only heard of penguins.
    scarf = Blob()
    for i in range(48):
        a = i / 48 * math.tau
        scarf.ball((0.66 * math.cos(a), 0.6 * math.sin(a), 1.13 - 0.05 * math.sin(a)), 0.125)
    scarf.tube([(0.34, -0.64, 1.12), (0.44, -0.84, 0.9), (0.42, -0.86, 0.6)], [0.12, 0.13, 0.14])
    felt(scarf.done(voxel=0.02), lambda p, n: "#fff4e0" if math.sin(math.atan2(p.y, p.x) * 9 + p.z * 9) > 0.2 else "#ff4d5e")
    hat = Blob().ball((0.03, 0.03, 1.95), (0.6, 0.55, 0.42), (0, 0.12, 0))
    felt(hat.done(voxel=0.02), "#ff4d5e")
    brim = Blob()
    for i in range(48):
        a = i / 48 * math.tau
        brim.ball((0.58 * math.cos(a), 0.53 * math.sin(a), 1.9 - 0.12 * math.cos(a)), 0.095)
    felt(brim.done(voxel=0.02), "#fff4e0")
    fur(Blob().ball((0.1, 0.04, 2.42), 0.1).done(voxel=0.014), "#fff4e0", 0.12, count=1200, hang=0)
    if hand:
        ice_cream(hand + Vector((0, -0.14, 0.22)), 0.85 if cheer else 0.9)
    return (0, 0, 1.7), 2.0


CAST = {f.__name__: f for f in (duck, frog, cactus, ghost, toast, monster, cat, penguin)}
