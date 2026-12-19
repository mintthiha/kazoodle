// The eight characters. Each is a function from a pose to the SVG inside the
// picture:
//
//   offer  holding its prop out at you: the picture in the carousel
//   cheer  arms in the air: shown once it has been picked
//   rest   arms down, nothing in hand: cropped to the face for the round icon
//
// One family: a single lump for a body, rubber-hose arms, eyes that never match,
// and something wrong with every mouth. "Left" means the left of the picture.

import {
  INK,
  PAPER,
  TONGUE,
  blob,
  blobPts,
  circle,
  closed,
  dot,
  eye,
  inside,
  line,
  mix,
  mouth,
  noodle,
  open,
  seeded,
  shape,
  uid,
} from "./ink.mjs";

const at = (x, y, deg, body) =>
  `<g transform="translate(${x} ${y}) rotate(${deg})">${body}</g>`;

// ── limbs ──────────────────────────────────────────────────────────────────

/** Both arms, in front of the body. The prop goes in the left hand, drawn before
 * the hand so the fingers close over it. `prop(x, y, pose)` draws it. */
function arms(pose, { l, r, w, fill, hand = fill, out = 200, up = 250 }, prop) {
  const mitt = (x, y) => circle(x, y, w * 0.62, hand, { shade: false });
  let lh, rh, le, re;
  if (pose === "rest") {
    lh = [l[0] - 50, l[1] + 150];
    rh = [r[0] + 50, r[1] + 150];
    le = [l[0] - 55, l[1] + 70];
    re = [r[0] + 55, r[1] + 70];
  } else if (pose === "offer") {
    lh = [out, l[1] - 10];
    le = [(l[0] + out) / 2, l[1] + 60];
    rh = [r[0] + 70, r[1] + 140];
    re = [r[0] + 80, r[1] + 50];
  } else {
    lh = [l[0] - 110, l[1] - up];
    le = [l[0] - 120, l[1] - up * 0.35];
    rh = [r[0] + 110, r[1] - up];
    re = [r[0] + 120, r[1] - up * 0.35];
  }
  let s =
    noodle(open([l, le, lh]), fill, w) + noodle(open([r, re, rh]), fill, w);
  if (prop && pose !== "rest") s += prop(lh[0], lh[1], pose);
  return s + mitt(...lh) + mitt(...rh);
}

/** Two stubby legs from under the body down to feet on the floor. Drawn before
 * the body, which hides where they join. */
function legs(
  xs,
  fill,
  { top = 820, w = 44, foot = fill, fx = 64, fy = 27 } = {},
) {
  let s = "";
  xs.forEach((x, i) => {
    const toe = i === 0 ? -14 : 14;
    s += noodle(
      open([
        [x, top],
        [x + toe / 2, 880],
      ]),
      fill,
      w,
    );
    s += shape(
      blob({ cx: x + toe, cy: 900, rx: fx, ry: fy, n: 10, lump: 0.02 }),
      foot,
      { off: [-12, -12] },
    );
  });
  return s;
}

/** Spikes all round an outline. */
function spikes(pts, len) {
  let s = "";
  const n = pts.length;
  for (let i = 0; i < n; i++) {
    const [x, y] = pts[i];
    const [ax, ay] = pts[(i - 1 + n) % n];
    const [bx, by] = pts[(i + 1) % n];
    const tx = bx - ax;
    const ty = by - ay;
    const k = Math.hypot(tx, ty);
    const nx = ty / k;
    const ny = -tx / k;
    s += line(`M${x} ${y}L${x + nx * len} ${y + ny * len}`, 8);
  }
  return s;
}

// ── props ──────────────────────────────────────────────────────────────────

function kazoo(x, y) {
  const tube = closed([
    [-150, -22],
    [40, -34],
    [78, -30],
    [80, 30],
    [40, 34],
    [-150, 22],
    [-162, 0],
  ]);
  const body =
    shape(tube, "#8a5cf0", { off: [-8, -14] }) +
    circle(-40, -44, 30, "#d6d4e0", { off: [-8, -10] });
  return `<g transform="translate(${x} ${y}) rotate(48) scale(1.3)">${body}</g>`;
}

