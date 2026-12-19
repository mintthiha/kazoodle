// The drawing kit: a pen, a few shapes, eyes and mouths. Everything returns SVG
// text, in a 1000 × 1000 square with the floor at y = 925.
//
// What keeps the cast looking drawn rather than generated:
//   - one ink colour and one line weight for everything, like a felt pen
//   - flat colour with a single hard shadow, no gradients and no shine
//   - shapes are a little off: no circle is round, no two eyes match
//   - the whole drawing is wobbled once by a noise filter, so lines waver

export const INK = "#2a1f24";
export const LINE = 13;
export const PAPER = "#fffaf0";
export const MOUTH = "#5b1f2b";
export const TONGUE = "#ff7d8c";

const r1 = (n) => Math.round(n * 10) / 10;
const pt = ([x, y]) => `${r1(x)} ${r1(y)}`;

/** A random number generator that gives the same numbers for the same seed, so a
 * drawing comes out the same every time it is made. */
export function seeded(seed) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

/** Mixes two #rrggbb colours: 0 is all a, 1 is all b. */
export function mix(a, b, k) {
  const ch = (h, i) => parseInt(h.slice(1 + i * 2, 3 + i * 2), 16);
  const out = [0, 1, 2].map((i) =>
    Math.round(ch(a, i) * (1 - k) + ch(b, i) * k),
  );
  return "#" + out.map((v) => v.toString(16).padStart(2, "0")).join("");
}

/** A smooth closed curve through the points. */
export function closed(pts) {
  const n = pts.length;
  let d = `M${pt(pts[0])}`;
  for (let i = 0; i < n; i++) {
    const [p0, p1, p2, p3] = [
      pts[(i - 1 + n) % n],
      pts[i],
      pts[(i + 1) % n],
      pts[(i + 2) % n],
    ];
    const c1 = [p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6];
    const c2 = [p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6];
    d += `C${pt(c1)} ${pt(c2)} ${pt(p2)}`;
  }
  return d + "Z";
}

/** A smooth open curve through the points. */
export function open(pts) {
  const n = pts.length;
  let d = `M${pt(pts[0])}`;
  for (let i = 0; i < n - 1; i++) {
    const p0 = pts[Math.max(i - 1, 0)];
    const [p1, p2] = [pts[i], pts[i + 1]];
    const p3 = pts[Math.min(i + 2, n - 1)];
    const c1 = [p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6];
    const c2 = [p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6];
    d += `C${pt(c1)} ${pt(c2)} ${pt(p2)}`;
  }
  return d;
}

/** Points round a lumpy oval. `p` above 2 squares it off, `taper` above 0 makes it
 * wider at the bottom, `lump` is how far each point may stray. */
export function blobPts({
  cx,
  cy,
  rx,
  ry,
  n = 16,
  p = 2,
  taper = 0,
  lump = 0.025,
  rand = Math.random,
  spin = 0,
}) {
  const pts = [];
  for (let i = 0; i < n; i++) {
    const t = spin + (i / n) * Math.PI * 2;
    const c = Math.cos(t);
    const s = Math.sin(t);
    const e = 2 / p;
    const x = Math.sign(c) * Math.abs(c) ** e;
    const y = Math.sign(s) * Math.abs(s) ** e;
    const k = 1 + (rand() * 2 - 1) * lump;
    pts.push([cx + x * rx * k * (1 + taper * y), cy + y * ry * k]);
  }
  return pts;
}

export const blob = (o) => closed(blobPts(o));

let ids = 0;
let prefix = "";
/** Starts a new picture. Its ids all begin with `name`, because the login page puts
 * several pictures into one page, where two clip paths called "c1" would clash. */
export function resetIds(name = "") {
  ids = 0;
  prefix = name;
}

/** An id unique to the picture being drawn. */
export function uid(name = "c") {
  return `${prefix}${name}${++ids}`;
}

/** A filled, outlined shape with one hard shadow on its lower right, as if lit from
 * the top left. `shade: false` leaves it flat. */
export function shape(
  d,
  fill,
  {
    shade = true,
    stroke = true,
    dark = 0.2,
    off = [-20, -24],
    line = LINE,
    rule,
  } = {},
) {
  // `rule: "evenodd"` lets an inner outline cut a hole, as in a ring or a donut.
  const fr = rule ? ` fill-rule="${rule}"` : "";
  let out = "";
  if (shade) {
    const id = uid();
    out += `<clipPath id="${id}"><path d="${d}"${rule ? ` clip-rule="${rule}"` : ""}/></clipPath>`;
    out += `<g clip-path="url(#${id})"><path d="${d}" fill="${mix(fill, INK, dark)}"${fr}/>`;
    out += `<path d="${d}" fill="${fill}"${fr} transform="translate(${off[0]} ${off[1]})"/></g>`;
  } else {
    out += `<path d="${d}" fill="${fill}"${fr}/>`;
  }
  if (stroke)
    out += `<path d="${d}" fill="none" stroke="${INK}" stroke-width="${line}" stroke-linejoin="round"/>`;
  return out;
}

/** Things drawn inside a shape, cut off at its edge: stripes, spots, a belly. */
export function inside(d, body) {
  const id = uid();
  return `<clipPath id="${id}"><path d="${d}"/></clipPath><g clip-path="url(#${id})">${body}</g>`;
}

