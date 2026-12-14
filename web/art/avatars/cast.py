"""The eight avatars. Each function models one in a pose:

  offer  holding its prop out at you: the picture in the carousel
  cheer  arms in the air: shown once it has been picked
  icon   the same face with its arms down, cropped to a round icon

and returns what the icon's picture should show: ((x, y, z), height).
"""

import math
import random

import bpy
from clay import (
    Blob,
    ball,
    bead_eye,
    blush,
    clay,
    facing,
    glint,
    googly_eye,
    ink,
    lathe,
    laugh,
    metal,
    grin,
    new_object,
    oval,
    patch,
    ring,
    smile,
    spin,
    spot,
    srgb,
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


def toes(b, ankle, spread, length, r):
    """Adds three splayed toes to a foot."""
    for a in (-spread, 0, spread):
        tip = ankle + Vector((math.sin(a) * length, -math.cos(a) * length, -0.09))
        b.tube([ankle, tip], [r * 1.3, r], n=10)


def shoes(ankles, mat, sole=None):
    """Round toy shoes."""
    for a in ankles:
        b = Blob().ball(a + Vector((0, -0.12, -0.03)), (0.23, 0.34, 0.16)).ball(a + Vector((0, 0.04, 0.05)), 0.2)
        b.done(mat, voxel=0.02, smooth=6)
        if sole:
            ball(a + Vector((0, -0.12, -0.13)), (0.24, 0.355, 0.06), sole)


def pompom(at, r, mat, seed):
    """A fluffy ball."""
    b, rnd = Blob(), random.Random(seed)
    for _ in range(40):
        d = Vector([rnd.gauss(0, 1) for _ in range(3)]).normalized()
        b.ball(Vector(at) + d * r * 0.65, r * 0.36)
    b.done(mat, voxel=0.014, smooth=1)


# ── the cast ───────────────────────────────────────────────────────────────


def duck(pose):
    """Quackers: owns a swim ring, cannot swim."""
    yellow, orange = clay("#ffd02b"), clay("#ff8420", coat=0.4)

    def shape():
        b = Blob().ball((0, 0, 0.88), (0.74, 0.68, 0.6)).ball((0, 0.42, 0.95), (0.4, 0.5, 0.3), (0.6, 0, 0))
        return b.ball((0, 0, 1.3), (0.48, 0.46, 0.4)).ball((0, -0.04, 1.75), (0.63, 0.6, 0.58))

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.58, 1.2)
    for x, lean in ((-0.05, -0.16), (0.02, 0.02), (0.08, 0.2)):
        b.tube([(x, 0, 2.25), (x + lean * 0.4, 0, 2.45), (x + lean, -0.03, 2.56)], [0.075, 0.055, 0.03], n=14)
    b.done(yellow)
    feet = Blob()
    for ankle in legs(feet, pose, 0.3, 0.5, 0.09):
        toes(feet, ankle, 0.5, 0.4, 0.085)
        feet.ball(ankle + Vector((0, -0.2, -0.08)), (0.2, 0.2, 0.06))
    feet.done(orange, voxel=0.018)
    red, white = clay("#ff4d5e", rough=0.2, coat=0.7), clay("#fffaf2", rough=0.2, coat=0.7)
    ring((0, 0, 0.82), 0.74, 0.2, red, spin("x", 0.08), white)

    for s in (-1, 1):
        bead_eye(face, s * 0.25, 1.86, 0.115)
    blush(face, 0.42, 1.66, 0.11, "#ff9d3c")
    cheer = pose == "cheer"
    top = Blob().ball((0, -0.66, 1.7), (0.31, 0.27, 0.085), (0.12, 0, 0)).ball((0, -0.6, 1.74), (0.16, 0.2, 0.1))
    top.done(orange, voxel=0.016, smooth=5)
    low = Blob().ball((0, -0.6, 1.5 if cheer else 1.58), (0.24, 0.22, 0.06), (0.45 if cheer else 0.2, 0, 0))
    low.done(clay("#f06a10", coat=0.4), voxel=0.016, smooth=5)
    if cheer:
        ball((0, -0.62, 1.57), (0.15, 0.18, 0.05), clay("#ff7d8e"))
    if hand:
        kazoo(hand + Vector((0, -0.12, 0.1)), (0.9, -0.2, 0.45) if cheer else (0.9, -0.1, 0.4))
    return (0, 0, 1.82), 1.75


