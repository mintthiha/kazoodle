"""A small clay-modelling kit on top of Blender, used by render.py.

A character is about 2.5 units tall, stands on z = 0 and faces -Y, where the
camera is. The viewer's left is -X.
"""

import math

import bpy  # first: it is what makes bmesh and mathutils importable
import bmesh
from mathutils import Matrix, Quaternion, Vector


def reset():
    """Empties the scene, so every picture starts from nothing."""
    bpy.ops.wm.read_factory_settings(use_empty=True)


# ── materials ──────────────────────────────────────────────────────────────


def srgb(hex_colour):
    """A "#rrggbb" colour in the linear form that Blender wants."""
    h = hex_colour.lstrip("#")
    out = []
    for i in (0, 2, 4):
        c = int(h[i : i + 2], 16) / 255
        out.append(c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4)
    return (*out, 1.0)


def clay(colour, rough=0.5, sss=0.12, coat=0.15, metal=0.0, glow=0.0):
    """Soft vinyl-toy material: a little light passes through it."""
    m = bpy.data.materials.new(colour)
    m.use_nodes = True
    b = m.node_tree.nodes["Principled BSDF"]
    b.inputs["Base Color"].default_value = srgb(colour)
    b.inputs["Roughness"].default_value = rough
    b.inputs["Metallic"].default_value = metal
    b.inputs["Subsurface Weight"].default_value = sss
    b.inputs["Subsurface Radius"].default_value = (0.6, 0.35, 0.25)
    b.inputs["Subsurface Scale"].default_value = 0.25
    b.inputs["Coat Weight"].default_value = coat
    b.inputs["Coat Roughness"].default_value = 0.25
    if glow:
        b.inputs["Emission Color"].default_value = srgb(colour)
        b.inputs["Emission Strength"].default_value = glow
    return m


def metal(colour):
    """Polished gold, silver or brass."""
    return clay(colour, rough=0.24, sss=0, coat=0, metal=0.9)


# ── shapes ─────────────────────────────────────────────────────────────────


def through(points, n):
    """n points along a smooth curve through the given ones (Catmull-Rom)."""
    p = [Vector(q) for q in points]
    p = [p[0] * 2 - p[1], *p, p[-1] * 2 - p[-2]]
    out = []
    for i in range(n):
        t = i / (n - 1) * (len(p) - 3)
        k = min(int(t), len(p) - 4)
        t -= k
        a, b, c, d = p[k : k + 4]
        out.append(
            0.5 * ((2 * b) + (c - a) * t + (2 * a - 5 * b + 4 * c - d) * t * t + (3 * b - a - 3 * c + d) * t**3)
        )
    return out


def facing(direction):
    """The turn that points an object's front (-Y) along a direction."""
    return Vector((0, -1, 0)).rotation_difference(Vector(direction))


def upright(direction):
    """The turn that stands an object up (+Z) along a direction."""
    return Vector((0, 0, 1)).rotation_difference(Vector(direction))


def spin(axis, angle):
    """A turn about the x, y or z axis, in radians."""
    return Quaternion({"x": (1, 0, 0), "y": (0, 1, 0), "z": (0, 0, 1)}[axis], angle)


def new_object(mesh, *mats):
    """Puts a mesh in the scene, smooth, with the given materials."""
    o = bpy.data.objects.new(mesh.name, mesh)
    bpy.context.scene.collection.objects.link(o)
    for m in mats:
        mesh.materials.append(m)
    for f in mesh.polygons:
        f.use_smooth = True
    return o


def placed(o, at, turn=None):
    """Moves and turns an object, and returns it."""
    o.rotation_mode = "QUATERNION"
    o.rotation_quaternion = turn or Quaternion()
    o.location = at
    return o