/** A plain pen line. */
export function line(d, w = LINE, colour = INK) {
  return `<path d="${d}" fill="none" stroke="${colour}" stroke-width="${w}" stroke-linecap="round" stroke-linejoin="round"/>`;
}

/** A rubber-hose limb: a fat outlined stroke along any path. */
export function noodle(d, fill, w) {
  return line(d, w + LINE * 2) + line(d, w, fill);
}

export function circle(cx, cy, r, fill, opts) {
  return shape(blob({ cx, cy, rx: r, ry: r, n: 10, lump: 0.015 }), fill, opts);
}

export function dot(cx, cy, r, colour = INK) {
  return `<ellipse cx="${r1(cx)}" cy="${r1(cy)}" rx="${r1(r)}" ry="${r1(r * 1.08)}" fill="${colour}"/>`;
}

/** An eye. `look` is where the pupil sits, from -1 to 1 each way. `lid` is how far
 * a lid of `skin` comes down over it, from 0 to 1. */
export function eye(
  cx,
  cy,
  r,
  { look = [0, 0], pupil = 0.36, lid = 0, skin = PAPER, ry = r * 1.08 } = {},
) {
  const d = blob({ cx, cy, rx: r, ry, n: 12, lump: 0.02 });
  let out = shape(d, PAPER, { shade: false });
  const pr = r * pupil;
  // How far the pupil can travel from the middle before it touches the edge.
  const reach = r - pr - 6;
  // Drawn in the middle and moved by CSS (see svg below), so that a page holding
  // the picture can make it look somewhere else. Lids are drawn after it, so the
  // pupil slides under them.
  const at = `--bx:${r1(look[0] * reach)}px;--by:${r1(look[1] * reach * (ry / r))}px;--reach:${r1(reach)}px`;
  let inner = `<g class="pupil" style="${at}">${dot(cx, cy, pr)}</g>`;
  if (lid > 0) {
    const edge = cy - ry + lid * ry * 2;
    inner += `<path d="M${cx - r * 1.2} ${cy - ry * 1.2}H${cx + r * 1.2}V${edge}Q${cx} ${edge + r * 0.12} ${cx - r * 1.2} ${edge}Z" fill="${skin}"/>`;
    inner += line(
      `M${cx - r * 1.05} ${edge}Q${cx} ${edge + r * 0.12} ${cx + r * 1.05} ${edge}`,
    );
  }
  out += inside(d, inner);
  out += `<path d="${d}" fill="none" stroke="${INK}" stroke-width="${LINE}"/>`;
  return out;
}

/** A mouth: dark inside, teeth hanging from the top, a tongue at the bottom.
 * `d` is its outline; `teeth` are [x, width, height] measured down from `top`. */
export function mouth(d, { top, teeth = [], tongue = null, under = [] } = {}) {
  let inner = `<path d="${d}" fill="${MOUTH}"/>`;
  if (tongue)
    inner += `<ellipse cx="${tongue[0]}" cy="${tongue[1]}" rx="${tongue[2]}" ry="${tongue[3]}" fill="${TONGUE}" stroke="${INK}" stroke-width="${LINE * 0.7}"/>`;
  for (const [x, w, h] of teeth) {
    inner += `<rect x="${x}" y="${top - 30}" width="${w}" height="${h + 30}" rx="${w * 0.22}" fill="${PAPER}" stroke="${INK}" stroke-width="${LINE * 0.7}"/>`;
  }
  for (const [x, w, h, bottom] of under) {
    inner += `<rect x="${x}" y="${bottom - h}" width="${w}" height="${h + 30}" rx="${w * 0.22}" fill="${PAPER}" stroke="${INK}" stroke-width="${LINE * 0.7}"/>`;
  }
  return (
    inside(d, inner) +
    `<path d="${d}" fill="none" stroke="${INK}" stroke-width="${LINE}" stroke-linejoin="round"/>`
  );
}

/** Wraps a drawing in its SVG. The filter wobbles every line a little, the way a
 * hand does; `seed` picks the wobble so each character wavers its own way. */
//
// Each pupil sits where its own --bx/--by put it. A page that has the SVG inline can
// set --follow (0 to 1) and --lx/--ly (-1 to 1, where to look) on any parent: at
// --follow 1 every pupil looks that way instead. As an <img> nothing outside can
// reach those, so the pupils stay put.
export function svg(body, { seed = 1, view = [0, 0, 1000, 1000] } = {}) {
  const id = uid("hand");
  const lerp = (own, to) =>
    `calc(var(${own}) + (var(${to}, 0) * var(--reach) - var(${own})) * var(--follow, 0))`;
  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${view.join(" ")}">` +
    `<style>.pupil{translate:${lerp("--bx", "--lx")} ${lerp("--by", "--ly")}}</style>` +
    `<defs><filter id="${id}" x="-100" y="-100" width="1200" height="1200" filterUnits="userSpaceOnUse">` +
    `<feTurbulence type="fractalNoise" baseFrequency="0.018" numOctaves="2" seed="${seed}"/>` +
    `<feDisplacementMap in="SourceGraphic" scale="10" xChannelSelector="R" yChannelSelector="G"/>` +
    `</filter></defs>` +
    `<g filter="url(#${id})" stroke-linecap="round">${body}</g></svg>\n`
  );
}