def frog(pose):
    """Sir Hops: knighted himself."""
    gold = metal("#ffc21f")

    def shape():
        b = Blob().ball((0, 0, 0.85), (0.66, 0.6, 0.55)).ball((0, 0, 1.15), (0.58, 0.52, 0.4))
        b.ball((0, -0.04, 1.5), (0.86, 0.66, 0.52))
        return b.ball((-0.46, -0.1, 1.96), 0.27).ball((0.46, -0.1, 1.96), 0.27)

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.56, 1.0, 0.13)
    for ankle in legs(b, pose, 0.34, 0.5, 0.15):
        toes(b, ankle, 0.55, 0.42, 0.09)
    b.done(clay("#5fcf3f"))
    patch(face, oval(0, 0.82, 0.42, 0.4), clay("#d9f5a0"), lift=0.004)

    look = {"offer": (0.1, 0.05), "cheer": (-0.15, 0.5), "icon": (0.25, -0.05)}[pose]
    for s in (-1, 1):
        googly_eye(face, s * 0.46, 2.0, 0.215, (-s * look[0], look[1]), out=0.05)
        at, normal = spot(face, s * 0.06, 1.7)
        ball(at, (0.018, 0.012, 0.026), clay("#3b8f26"), facing(normal))
    blush(face, 0.6, 1.5, 0.12, "#ff9a8a")
    if pose == "cheer":
        laugh(face, 0, 1.56, 0.42, 0.34)
    else:
        smile(face, 0, 1.52, 0.5, 0.17, 0.026, ink())
    if pose == "offer":
        patch(face, oval(0.14, 1.28, 0.1, 0.12), clay("#ff7d8e"), lift=0.02, thick=0.04)

    at, tilt = Vector((0.05, 0.02, 1.96)), spin("y", 0.16)
    lathe([(0.27, 0), (0.27, 0.15), (0.235, 0.15), (0.235, 0)], gold, at, tilt, soft=0.01)
    ring(at + tilt @ Vector((0, 0, 0.02)), 0.262, 0.032, gold, tilt)
    for i in range(6):
        a = i / 6 * math.tau + math.pi / 6
        p = Vector((0.253 * math.cos(a), 0.253 * math.sin(a), 0.13))
        lathe([(0.1, 0), (0, 0.21)], gold, at + tilt @ p, tilt, steps=24)
        ball(at + tilt @ (p + Vector((0, 0, 0.22))), 0.037, clay("#ff3b5c", rough=0.1, coat=1))
    if hand:
        lollipop(hand, (-0.1, 0, 1), 0.85)
    return (0, 0, 1.72), 1.75


def trunk_radius(z):
    """How wide the cactus is at a height: a capsule, round on top."""
    return 0.6 if z < 1.72 else 0.6 * math.sqrt(max(0, 1 - ((z - 1.72) / 0.58) ** 2))


