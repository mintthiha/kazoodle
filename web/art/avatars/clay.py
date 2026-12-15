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


def clay(colour, rough=0.75, sss=0.12, coat=0.0, metal=0.0, glow=0.0):
    """Dull, soft clay: a little light passes through it. Only eyes should shine.
    A whole cast of glossy plastic looks like stock art."""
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
    """Gold, silver or brass that has been played with."""
    return clay(colour, rough=0.6, sss=0, metal=0.35)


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


def mouth(body, outline, lift, colour="#4a1030"):
    """An open mouth. lift has to clear the fur, or the mouth is lost in it."""
    return patch(body, outline, clay(colour, rough=0.6), lift=lift, thick=0.03)


def tongue(body, cx, cz, rx, rz, lift, turn=0.0):
    """A tongue, in a mouth or hanging out of it."""
    return patch(body, oval(cx, cz, rx, rz, turn), clay("#ff7d8e", rough=0.6), lift=lift, thick=0.05)


def fang(body, x, z, lift, s=1.0):
    """A pointed tooth, hanging from z."""
    at, normal = spot(body, x, z)
    outline = [(0.055 * s, 0), (0.05 * s, 0.06 * s), (0, 0.14 * s)]
    return lathe(outline, tooth_white(), at + normal * lift, upright((0, -0.15, -1)), steps=24)


def buck_tooth(body, x, z, lift, w=0.06, h=0.13, lean=0.0):
    """A big square tooth, hanging from z."""
    at, normal = spot(body, x, z)
    b = Blob()
    for i in range(7):
        for k in range(7):
            b.ball(((i / 3 - 1) * w * 0.6, 0, -k / 6 * h), (w * 0.4, 0.028, w * 0.4))
    return placed(b.done(tooth_white(), voxel=0.008, smooth=6), at + normal * lift, spin("y", lean))


def tooth_white():
    """Teeth that have seen a lot of sweets."""
    return clay("#fffdf2", rough=0.35)


# ── fur ────────────────────────────────────────────────────────────────────


def fur(body, colour, length=0.13, count=5200, trim=None, hang=0.6, thick=0.011):
    """Covers a body in tufts, dark at the skin and light at the ends, and returns
    it.

    colour is "#rrggbb", or a function from a point on the body and the way the
    surface faces there to one, for bellies and stripes. trim is a function from a
    point to how much of the length to leave there, from 0 to 1. hang is how hard it
    is combed down, below 1."""
    mesh = body.data
    paint = colour if callable(colour) else lambda p, n: colour
    coat = mesh.color_attributes.new("coat", "BYTE_COLOR", "CORNER")
    mixed = {}
    shade = []
    for v in mesh.vertices:
        c = paint(v.co, v.normal)
        if c not in mixed:
            mixed[c] = srgb(c)
        shade.append(mixed[c])
    for loop in mesh.loops:
        coat.data[loop.index].color = shade[loop.vertex_index]

    m = bpy.data.materials.new("fur")
    m.use_nodes = True
    nodes, links = m.node_tree.nodes, m.node_tree.links
    dye, deep, mix = nodes.new("ShaderNodeAttribute"), nodes.new("ShaderNodeGamma"), nodes.new("ShaderNodeMixRGB")
    info = nodes.new("ShaderNodeHairInfo")
    dye.attribute_name = "coat"
    # A power darkens a colour without greying it, so yellow goes to amber.
    deep.inputs["Gamma"].default_value = 1.2
    links.new(dye.outputs["Color"], deep.inputs["Color"])
    links.new(info.outputs["Intercept"], mix.inputs["Fac"])
    links.new(deep.outputs["Color"], mix.inputs["Color1"])
    links.new(dye.outputs["Color"], mix.inputs["Color2"])
    skin = nodes["Principled BSDF"]
    links.new(mix.outputs["Color"], skin.inputs["Base Color"])
    skin.inputs["Roughness"].default_value = 0.8
    skin.inputs["Specular IOR Level"].default_value = 0.25
    # Tufts shade each other, which turns pale fur grey. A little light of its own
    # keeps it clean.
    links.new(dye.outputs["Color"], skin.inputs["Emission Color"])
    skin.inputs["Emission Strength"].default_value = 0.16
    mesh.materials.clear()
    mesh.materials.append(m)
    body.hide_render = False  # it came without a material, so it was only a shape

    body.modifiers.new("fur", "PARTICLE_SYSTEM")
    if trim:
        group = body.vertex_groups.new(name="trim")
        for v in mesh.vertices:
            group.add([v.index], max(0.0, min(1.0, trim(v.co))), "REPLACE")
        body.particle_systems[0].vertex_group_length = "trim"
    f = body.particle_systems[0].settings
    f.type, f.count, f.hair_length, f.hair_step = "HAIR", count, length, 4
    f.material = 1
    f.child_type, f.rendered_child_count = "INTERPOLATED", 26
    f.clump_factor, f.roughness_2, f.roughness_endpoint = 0.55, 0.02, 0.03
    # Blender keeps a quarter of the length as the push away from the skin. The pull
    # down has to stay below that, or the fur lies flat on top of the head and looks
    # like a bald patch.
    f.object_align_factor = (0, 0, -hang * length / 4)
    f.root_radius, f.tip_radius, f.radius_scale = 1.0, 0.15, thick
    f.render_step, f.use_hair_bspline = 4, True
    return body