function lollipop(x, y) {
  const swirl = open([
    [0, 0],
    [18, -10],
    [10, 24],
    [-26, 18],
    [-30, -24],
    [12, -42],
    [46, -6],
    [36, 40],
    [-14, 58],
  ]);
  return (
    noodle(`M${x} ${y + 40}L${x - 10} ${y - 170}`, PAPER, 14) +
    at(
      x - 14,
      y - 250,
      -10,
      circle(0, 0, 88, "#ff6fa8") + line(swirl, 11, PAPER),
    )
  );
}

function balloon(x, y, pose) {
  const [bx, by] = pose === "cheer" ? [x - 70, y - 170] : [x + 10, y - 300];
  const string = open([
    [x, y],
    [x - 10, (y + by) / 2 + 40],
    [bx + 12, (y + by) / 2 - 20],
    [bx, by + 100],
  ]);
  return (
    line(string, 6) +
    shape(
      closed([
        [bx - 14, by + 118],
        [bx + 14, by + 118],
        [bx, by + 96],
      ]),
      "#ef4a3c",
      { shade: false, line: 9 },
    ) +
    shape(
      blob({ cx: bx, cy: by, rx: 88, ry: 104, n: 12, taper: -0.12 }),
      "#ef4a3c",
    )
  );
}

function microphone(x, y) {
  let s = noodle(`M${x} ${y + 70}L${x + 4} ${y - 70}`, "#3b3540", 34);
  const head = blob({ cx: x + 6, cy: y - 120, rx: 56, ry: 54, n: 10 });
  s += shape(head, "#c9c8d4", { off: [-10, -12] });
  let grid = "";
  for (let i = -2; i <= 2; i++)
    grid += line(`M${x - 60 + i * 0} ${y - 120 + i * 22}h140`, 5);
  for (let i = -2; i <= 2; i++)
    grid += line(`M${x + 6 + i * 22} ${y - 190}v140`, 5);
  return (
    s +
    inside(head, grid) +
    `<path d="${head}" fill="none" stroke="${INK}" stroke-width="13"/>`
  );
}

function croissant(x, y) {
  const gold = "#e8a145";
  const parts = [
    [-110, 30, 42, 34, 35],
    [-62, -10, 52, 46, 15],
    [0, -26, 60, 56, 0],
    [62, -10, 52, 46, -15],
    [110, 30, 42, 34, -35],
  ];
  // Drawn from the ends in, so the fat middle sits on top.
  const order = [0, 4, 1, 3, 2];
  let s = "";
  for (const i of order) {
    const [px, py, rx, ry, deg] = parts[i];
    s += at(
      px,
      py,
      deg,
      shape(blob({ cx: 0, cy: 0, rx, ry, n: 10 }), gold, { off: [-8, -12] }),
    );
  }
  return at(x + 30, y - 40, -12, s);
}

function donut(x, y) {
  const cx = x + 20;
  const cy = y - 40;
  const ring = (rx, hole) =>
    blob({ cx, cy, rx, ry: rx * 0.94, n: 14, lump: 0.03 }) +
    blob({
      cx: cx + 4,
      cy: cy + 2,
      rx: hole,
      ry: hole * 0.9,
      n: 8,
      lump: 0.02,
    });
  let s = shape(ring(108, 30), "#e3a862", { rule: "evenodd", off: [-10, -14] });
  const icing = ring(92, 36);
  s += shape(icing, "#ff8fbf", { rule: "evenodd", shade: false });
  const colours = ["#ffd23f", "#4aa8ff", PAPER, "#5fbf55", "#8a5cf0"];
  const rand = seeded(7);
  for (let i = 0; i < 14; i++) {
    const t = (i / 14) * Math.PI * 2 + 0.3;
    const rr = 52 + rand() * 26;
    const sx = cx + Math.cos(t) * rr;
    const sy = cy + Math.sin(t) * rr * 0.94;
    const a = rand() * Math.PI;
    s += line(
      `M${sx} ${sy}l${Math.cos(a) * 18} ${Math.sin(a) * 18}`,
      9,
      colours[i % colours.length],
    );
  }
  return s;
}