def cactus(pose):
    """Hugo: just wants a hug."""
    green, rows, steps = clay("#22b584", rough=0.55), 60, 120
    verts, faces = [], []
    for i in range(rows + 1):
        z = 0.8 + 1.5 * i / rows
        for k in range(steps):
            a = k / steps * math.tau
            r = trunk_radius(z) * (1 + 0.055 * math.cos(a * 12))  # twelve ribs
            verts.append((r * math.cos(a), r * math.sin(a), z))
    for i in range(rows):
        for k in range(steps):
            j = (k + 1) % steps
            faces.append((i * steps + k, i * steps + j, (i + 1) * steps + j, (i + 1) * steps + k))
    mesh = bpy.data.meshes.new("trunk")
    mesh.from_pydata(verts, [], faces)
    new_object(mesh, green)

    # The face is drawn on a smooth copy, or it would ripple with the ribs.
    face = Blob().ball((0, 0, 1.68), 0.645).ball((0, 0, 1.3), 0.645).ball((0, 0, 1.0), 0.645).done()
    b = Blob()
    hand = arms(b, pose, 0.5, 1.25, 0.16)
    b.done(green)

    spike, rnd = clay("#fff7e0", rough=0.4), random.Random(2)
    for i in range(12):
        a = (i + 0.5) / 12 * math.tau
        for k in range(6):
            z = 0.98 + k * 0.235 + (0.1 if i % 2 else 0)
            r = trunk_radius(z) * 0.95
            p = Vector((r * math.cos(a), r * math.sin(a), z))
            on_face = p.y < -0.28 and 1.25 < z < 2.0 and abs(p.x) < 0.5
            if r < 0.15 or on_face:
                continue
            out = Vector((math.cos(a), math.sin(a), 0.1 + max(0, z - 1.72) * 1.6)).normalized()
            for _ in range(3):
                d = out + Vector([rnd.uniform(-1, 1) for _ in range(3)]) * 0.45
                lathe([(0.013, 0), (0, 0.13)], spike, p, upright(d.normalized()), steps=8)

    lathe([(0, 0.3), (0.5, 0.3), (0.64, 0.78), (0, 0.78)], clay("#e2703a", rough=0.75, coat=0), soft=0.03)
    rim = [(0.6, 0.74), (0.73, 0.74), (0.74, 0.94), (0.62, 0.94), (0.6, 0.86)]
    lathe(rim, clay("#ee8450", rough=0.75, coat=0), soft=0.03)
    b = Blob()
    ankles = legs(b, pose, 0.24, 0.42, 0.1)
    b.done(green, voxel=0.02)
    shoes(ankles, clay("#ffffff", rough=0.3, coat=0.4), clay("#ff5f7a"))

    for s in (-1, 1):
        bead_eye(face, s * 0.235, 1.72, 0.125)
    blush(face, 0.4, 1.52, 0.1, "#ff8fa0")
    if pose == "cheer":
        laugh(face, 0, 1.56, 0.17, 0.2)
    else:
        smile(face, 0, 1.53, 0.12, 0.07, 0.022, ink())

    petal, middle, lean = clay("#ff5fa2", sss=0.3), Vector((0.12, -0.06, 2.33)), spin("y", 0.3)
    for i in range(7):
        a = i / 7 * math.tau
        p = Vector((0.16 * math.cos(a), 0.16 * math.sin(a), 0.05))
        ball(middle + lean @ p, (0.15, 0.1, 0.05), petal, lean @ spin("z", a) @ spin("y", -0.5))
    ball(middle + lean @ Vector((0, 0, 0.07)), 0.085, clay("#ffd60a", rough=0.7))
    if hand:
        cheer = pose == "cheer"
        balloon(hand + Vector((0, 0, 0.05)), 0.62 if cheer else 0.78, -0.1 if cheer else -0.2)
    return (0, 0, 1.75), 1.75


