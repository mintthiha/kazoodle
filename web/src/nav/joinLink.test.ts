import { describe, expect, it } from "vitest";
import { codeFromSearch, joinLink } from "./joinLink";

describe("joinLink", () => {
  it("points at the game's page with the code attached", () => {
    expect(joinLink("http://192.168.1.20:5173", "fibblash", "ABCD")).toBe(
      "http://192.168.1.20:5173/fibblash?code=ABCD",
    );
  });

  it("round-trips through codeFromSearch", () => {
    const url = new URL(joinLink("https://example.com", "imposter", "XK7P"));
    expect(url.pathname).toBe("/imposter");
    expect(codeFromSearch(url.search)).toBe("XK7P");
  });
});

describe("codeFromSearch", () => {
  const cases: { name: string; search: string; want: string }[] = [
    { name: "a plain code", search: "?code=ABCD", want: "ABCD" },
    { name: "lower case is upper-cased", search: "?code=abcd", want: "ABCD" },
    { name: "no query at all", search: "", want: "" },
    { name: "a query without a code", search: "?lang=fr", want: "" },
    { name: "an empty code", search: "?code=", want: "" },
    { name: "spaces and symbols are dropped", search: "?code=%20AB-CD%3C%3E", want: "ABCD" },
    { name: "capped at the field's length", search: "?code=ABCDEFGHIJKL", want: "ABCDEFGH" },
    { name: "other params alongside", search: "?utm=x&code=WXYZ", want: "WXYZ" },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(codeFromSearch(c.search)).toBe(c.want);
    });
  }
});