function mug(x, y) {
  const body = closed([
    [-160, -90],
    [-30, -94],
    [-36, 30],
    [-60, 62],
    [-136, 62],
    [-160, 30],
  ]);
  let s = noodle(
    open([
      [-40, -58],
      [12, -50],
      [14, 4],
      [-38, 14],
    ]),
    "#3d7fe0",
    22,
  );
  s += shape(body, "#3d7fe0", { off: [-14, -14] });
  s += shape(
    "M-96 -16c-18-26-52-6-30 18l30 26 30-26c22-24-12-44-30-18z",
    PAPER,
    { shade: false, line: 9 },
  );
  s +=
    line("M-120 -120q-14-22 4-40t0-40", 9) +
    line("M-76 -126q-14-22 4-40t0-40", 9);
  return at(x + 10, y - 6, 4, s);
}

function iceCream(x, y) {
  let s = shape(
    closed([
      [x - 58, y - 70],
      [x + 58, y - 72],
      [x + 4, y + 70],
    ]),
    "#e3a862",
    { off: [-10, -10] },
  );
  s += inside(
    closed([
      [x - 58, y - 70],
      [x + 58, y - 72],
      [x + 4, y + 70],
    ]),
    line(
      `M${x - 60} ${y - 40}l110 70M${x - 50} ${y}l80 50M${x + 60} ${y - 40}l-110 70M${x + 50} ${y}l-80 50`,
      7,
    ),
  );
  s += shape(
    blob({ cx: x, cy: y - 108, rx: 70, ry: 54, n: 12, lump: 0.05 }),
    "#a6e8c6",
  );
  s += shape(
    blob({ cx: x + 10, cy: y - 180, rx: 60, ry: 50, n: 12, lump: 0.05 }),
    "#ff9fc4",
  );
  s +=
    line(`M${x + 20} ${y - 228}q4-34 26-46`, 7) +
    circle(x + 22, y - 236, 20, "#e2373c", { off: [-5, -6] });
  return s;
}

// ── the cast ───────────────────────────────────────────────────────────────