def ghost(pose):
    """Boris: afraid of the dark."""

    def shape():
        b = Blob().ball((0, 0, 1.68), (0.68, 0.62, 0.64)).ball((0, 0, 1.2), (0.72, 0.64, 0.6))
        b.ball((0, 0, 0.85), (0.78, 0.68, 0.42))
        for i in range(9):
            a = i / 9 * math.tau + 0.2
            b.ball((0.64 * math.cos(a), 0.56 * math.sin(a), 0.56 + (0.06 if i % 2 else 0)), (0.21, 0.21, 0.25))
        return b

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.58, 1.25, 0.16)
    b.done(clay("#f4f1ff", rough=0.65, sss=0.35, coat=0))
    b = Blob()
    ankles = legs(b, pose, 0.27, 0.6, 0.085)
    b.done(clay("#3a3350"), voxel=0.02)
    shoes(ankles, clay("#ff4d6d", rough=0.3, coat=0.4), clay("#ffffff"))

    for s in (-1, 1):
        bead_eye(face, s * 0.25, 1.74, 0.135 if pose == "cheer" else 0.15, tall=1.35)
    blush(face, 0.46, 1.52, 0.11, "#ffb3c8")
    if pose == "cheer":
        laugh(face, 0, 1.52, 0.2, 0.24)
    else:
        patch(face, oval(0, 1.43, 0.07, 0.09), clay("#5a1526", rough=0.6, coat=0), lift=0.008)

    at, lean = Vector((-0.12, 0, 2.22)), spin("y", -0.22)
    stripes = [clay(c, rough=0.3, coat=0.4) for c in ("#8a5cff", "#ffd60a")]
    for k in range(6):
        low, high = k / 6, (k + 1) / 6
        lathe([(0.3 * (1 - low), 0.66 * low), (0.3 * (1 - high), 0.66 * high)], stripes[k % 2], at, lean)
    pompom(at + lean @ Vector((0, 0, 0.68)), 0.11, clay("#ff5fa2", rough=0.9), seed=1)
    if hand:
        cheer = pose == "cheer"
        microphone(hand + Vector((0, -0.1, 0.1)), (0.35, -0.2, 1) if cheer else (0.3, -0.25, 0.9), 0.95)
    return (0, 0, 2.02), 2.1


def toast(pose):
    """Crusty: tells everyone it is a croissant."""
    crust, crumb = clay("#b86a2b", rough=0.6, coat=0), clay("#ffdf9e", rough=0.75, coat=0, sss=0.3)

    def slice_of_bread(grow, y, deep):
        """A square with two round shoulders."""
        b = Blob()
        # Close together, or the slice comes out quilted.
        for i in range(11):
            for k in range(9):
                b.ball((-0.58 + i * 0.116, y, 0.68 + k * 0.105), (0.24 + grow, deep, 0.24 + grow))
        for x in (-0.5, -0.38, -0.25, -0.12, 0, 0.12, 0.25, 0.38, 0.5):
            b.ball((x, y, 1.78), (0.4 + grow, deep, 0.36 + grow))
        return b

    face = slice_of_bread(-0.06, -0.12, 0.17).done(crumb, voxel=0.024, smooth=14)
    slice_of_bread(0.03, 0, 0.2).done(crust, voxel=0.026, smooth=12)
    b = Blob()
    hand = arms(b, pose, 0.78, 1.22, 0.095)
    ankles = legs(b, pose, 0.32, 0.55, 0.095)
    b.done(crust, voxel=0.02)
    shoes(ankles, clay("#2c2a3d", rough=0.25, coat=0.6))

    cheer = pose == "cheer"
    googly_eye(face, -0.23, 1.56, 0.165, (0.2, 0.35) if cheer else (0.35, 0.1), out=0.15)
    googly_eye(face, 0.24, 1.6, 0.205, (-0.2, 0.3) if cheer else (-0.1, -0.15), out=0.15)
    blush(face, 0.5, 1.3, 0.11, "#ff9f7a")
    for s in (-1, 1):
        curl = []
        for x, z in ((0, 1.3), (0.13, 1.265), (0.27, 1.3), (0.35, 1.4), (0.3, 1.47)):
            at, normal = spot(face, s * x, z)
            curl.append(at + normal * 0.035)
        half = Blob().tube(curl, [0.058, 0.05, 0.036, 0.022, 0.018], n=30)
        half.done(clay("#3a2216"), voxel=0.012, smooth=2)
    if cheer:
        laugh(face, 0, 1.17, 0.19, 0.2)
    else:
        smile(face, 0.02, 1.13, 0.12, 0.05, 0.02, ink())

    at = Vector((-0.16, 0, 2.1))
    beret = Blob().ball(at + Vector((0, 0, 0.08)), (0.56, 0.44, 0.15), (0, -0.2, 0))
    beret.ball(at + Vector((-0.16, 0, 0.13)), (0.44, 0.4, 0.15), (0, -0.3, 0))
    beret.ball(at + Vector((-0.02, 0, 0.25)), 0.035).ball(at + Vector((-0.01, 0, 0.3)), 0.035)
    beret.done(clay("#e0263c", rough=0.85, coat=0), voxel=0.02)
    if hand:
        croissant(hand + Vector((0, -0.1, 0.16)), 0.75 if cheer else 1.0, 0.15)
    return (0, 0, 1.58), 1.85


