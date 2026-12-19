import { describe, expect, it } from "vitest";
import { pickCrowd } from "./lineup";

const cast = ["a", "b", "c", "d", "e", "f", "g", "h"];

/** Always picks the first one left, so the order is the cast's own. */
const first = () => 0;
/** Always picks the last one left. */
const last = () => 0.999;

describe("pickCrowd", () => {
  const tests: {
    name: string;
    size: number;
    random: () => number;
    want: string[];
  }[] = [
    {
      name: "keeps the cast's order when it always takes the first",
      size: 5,
      random: first,
      want: ["a", "b", "c", "d", "e"],
    },
    {
      name: "takes from the back when it always takes the last",
      size: 3,
      random: last,
      want: ["h", "a", "b"],
    },
    {
      name: "never asks for more than there are",
      size: 20,
      random: first,
      want: cast,
    },
    { name: "can pick nobody", size: 0, random: first, want: [] },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(pickCrowd(cast, tt.size, tt.random)).toEqual(tt.want);
    });
  }

  it("never picks anyone twice", () => {
    let seed = 7;
    const lcg = () => (seed = (seed * 48271) % 2147483647) / 2147483647;
    for (let run = 0; run < 50; run++) {
      const got = pickCrowd(cast, 5, lcg);
      expect(new Set(got).size).toBe(5);
    }
  });

  it("leaves the cast it was given alone", () => {
    const copy = [...cast];
    pickCrowd(cast, 5, last);
    expect(cast).toEqual(copy);
  });
});