function duck(pose) {
  const Y = "#ffcf3a";
  const BILL = "#ff8a2b";
  const rand = seeded(11);
  const ringOuter = { cx: 500, cy: 735, rx: 300, ry: 96 };
  const ringPath =
    blob({ ...ringOuter, n: 16, lump: 0.01, rand }) +
    blob({ cx: 500, cy: 728, rx: 226, ry: 54, n: 14, lump: 0.01, rand });
  let patches = "";
  for (let i = 0; i < 6; i++) {
    const a = (i / 6) * Math.PI * 2 + 0.5;
    const ray = (t) => `${500 + Math.cos(t) * 420} ${735 + Math.sin(t) * 160}`;
    patches += `<path d="M500 735L${ray(a - 0.2)}L${ray(a + 0.2)}Z"/>`;
  }
  const stripes = (body) =>
    inside(ringPath, `<g fill="#ef4a3c">${patches}</g>` + body);
  const ring = shape(ringPath, PAPER, {
    rule: "evenodd",
    off: [-10, -16],
    dark: 0.12,
  });
  const frontId = uid("front");
  const front = `<clipPath id="${frontId}"><rect x="0" y="735" width="1000" height="300"/></clipPath>`;

  let s = legs([435, 570], BILL, { top: 840 });
  s +=
    ring +
    stripes("") +
    `<path d="${ringPath}" fill="none" stroke="${INK}" stroke-width="13" fill-rule="evenodd"/>`;
  const body = blob({
    cx: 500,
    cy: 590,
    rx: 225,
    ry: 300,
    taper: 0.14,
    lump: 0.03,
    rand,
  });
  s += shape(body, Y);
  // The front half of the ring again, over the body.
  s +=
    front +
    `<g clip-path="url(#${frontId})">${ring}${stripes("")}<path d="${ringPath}" fill="none" stroke="${INK}" stroke-width="13" fill-rule="evenodd"/></g>`;
  s +=
    line(
      open([
        [488, 300],
        [470, 236],
        [436, 222],
      ]),
    ) +
    line(
      open([
        [505, 296],
        [512, 222],
        [544, 204],
      ]),
    );
  s += line(
    open([
      [520, 300],
      [560, 262],
    ]),
  );
  s +=
    eye(420, 425, 56, { look: [0.55, -0.1] }) +
    eye(572, 412, 70, { look: [-0.45, 0.45] });
  if (pose === "cheer") {
    s += shape(blob({ cx: 500, cy: 588, rx: 112, ry: 50, n: 10, rand }), BILL);
    s += `<ellipse cx="500" cy="562" rx="96" ry="30" fill="#5b1f2b"/>`;
    s += `<ellipse cx="508" cy="575" rx="44" ry="16" fill="${TONGUE}"/>`;
  }
  s += shape(
    blob({ cx: 500, cy: 528, rx: 140, ry: 50, p: 2.4, n: 12, rand }),
    BILL,
  );
  if (pose !== "cheer")
    s += line(
      open([
        [384, 534],
        [500, 550],
        [618, 528],
      ]),
      10,
    );
  // A chip out of the bill.
  s += `<path d="M622 512 l18 10 -14 12z" fill="${Y}" stroke="${INK}" stroke-width="8" stroke-linejoin="round"/>`;
  s += arms(
    pose,
    { l: [300, 600], r: [700, 600], w: 58, fill: Y, out: 200 },
    kazoo,
  );
  return s;
}

function frog(pose) {
  const G = "#5fbf55";
  const rand = seeded(23);
  let s = legs([400, 600], G, { top: 850, fx: 80 });
  s += circle(385, 472, 94, G) + circle(622, 462, 102, G);
  const body = blob({
    cx: 500,
    cy: 690,
    rx: 300,
    ry: 212,
    p: 2.4,
    taper: 0.08,
    lump: 0.025,
    rand,
  });
  s += shape(body, G);
  s += inside(
    body,
    shape(
      blob({ cx: 500, cy: 812, rx: 190, ry: 118, n: 12, rand }),
      "#c9ea8c",
      { shade: false },
    ),
  );
  // Crown, knocked sideways.
  const crown = closed([
    [-62, 0],
    [-66, -64],
    [-32, -26],
    [0, -80],
    [32, -28],
    [64, -64],
    [60, 0],
  ]);
  s += at(
    380,
    384,
    -18,
    shape(crown, "#ffc93c", { off: [-8, -12] }) + dot(0, -80, 10, "#ef4a3c"),
  );
  s +=
    eye(385, 470, 62, { look: [0.4, 0.2] }) +
    eye(622, 458, 72, { look: [0.7, -0.45] });
  const deep = pose === "cheer" ? 760 : 700;
  const m = `M356 598 Q505 626 652 586 Q610 ${deep - 8} 500 ${deep} Q396 ${deep - 8} 356 598Z`;
  s += mouth(m, {
    top: 610,
    teeth: [
      [466, 40, 48],
      [510, 42, 40],
    ],
  });
  s += shape(
    blob({ cx: 596, cy: deep - 6, rx: 36, ry: 52, n: 10, rand }),
    TONGUE,
    { shade: false, line: 11 },
  );
  s += line(`M596 ${deep - 30}v34`, 8);
  s += arms(
    pose,
    { l: [270, 700], r: [730, 700], w: 56, fill: G, out: 180 },
    lollipop,
  );
  return s;
}