def fur(body, root, tip):
    """Covers a body in tufts, dark at the skin and light at the ends."""
    m = bpy.data.materials.new("fur")
    m.use_nodes = True
    nodes, links = m.node_tree.nodes, m.node_tree.links
    info, ramp = nodes.new("ShaderNodeHairInfo"), nodes.new("ShaderNodeValToRGB")
    ramp.color_ramp.elements[0].color = srgb(root)
    ramp.color_ramp.elements[1].color = srgb(tip)
    links.new(info.outputs["Intercept"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], nodes["Principled BSDF"].inputs["Base Color"])
    nodes["Principled BSDF"].inputs["Roughness"].default_value = 0.7
    body.data.materials.append(m)

    body.modifiers.new("fur", "PARTICLE_SYSTEM")
    f = body.particle_systems[0].settings
    f.type, f.count, f.hair_length, f.hair_step = "HAIR", 5200, 0.13, 4
    f.material = len(body.data.materials)
    f.child_type, f.rendered_child_count = "INTERPOLATED", 26
    f.clump_factor, f.roughness_2, f.roughness_endpoint = 0.55, 0.02, 0.03
    f.object_align_factor = (0, 0, -0.045)  # it hangs a little
    f.root_radius, f.tip_radius, f.radius_scale = 1.0, 0.15, 0.011
    f.render_step, f.use_hair_bspline = 4, True


def monster(pose):
    """Blinky: ate the remote."""

    def shape():
        return Blob().ball((0, 0, 1.45), (0.74, 0.66, 0.72)).ball((0, 0, 0.95), (0.76, 0.68, 0.58))

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.62, 1.15, 0.15)
    # Standing a little high, to leave room for the fur under its feet.
    for ankle in legs(b, pose, 0.34, 0.5, 0.17, floor=0.1):
        b.ball(ankle + Vector((0, -0.12, -0.02)), (0.25, 0.32, 0.15))
    fur(b.done(clay("#8a4dff", rough=0.8, coat=0), voxel=0.03), "#6a2fe0", "#b78cff")

    look = {"offer": (0.05, -0.12), "cheer": (0, 0.2), "icon": (0.12, 0.05)}[pose]
    at, normal = spot(face, 0, 1.64)
    c, d = at + normal * 0.1, Vector((look[0], -1, look[1])).normalized()
    turn, white = facing(d), clay("#ffffff", rough=0.12, coat=0.9)
    ball(c, 0.36, white)
    ball(c + d * 0.285, (0.2, 0.09, 0.2), clay("#19c6b0", rough=0.1, coat=1), turn)
    ball(c + d * 0.335, (0.125, 0.055, 0.125), ink(), turn)
    ball(c + d * 0.38 + Vector((-0.06, 0, 0.07)), (0.045, 0.02, 0.045), glint(), turn)
    ball(c + d * 0.385 + Vector((0.055, 0, -0.06)), (0.02, 0.012, 0.02), glint(), turn)

    # Lifted well off the skin, so the mouth is not lost in the fur.
    wide, tall, z = (0.34, 0.3, 1.14) if pose == "cheer" else (0.3, 0.13, 1.1)
    patch(face, grin(0, z, wide, tall), clay("#4a1030", rough=0.6, coat=0), lift=0.1, thick=0.03)
    if pose == "cheer":
        patch(face, oval(0, z - 0.21, 0.17, 0.07), clay("#ff7d8e"), lift=0.12, thick=0.03)
    for s in (-1, 1):
        at, normal = spot(face, s * wide * 0.5, z)
        lathe([(0.055, 0), (0.05, 0.06), (0, 0.14)], white, at + normal * 0.125, upright((0, -0.15, -1)), steps=24)
        horn = Blob().tube([(s * 0.36, 0, 2.0), (s * 0.52, 0, 2.24), (s * 0.5, -0.02, 2.46)], [0.15, 0.1, 0.03])
        horn.done(clay("#ffe2a8", rough=0.4), voxel=0.016, smooth=4)
    if hand:
        donut(hand + (Vector((0, -0.2, 0.25)) if pose == "cheer" else Vector((0, -0.16, 0.2))), 0.95)
    return (0, 0, 1.58), 1.85