def parting(x, z, w, h):
    """A trim for fur that keeps it out of a mouth: short inside an oval on the
    front, full length outside it."""

    def left(p):
        inside = p.y < 0 and ((p.x - x) / w) ** 2 + ((p.z - z) / h) ** 2 < 1
        return 0.3 if inside else 1

    return left


def felt(body, colour):
    """The short fuzz of hats and scarves."""
    return fur(body, colour, length=0.035, count=5200, hang=0, thick=0.008)


# ── eyes ───────────────────────────────────────────────────────────────────


def ink():
    """The wet black of a pupil."""
    return clay("#17131c", rough=0.08, coat=1, sss=0)


def glint():
    """The light in an eye."""
    return clay("#ffffff", glow=0.6)


def eye(body, x, z, r, iris, look=(0.0, 0.0), out=0.28, pupil=1.0, lid=None, shut=0.4, lean=0.0):
    """A big round eye, looking somewhere of its own choosing.

    pupil below 1 is a fright. lid is the colour of an eyelid, shut how far down it
    is from 0 to 1, and lean tips it, in radians."""
    at, normal = spot(body, x, z)
    c, d = at + normal * r * out, Vector((look[0], -1, look[1])).normalized()
    turn = facing(d)
    ball(c, r, clay("#ffffff", rough=0.12, coat=0.9))
    ball(c + d * r * 0.79, (r * 0.555 * pupil, r * 0.25, r * 0.555 * pupil), clay(iris, rough=0.1, coat=1), turn)
    ball(c + d * r * 0.93, (r * 0.347 * pupil, r * 0.153, r * 0.347 * pupil), ink(), turn)
    side, up = turn @ Vector((1, 0, 0)), turn @ Vector((0, 0, 1))
    high = 0.0 if lid else 0.19  # a light above the lid would shine through it
    ball(c + d * r * 1.04 + (up * high - side * 0.17) * r * pupil, (r * 0.125 * pupil, r * 0.055, r * 0.125 * pupil), glint(), turn)
    ball(c + d * r * 1.06 + (side * 0.15 - up * 0.17) * r * pupil, (r * 0.055 * pupil, r * 0.033, r * 0.055 * pupil), glint(), turn)
    if lid:
        # A cap over the eye, big enough to cover the glints, and tipped forward.
        big, cap = r * 1.15, []
        for i in range(13):
            a = i / 12 * math.pi / 2
            cap.append((big * math.sin(a), big * math.cos(a)))
        cap += [(r * 1.0, 0), (0, 0)]
        tip = spin("y", lean) @ spin("x", (shut - 0.5) * 1.6 + 0.12)
        lathe(cap, clay(lid, rough=0.9), c, tip, soft=0.012)
    return c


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