function cactus(pose) {
  const C = "#3fa565";
  const POT = "#d8693c";
  const rand = seeded(37);
  let s = legs([440, 565], mix(POT, INK, 0.25), {
    top: 880,
    w: 34,
    fx: 50,
    fy: 22,
  });
  const pts = blobPts({
    cx: 500,
    cy: 500,
    rx: 165,
    ry: 290,
    p: 2.2,
    n: 24,
    lump: 0.02,
    rand,
  });
  s += spikes(
    pts.filter(([, y]) => y < 760),
    26,
  );
  const body = closed(pts);
  s += shape(body, C);
  s += inside(
    body,
    line(
      open([
        [430, 220],
        [410, 500],
        [432, 800],
      ]),
      8,
      mix(C, INK, 0.3),
    ) +
      line(
        open([
          [500, 210],
          [500, 800],
        ]),
        8,
        mix(C, INK, 0.3),
      ) +
      line(
        open([
          [572, 220],
          [592, 500],
          [570, 800],
        ]),
        8,
        mix(C, INK, 0.3),
      ),
  );
  for (let i = 0; i < 5; i++) {
    const t = (i / 5) * Math.PI * 2 - 0.4;
    s += circle(522 + Math.cos(t) * 30, 205 + Math.sin(t) * 26, 26, "#ff8fb8", {
      shade: false,
      line: 10,
    });
  }
  s += dot(522, 205, 18, "#ffcf3a");
  s +=
    eye(440, 420, 58, { look: [0, 0.6], lid: 0.45, skin: C }) +
    eye(568, 414, 68, { look: [-0.2, 0.7], lid: 0.36, skin: C });
  const m =
    pose === "cheer"
      ? "M450 520 Q505 548 560 518 Q550 600 505 604 Q460 600 450 520Z"
      : "M468 528 Q505 544 542 524 Q532 566 505 568 Q478 566 468 528Z";
  s += mouth(m, { top: 534, teeth: [[494, 24, 26]] });
  s += shape("M340 770 L660 770 L626 900 Q500 916 374 900 Z", POT, {
    off: [-24, -10],
  });
  s += shape(
    blob({ cx: 500, cy: 764, rx: 190, ry: 44, p: 3.4, n: 12, rand }),
    mix(POT, PAPER, 0.15),
  );
  s += arms(
    pose,
    { l: [350, 560], r: [650, 560], w: 62, fill: C, out: 200, up: 230 },
    balloon,
  );
  return s;
}

function ghost(pose) {
  const W = "#f4f0e6";
  let s = shape(blob({ cx: 432, cy: 902, rx: 58, ry: 28, n: 10 }), "#ef4a3c", {
    off: [-12, -10],
  });
  s += shape(blob({ cx: 572, cy: 902, rx: 58, ry: 28, n: 10 }), "#ef4a3c", {
    off: [-12, -10],
  });
  const body = closed([
    [285, 860],
    [292, 700],
    [302, 520],
    [342, 362],
    [420, 272],
    [500, 252],
    [586, 270],
    [660, 352],
    [700, 512],
    [712, 700],
    [718, 868],
    [664, 836],
    [612, 884],
    [556, 840],
    [500, 886],
    [444, 842],
    [390, 884],
    [338, 842],
  ]);
  s += shape(body, W, { dark: 0.12 });
  const hat = closed([
    [440, 292],
    [568, 270],
    [522, 110],
  ]);
  s += shape(hat, "#8a5cf0", { off: [-12, -8] });
  s += inside(
    hat,
    line("M420 230 L600 196", 22, "#ffcf3a") +
      line("M420 165 L600 131", 22, "#ffcf3a"),
  );
  s += `<path d="${hat}" fill="none" stroke="${INK}" stroke-width="13" stroke-linejoin="round"/>`;
  s += circle(522, 104, 30, "#ef4a3c", { off: [-6, -8] });
  s +=
    eye(430, 432, 54, { look: [0.5, 0.35] }) +
    eye(576, 420, 72, { look: [-0.25, 0.45] });
  const tall = pose === "cheer" ? 40 : 0;
  const m = `M418 540 Q500 524 592 538 Q600 ${590 + tall} 586 ${614 + tall} Q500 ${630 + tall} 424 ${612 + tall} Q410 ${580 + tall} 418 540Z`;
  const top = [];
  for (let x = 428; x < 580; x += 32) top.push([x, 30, x === 492 ? 18 : 34]);
  const under = [];
  for (let x = 436; x < 576; x += 32) under.push([x, 30, 32, 620 + tall]);
  s += mouth(m, { top: 536, teeth: top, under });
  s += arms(
    pose,
    { l: [306, 590], r: [694, 590], w: 56, fill: W, out: 200 },
    microphone,
  );
  return s;
}