def cat(pose):
    """Beans: has seen the mug, has seen the edge of the table."""
    orange, cream, dark = clay("#ff9a3d"), clay("#fff0da"), clay("#e0701c")
    cheer = pose == "cheer"

    def shape():
        b = Blob().ball((0, 0, 0.8), (0.58, 0.52, 0.52)).ball((0, 0, 1.05), (0.46, 0.42, 0.4))
        return b.ball((0, -0.05, 1.68), (0.8, 0.64, 0.6))

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.48, 1.08, 0.14)
    for ankle in legs(b, pose, 0.28, 0.5, 0.16):
        b.ball(ankle + Vector((0, -0.12, -0.03)), (0.19, 0.26, 0.13))
    for s in (-1, 1):
        b.tube([(s * 0.5, 0, 2.0), (s * 0.62, -0.02, 2.22), (s * 0.66, -0.03, 2.4)], [0.23, 0.14, 0.045])
    b.tube([(0.3, 0.4, 0.6), (0.85, 0.55, 0.6), (1.12, 0.45, 1.05), (0.98, 0.4, 1.42)], [0.12, 0.12, 0.115, 0.1])
    b.done(orange)
    ball((0.97, 0.4, 1.46), 0.125, cream)

    patch(face, oval(0, 0.82, 0.3, 0.32), cream, lift=0.004)
    patch(face, oval(0, 1.47, 0.32, 0.2), cream, lift=0.004)
    for x, h in ((-0.15, 0.1), (0, 0.15), (0.15, 0.1)):
        patch(face, oval(x, 2.06, 0.038, h), dark, lift=0.004)
    for s in (-1, 1):
        ear = Blob().tube([(s * 0.53, -0.16, 2.06), (s * 0.61, -0.14, 2.2), (s * 0.645, -0.11, 2.3)], [0.11, 0.075, 0.03])
        ear.done(clay("#ff9fb0"), voxel=0.016, smooth=4)
        for z in (1.62, 1.5):
            patch(face, oval(s * 0.68, z, 0.07, 0.026, turn=-s * 0.15), dark, lift=0.004)
        bead_eye(face, s * 0.33, 1.72, 0.15, tall=1.05)
        if not cheer:
            # Half shut: it has seen you, and it does not care.
            at, normal = spot(face, s * 0.33, 1.8)
            ball(at + normal * 0.015, (0.185, 0.15, 0.105), orange, facing(normal) @ spin("y", s * 0.08))
        for dz in (0.05, -0.02, -0.09):
            at, _ = spot(face, s * 0.42, 1.48 + dz * 0.7)
            whisker = [at, at + Vector((s * 0.22, -0.14, dz * 0.6)), at + Vector((s * 0.46, -0.16, dz * 1.8))]
            wire(whisker, 0.009, clay("#fffaf0"))
    at, normal = spot(face, 0, 1.58)
    ball(at + normal * 0.01, (0.06, 0.035, 0.042), clay("#ff6f86", rough=0.3, coat=0.5), facing(normal))
    blush(face, 0.55, 1.5, 0.09, "#ff7f6b")
    if cheer:
        laugh(face, 0, 1.49, 0.15, 0.2)
    else:
        for s in (-1, 1):
            smile(face, s * 0.075, 1.5, 0.075, 0.045, 0.017, ink())
    if hand and cheer:
        mug(hand + Vector((0, -0.05, 0.1)), 0.9, spin("y", -0.7))
    elif hand:
        mug(hand + Vector((0.02, -0.08, 0.02)), 0.95, spin("y", -0.38) @ spin("x", 0.2))
    return (0, 0, 1.75), 1.8


