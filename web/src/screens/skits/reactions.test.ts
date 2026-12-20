import { describe, expect, it } from "vitest";
import { CAST } from "../../avatars/cast";
import { FITS } from "./fits";
import { REACTIONS } from "./reactions";

describe("tapping the cast", () => {
  it("gets something different out of every one of them", () => {
    const ids = CAST.map((c) => c.id);
    expect(Object.keys(REACTIONS).sort()).toEqual([...ids].sort());
    const moves = ids.map((id) => JSON.stringify([REACTIONS[id].lift, REACTIONS[id].turn]));
    expect(new Set(moves).size).toBe(ids.length);
  });

  it("leaves each where it was, so it drops back into its scene without a jump", () => {
    const rest = ["none", "translateY(0px)", "scale(1)", "scaleX(1)"];
    for (const [id, { lift, turn }] of Object.entries(REACTIONS)) {
      for (const frames of [lift, turn]) {
        for (const end of frames ? [frames[0], frames[frames.length - 1]] : []) {
          if (end.opacity !== undefined) expect(end.opacity, id).toBe(1);
          // A full turn ends where it began.
          else if (id === "monster" && frames === turn) expect(end.transform).toMatch(/rotate\((0|360)deg\)/);
          else expect(rest, id).toContain(end.transform);
        }
      }
    }
  });

  it("has measured everyone for a costume", () => {
    expect(Object.keys(FITS).sort()).toEqual(CAST.map((c) => c.id).sort());
  });
});