function toast(pose) {
  const CRUST = "#b8733a";
  const CRUMB = "#f6d38f";
  const rand = seeded(53);
  let s = "";
  for (const [x, toe] of [
    [440, -16],
    [565, 16],
  ]) {
    s +=
      line(
        open([
          [x, 820],
          [x + toe / 3, 890],
        ]),
        26 + 26,
        INK,
      ) +
      line(
        open([
          [x, 820],
          [x + toe / 3, 890],
        ]),
        26,
        CRUST,
      );
    s += shape(
      blob({ cx: x + toe * 2, cy: 900, rx: 56, ry: 26, n: 10 }),
      "#3a2c33",
      { off: [-8, -10] },
    );
  }
  const slice = [
    [300, 862],
    [296, 610],
    [292, 440],
    [254, 346],
    [282, 246],
    [388, 200],
    [500, 226],
    [612, 200],
    [718, 244],
    [746, 346],
    [708, 440],
    [704, 610],
    [700, 862],
    [500, 876],
  ];
  const body = closed(slice);
  s += shape(body, CRUST);
  const crumbPts = slice.map(([x, y]) => [
    500 + (x - 500) * 0.84,
    548 + (y - 548) * 0.85,
  ]);
  const crumb = closed(crumbPts);
  let holes = "";
  for (let i = 0; i < 22; i++) {
    const x = 330 + rand() * 340;
    const y = 300 + rand() * 520;
    holes += `<ellipse cx="${x}" cy="${y}" rx="${4 + rand() * 5}" ry="${3 + rand() * 4}" fill="${mix(CRUMB, CRUST, 0.45)}"/>`;
  }
  s +=
    shape(crumb, CRUMB, { stroke: false, off: [-16, -20], dark: 0.1 }) +
    inside(crumb, holes);
  s += at(
    470,
    222,
    -14,
    shape(blob({ cx: 0, cy: 0, rx: 158, ry: 56, n: 12, rand }), "#e2423a", {
      off: [-10, -14],
    }) + line("M10 -54 l6 -30", 14),
  );
  s +=
    eye(420, 428, 64, { look: [0.45, -0.1] }) +
    eye(582, 442, 48, { look: [-0.6, 0.3] });
  const big = pose === "cheer";
  const m = big
    ? "M452 588 Q500 600 548 586 Q540 660 500 664 Q460 660 452 588Z"
    : "M468 594 Q500 602 532 592 Q526 628 500 630 Q474 628 468 594Z";
  s += mouth(m, { top: 594, teeth: [[504, 24, 26]] });
  s += shape(
    "M500 522 Q446 496 402 522 Q364 548 382 580 Q398 548 440 562 Q482 572 500 550 Q520 572 562 562 Q604 548 620 580 Q636 548 598 522 Q554 496 500 522Z",
    "#6b3b22",
    { off: [-8, -10] },
  );
  s += arms(
    pose,
    { l: [300, 560], r: [700, 560], w: 26, fill: CRUST, hand: PAPER, out: 210 },
    croissant,
  );
  return s;
}

