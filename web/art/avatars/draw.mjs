// Draws every character in every pose into web/src/avatars/art, as SVG:
//
//   node art/avatars/draw.mjs            (from web/)
//   node art/avatars/draw.mjs out-dir    somewhere else, to look before replacing

import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { CAST } from "./cast.mjs";
import { resetIds, svg } from "./ink.mjs";

const here = fileURLToPath(new URL(".", import.meta.url));
const out = process.argv[2] ?? join(here, "../../src/avatars/art");
mkdirSync(out, { recursive: true });

for (const [id, { draw, seed, face }] of Object.entries(CAST)) {
  for (const pose of ["offer", "cheer"]) {
    resetIds(`${id}-${pose}-`);
    writeFileSync(join(out, `${id}-${pose}.svg`), svg(draw(pose), { seed }));
  }
  // The icon is the same drawing with its arms down, cropped to the face.
  const [x, y, size] = face;
  resetIds(`${id}-icon-`);
  writeFileSync(
    join(out, `${id}-icon.svg`),
    svg(draw("rest"), { seed, view: [x - size / 2, y - size / 2, size, size] }),
  );
}
console.log(`drew ${Object.keys(CAST).length} characters into ${out}`);