class Blob:
    """Balls pressed together into one seamless lump, the way clay is."""

    def __init__(self):
        self.bm = bmesh.new()

    def ball(self, at, size, turn=(0, 0, 0)):
        """Adds a ball, or an egg when size is (x, y, z)."""
        s = (size, size, size) if isinstance(size, (int, float)) else size
        rot = Matrix.Rotation(turn[2], 4, "Z") @ Matrix.Rotation(turn[1], 4, "Y") @ Matrix.Rotation(turn[0], 4, "X")
        m = Matrix.Translation(at) @ rot @ Matrix.Diagonal((*s, 1))
        bmesh.ops.create_icosphere(self.bm, subdivisions=4, radius=1, matrix=m)
        return self

    def tube(self, points, radii, n=26):
        """Adds a limb along a curve, its thickness going through radii."""
        for i, p in enumerate(through(points, n)):
            t = i / (n - 1) * (len(radii) - 1)
            k = min(int(t), len(radii) - 2)
            self.ball(p, radii[k] + (radii[k + 1] - radii[k]) * (t - k))
        return self

    def done(self, mat=None, voxel=0.028, smooth=10):
        """Fuses everything and returns the object. Without a material it is only
        a shape to measure against (see spot), and is left out of the picture."""
        mesh = bpy.data.meshes.new("blob")
        self.bm.to_mesh(mesh)
        self.bm.free()
        raw = new_object(mesh)
        fuse = raw.modifiers.new("fuse", "REMESH")
        fuse.mode, fuse.voxel_size, fuse.use_smooth_shade = "VOXEL", voxel, True
        soften = raw.modifiers.new("soften", "SMOOTH")
        soften.factor, soften.iterations = 0.5, smooth

        bpy.context.view_layer.update()
        fused = raw.evaluated_get(bpy.context.evaluated_depsgraph_get())
        mesh = bpy.data.meshes.new_from_object(fused)
        bpy.data.objects.remove(raw)
        o = new_object(mesh, *([mat] if mat else []))
        o.hide_render = mat is None
        bpy.context.view_layer.update()
        return o


def ball(at, size, mat, turn=None):
    """A single ball or egg."""
    bm = bmesh.new()
    bmesh.ops.create_uvsphere(bm, u_segments=48, v_segments=32, radius=1)
    mesh = bpy.data.meshes.new("ball")
    bm.to_mesh(mesh)
    bm.free()
    o = placed(new_object(mesh, mat), at, turn)
    o.scale = (size, size, size) if isinstance(size, (int, float)) else size
    return o


def wire(points, r, mat, n=40):
    """A round line through points: mouths, strings, whiskers."""
    pts = through(points, n) if len(points) > 2 else [Vector(p) for p in points]
    c = bpy.data.curves.new("wire", "CURVE")
    c.dimensions, c.bevel_depth, c.bevel_resolution = "3D", r, 6
    s = c.splines.new("POLY")
    s.points.add(len(pts) - 1)
    for q, p in zip(s.points, pts):
        q.co = (*p, 1)
    c.materials.append(mat)
    o = bpy.data.objects.new("wire", c)
    bpy.context.scene.collection.objects.link(o)
    for end in (pts[0], pts[-1]):
        ball(end, r, mat)
    return o


def lathe(profile, mat, at=(0, 0, 0), turn=None, steps=64, soft=0.0):
    """Spins an outline of (radius, height) pairs round an upright axis."""
    bm = bmesh.new()
    rings = []
    for r, z in profile:
        n = 1 if r < 1e-5 else steps
        turns = (i / steps * math.tau for i in range(n))
        rings.append([bm.verts.new((r * math.cos(a), r * math.sin(a), z)) for a in turns])
    for a, b in zip(rings, rings[1:]):
        if len(a) == len(b) == 1:
            continue
        for i in range(steps):
            j = (i + 1) % steps
            near = [a[i], a[j]] if len(a) > 1 else a
            far = [b[j], b[i]] if len(b) > 1 else b
            bm.faces.new([*near, *far])
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    mesh = bpy.data.meshes.new("lathe")
    bm.to_mesh(mesh)
    bm.free()
    o = placed(new_object(mesh, mat), at, turn)
    if soft:
        m = o.modifiers.new("soft", "BEVEL")
        m.width, m.segments, m.limit_method, m.angle_limit = soft, 4, "ANGLE", 0.6
    return o