function monster(pose) {
  const P = "#8b5cf6";
  const HORN = "#f5e3b8";
  const rand = seeded(67);
  let s = legs([420, 580], P, { top: 850 });
  s += shape(
    closed([
      [360, 390],
      [322, 280],
      [334, 176],
      [380, 270],
      [430, 350],
    ]),
    HORN,
    { off: [-8, -10] },
  );
  s += shape(
    closed([
      [574, 346],
      [628, 268],
      [690, 196],
      [672, 300],
      [642, 392],
    ]),
    HORN,
    { off: [-8, -10] },
  );
  const body = blob({
    cx: 500,
    cy: 610,
    rx: 272,
    ry: 288,
    n: 18,
    taper: 0.1,
    lump: 0.06,
    rand,
  });
  s += shape(body, P);
  let spots = "";
  for (const [x, y, r] of [
    [340, 560, 26],
    [372, 640, 14],
    [660, 720, 30],
    [624, 800, 16],
    [420, 820, 20],
  ]) {
    spots += `<ellipse cx="${x}" cy="${y}" rx="${r}" ry="${r * 0.86}" fill="${mix(P, INK, 0.25)}"/>`;
  }
  s += inside(body, spots);
  s += eye(500, 478, 118, {
    look: [0.35, 0.35],
    pupil: 0.32,
    lid: 0.14,
    skin: P,
  });
  const deep = pose === "cheer" ? 750 : 704;
  const m = `M378 640 Q500 662 622 628 Q604 ${deep - 4} 500 ${deep} Q398 ${deep - 4} 378 640Z`;
  s += mouth(m, {
    top: 646,
    teeth: [
      [420, 30, 42],
      [566, 30, 54],
    ],
  });
  s += arms(
    pose,
    { l: [272, 620], r: [728, 620], w: 62, fill: P, out: 190 },
    donut,
  );
  return s;
}

function cat(pose) {
  const O = "#f28b3a";
  const rand = seeded(79);
  let s = noodle(
    open([
      [650, 820],
      [790, 780],
      [830, 640],
      [770, 560],
    ]),
    O,
    52,
  );
  s += legs([425, 575], O, { top: 850 });
  s += shape(
    closed([
      [300, 430],
      [318, 266],
      [440, 330],
    ]),
    O,
    { off: [-8, -12] },
  );
  s += shape(
    closed([
      [560, 330],
      [684, 262],
      [700, 430],
    ]),
    O,
    { off: [-8, -12] },
  );
  s +=
    line("M330 380 L336 318 L392 348", 9, "#ff9fae") +
    line("M612 346 L668 316 L672 380", 9, "#ff9fae");
  const body = blob({
    cx: 500,
    cy: 610,
    rx: 255,
    ry: 292,
    p: 2.2,
    taper: 0.16,
    lump: 0.025,
    rand,
  });
  s += shape(body, O);
  const dark = mix(O, INK, 0.3);
  s += inside(
    body,
    shape(
      blob({ cx: 500, cy: 800, rx: 150, ry: 124, n: 12, rand }),
      "#ffd9ae",
      { shade: false },
    ) +
      line("M500 330 L500 390", 18, dark) +
      line("M450 338 L460 384", 14, dark) +
      line("M550 338 L540 384", 14, dark) +
      line("M260 640 L320 630", 14, dark) +
      line("M266 700 L318 694", 14, dark) +
      line("M740 640 L680 630", 14, dark) +
      line("M734 700 L682 694", 14, dark),
  );
  s +=
    eye(422, 452, 60, { look: [0.65, 0.35], lid: 0.42, skin: O }) +
    eye(580, 450, 62, { look: [0.75, 0.35], lid: 0.5, skin: O });
  s += shape("M482 516 L520 514 L501 538Z", "#ff8a9e", {
    shade: false,
    line: 9,
  });
  if (pose === "cheer") {
    s += mouth("M462 556 Q500 548 540 556 Q534 606 500 608 Q466 606 462 556Z", {
      top: 556,
      teeth: [[470, 18, 22]],
    });
  } else {
    s += line(
      open([
        [456, 556],
        [480, 572],
        [500, 552],
        [522, 572],
        [546, 556],
      ]),
      10,
    );
    s += `<path d="M474 566 l8 22 8 -18z" fill="${PAPER}" stroke="${INK}" stroke-width="7" stroke-linejoin="round"/>`;
  }
  s += line(
    "M400 540 L240 520M402 560 L250 572M604 540 L762 518M602 560 L752 574",
    6,
  );
  s += arms(
    pose,
    { l: [292, 630], r: [708, 630], w: 58, fill: O, out: 230 },
    mug,
  );
  return s;
}