def penguin(pose):
    """Waddles: always cold, always eating ice cream."""
    white, orange = clay("#ffffff", sss=0.25), clay("#ff9a1f", coat=0.4)

    def shape():
        b = Blob().ball((0, 0, 0.9), (0.76, 0.68, 0.66)).ball((0, 0, 1.3), (0.64, 0.58, 0.5))
        return b.ball((0, -0.02, 1.72), (0.64, 0.58, 0.54))

    face, b = shape().done(), shape()
    hand = arms(b, pose, 0.6, 1.2, 0.14)
    b.done(clay("#2f5fd0"))
    # The white front is a bib and two eye patches that run together.
    patch(face, oval(0, 0.86, 0.5, 0.46), white, lift=0.004)
    # Each lies a hair above the last, or they flicker where they overlap.
    patch(face, oval(0, 1.56, 0.3, 0.2), white, lift=0.004)
    for s in (-1, 1):
        patch(face, oval(s * 0.21, 1.74, 0.24, 0.27), white, lift=0.008 + s * 0.002)
    feet = Blob()
    for ankle in legs(feet, pose, 0.3, 0.4, 0.1):
        toes(feet, ankle, 0.45, 0.36, 0.085)
    feet.done(orange, voxel=0.02)

    for s in (-1, 1):
        bead_eye(face, s * 0.21, 1.76, 0.11)
    blush(face, 0.35, 1.56, 0.095, "#ffa0b0", lift=0.022)
    cheer = pose == "cheer"
    Blob().ball((0, -0.64, 1.62), (0.14, 0.17, 0.06)).done(orange, voxel=0.014, smooth=5)
    low = Blob().ball((0, -0.61, 1.49 if cheer else 1.56), (0.11, 0.13, 0.045), (0.5 if cheer else 0.1, 0, 0))
    low.done(clay("#f07d10", coat=0.4), voxel=0.014, smooth=5)

    knit, trim = clay("#ff4d5e", rough=0.95, coat=0), clay("#fff4e0", rough=0.95, coat=0)
    ring((0, -0.02, 1.3), 0.56, 0.135, knit, spin("x", 0.06), trim)
    Blob().tube([(0.34, -0.56, 1.28), (0.42, -0.74, 1.05), (0.4, -0.78, 0.82)], [0.12, 0.13, 0.135]).done(knit, voxel=0.02)
    Blob().ball((0, 0.02, 2.06), (0.6, 0.56, 0.36)).done(knit, voxel=0.02)
    ring((0, 0, 1.98), 0.555, 0.105, trim, spin("x", 0.1))
    pompom((0, 0.04, 2.5), 0.17, trim, seed=3)
    if hand:
        ice_cream(hand + Vector((0, -0.14, 0.22)), 0.85 if cheer else 0.9)
    return (0, 0, 1.85), 1.85


CAST = {f.__name__: f for f in (duck, frog, cactus, ghost, toast, monster, cat, penguin)}