def ring(at, big, small, mat, turn=None, stripes=None):
    """A lying torus. stripes is a second material for every other eighth."""
    n, m = 96, 32
    bm = bmesh.new()
    v = []
    for p in (i / n * math.tau for i in range(n)):
        row = []
        for q in (k / m * math.tau for k in range(m)):
            r = big + small * math.cos(q)
            row.append(bm.verts.new((r * math.cos(p), r * math.sin(p), small * math.sin(q))))
        v.append(row)
    for i in range(n):
        for k in range(m):
            a, b = v[i], v[(i + 1) % n]
            f = bm.faces.new((a[k], b[k], b[(k + 1) % m], a[(k + 1) % m]))
            f.material_index = 1 if stripes and (i * 8 // n) % 2 else 0
    mesh = bpy.data.meshes.new("ring")
    bm.to_mesh(mesh)
    bm.free()
    return placed(new_object(mesh, mat, *([stripes] if stripes else [])), at, turn)


# ── drawing on a surface ───────────────────────────────────────────────────


def spot(body, x, z):
    """Where a line from the camera's side meets the body, and which way the
    surface faces there."""
    hit, at, normal, _ = body.ray_cast(Vector((x, -20, z)), Vector((0, 1, 0)))
    if not hit:
        raise ValueError(f"the body has no surface at x={x:.2f} z={z:.2f}")
    return at, normal


def patch(body, outline, mat, lift=0.012, thick=0.02, rings=14):
    """A flat shape laid on the body's front, following its curve. outline is a
    list of (x, z) points, all visible from their middle."""
    cx = sum(p[0] for p in outline) / len(outline)
    cz = sum(p[1] for p in outline) / len(outline)
    bm = bmesh.new()

    def put(x, z):
        at, normal = spot(body, x, z)
        return bm.verts.new(at + normal * lift)

    middle, inner = put(cx, cz), None
    for k in range(1, rings + 1):
        t = k / rings
        row = [put(cx + (x - cx) * t, cz + (z - cz) * t) for x, z in outline]
        for i in range(len(row)):
            j = (i + 1) % len(row)
            bm.faces.new((inner[i], row[i], row[j], inner[j]) if inner else (middle, row[i], row[j]))
        inner = row
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    mesh = bpy.data.meshes.new("patch")
    bm.to_mesh(mesh)
    bm.free()
    o = new_object(mesh, mat)
    m = o.modifiers.new("thick", "SOLIDIFY")
    m.thickness, m.offset = thick, 0
    return o


def oval(cx, cz, rx, rz, turn=0.0, n=48):
    """An oval outline for patch."""
    c, s = math.cos(turn), math.sin(turn)
    pts = [(rx * math.cos(i / n * math.tau), rz * math.sin(i / n * math.tau)) for i in range(n)]
    return [(cx + x * c - z * s, cz + x * s + z * c) for x, z in pts]


def grin(cx, cz, w, h, n=40):
    """An open smile for patch: nearly straight on top, round below."""
    top = [(cx + w * (1 - 2 * i / n), cz - 0.1 * h * (1 - (1 - 2 * i / n) ** 2)) for i in range(n)]
    low = [(cx - w * math.cos(i / n * math.pi), cz - h * math.sin(i / n * math.pi) ** 0.8) for i in range(n)]
    return top + low


def smile(body, cx, cz, w, sag, r, mat):
    """A line mouth. A negative sag is a frown."""
    pts = []
    for i in range(15):
        t = i / 7 - 1
        at, normal = spot(body, cx + w * t, cz - sag * (1 - t * t))
        pts.append(at + normal * r * 0.4)
    return wire(pts, r, mat)


def laugh(body, cx, cz, w, h):
    """A wide open mouth with a tongue in it."""
    patch(body, grin(cx, cz, w, h), clay("#5a1526", rough=0.6, coat=0), lift=0.01)
    patch(body, oval(cx, cz - h * 0.72, w * 0.52, h * 0.24), clay("#ff7d8e"), lift=0.022, thick=0.03)


def blush(body, x, z, r, colour, lift=0.006):
    """Two rosy cheeks."""
    m = clay(colour, rough=0.8, coat=0)
    for side in (-1, 1):
        patch(body, oval(side * x, z, r, r * 0.68), m, lift=lift, thick=0.008)


def ink():
    """The glossy black of an eye."""
    return clay("#17131c", rough=0.08, coat=1, sss=0)


def glint():
    """The light in an eye."""
    return clay("#ffffff", glow=0.6)


def bead_eye(body, x, z, r, tall=1.18):
    """A glossy black eye with two lights in it."""
    at, normal = spot(body, x, z)
    turn = facing(normal)
    ball(at + normal * r * 0.12, (r, r * 0.55, r * tall), ink(), turn)
    front = at + normal * r * 0.6
    ball(front + Vector((-r * 0.32, 0, r * 0.45)), (r * 0.3, r * 0.16, r * 0.34), glint(), turn)
    ball(front + Vector((r * 0.3, 0, -r * 0.32)), (r * 0.14, r * 0.1, r * 0.14), glint(), turn)


def googly_eye(body, x, z, r, look=(0.0, 0.0), out=0.35):
    """A round white eye, its pupil pointing somewhere of its own choosing."""
    at, normal = spot(body, x, z)
    c = at + normal * r * out
    d = Vector((look[0], -1, look[1])).normalized()
    turn = facing(d)
    ball(c, r, clay("#ffffff", rough=0.15, coat=0.8))
    p = c + d * r * 0.86
    ball(p, (r * 0.52, r * 0.2, r * 0.52), ink(), turn)
    ball(p + d * r * 0.17 + Vector((-r * 0.17, 0, r * 0.18)), (r * 0.14, r * 0.07, r * 0.14), glint(), turn)


# ── the studio ─────────────────────────────────────────────────────────────


def light(at, size, power, colour="#ffffff"):
    """A soft lamp pointed at the character."""
    d = bpy.data.lights.new("light", "AREA")
    d.shape, d.size, d.energy, d.color = "DISK", size, power, srgb(colour)[:3]
    o = bpy.data.objects.new("light", d)
    placed(o, at, (Vector((0, 0, 1.2)) - Vector(at)).to_track_quat("-Z", "Y"))
    bpy.context.scene.collection.objects.link(o)


def shoot(path, size, aim, height, samples):
    """Renders a picture `height` units tall, centred on aim, with nothing behind
    the character."""
    scene = bpy.context.scene
    light((-3.6, -4.2, 5.2), 3.5, 430, "#fff1e0")
    light((4.2, -3.6, 2.6), 4.0, 150, "#dfe8ff")
    light((2.6, 3.8, 4.2), 2.5, 480)
    light((-3.4, 3.4, 2.4), 2.5, 260)
    world = bpy.data.worlds.new("world")
    world.use_nodes = True
    sky = world.node_tree.nodes["Background"]
    sky.inputs[0].default_value, sky.inputs[1].default_value = srgb("#e9ecf5"), 0.55
    scene.world = world

    # Close enough that a hand held out really does come towards you.
    at, aim = Vector((aim[0], -6.2, 1.5)), Vector(aim)
    cam = bpy.data.cameras.new("camera")
    cam.sensor_fit, cam.sensor_height = "VERTICAL", 24
    cam.lens = 24 * (aim - at).length / height
    o = placed(bpy.data.objects.new("camera", cam), at, (aim - at).to_track_quat("-Z", "Y"))
    scene.collection.objects.link(o)
    scene.camera = o

    prefs = bpy.context.preferences.addons["cycles"].preferences
    scene.render.engine = "CYCLES"
    for kind in ("OPTIX", "CUDA", "METAL", "HIP"):
        try:
            prefs.compute_device_type = kind
        except TypeError:
            continue  # this Blender was not built for that kind of card
        prefs.get_devices()
        if any(d.type == kind for d in prefs.devices):
            for d in prefs.devices:
                d.use = d.type == kind
            scene.cycles.device = "GPU"
            break
    scene.cycles.samples = samples
    scene.cycles.use_denoising = True

    scene.render.film_transparent = True
    # AgX, the default, greys bright colours. This one keeps a toy's colours.
    scene.view_settings.view_transform = "Khronos PBR Neutral"
    scene.render.resolution_x, scene.render.resolution_y = size
    scene.render.image_settings.file_format = "PNG"
    scene.render.image_settings.color_mode = "RGBA"
    scene.render.filepath = path
    bpy.ops.render.render(write_still=True)