function penguin(pose) {
  const B = "#2f5fcf";
  const RED = "#e2423a";
  const rand = seeded(89);
  let s = legs([440, 565], "#ff9a2e", { top: 860, w: 30 });
  const body = blob({
    cx: 500,
    cy: 600,
    rx: 238,
    ry: 300,
    taper: 0.12,
    lump: 0.025,
    rand,
  });
  s += shape(body, B);
  s += inside(
    body,
    shape(blob({ cx: 512, cy: 690, rx: 168, ry: 226, n: 12, rand }), PAPER, {
      dark: 0.1,
      off: [-14, -16],
    }),
  );
  // The scarf: round the neck, one end hanging.
  const wrap = "M300 540 Q500 600 700 532 L706 598 Q500 666 296 606Z";
  const tail = "M590 600 L680 600 L690 760 L640 772 L604 760Z";
  const stripes = (d) =>
    shape(d, RED, { off: [-10, -12] }) +
    inside(
      d,
      line(
        "M340 520 L320 640M420 540 L400 660M500 550 L480 670M580 540 L560 660M660 520 L640 640M600 690 L700 680M600 730 L700 720",
        18,
        PAPER,
      ),
    ) +
    `<path d="${d}" fill="none" stroke="${INK}" stroke-width="13" stroke-linejoin="round"/>`;
  s += stripes(tail) + stripes(wrap);
  s +=
    eye(440, 446, 52, { look: [0.55, 0.1] }) +
    eye(568, 440, 60, { look: [0.25, -0.55] });
  if (pose === "cheer") {
    s += shape(
      closed([
        [458, 494],
        [548, 492],
        [504, 530],
      ]),
      "#ff9a2e",
      { off: [-6, -8] },
    );
    s += shape(
      closed([
        [468, 532],
        [538, 530],
        [504, 570],
      ]),
      "#e57d14",
      { shade: false },
    );
  } else {
    s += shape(
      closed([
        [456, 490],
        [550, 486],
        [502, 548],
      ]),
      "#ff9a2e",
      { off: [-6, -8] },
    );
  }
  const hat = "M300 380 Q300 222 500 214 Q700 222 702 380 Q500 340 300 380Z";
  // Pulled down to the eyebrows, but not over the eyes.
  let beanie = shape(hat, RED);
  beanie += shape(
    "M290 370 Q500 328 712 370 L716 420 Q500 380 286 422Z",
    mix(RED, PAPER, 0.75),
    { off: [-8, -10] },
  );
  beanie += circle(506, 206, 42, PAPER, { dark: 0.12, off: [-8, -10] });
  s += `<g transform="translate(0 -26)">${beanie}</g>`;
  s += arms(
    pose,
    { l: [292, 620], r: [708, 620], w: 54, fill: B, out: 200 },
    iceCream,
  );
  return s;
}

/** Every character: how it draws, and the square its face fills in the icon, as
 * [middle x, middle y, size]. */
export const CAST = {
  duck: { draw: duck, seed: 11, face: [500, 470, 560] },
  frog: { draw: frog, seed: 23, face: [505, 560, 620] },
  cactus: { draw: cactus, seed: 37, face: [505, 440, 560] },
  ghost: { draw: ghost, seed: 41, face: [500, 375, 610] },
  toast: { draw: toast, seed: 53, face: [500, 430, 600] },
  monster: { draw: monster, seed: 67, face: [500, 500, 620] },
  cat: { draw: cat, seed: 79, face: [500, 470, 580] },
  penguin: { draw: penguin, seed: 89, face: [500, 420, 580] },
};
