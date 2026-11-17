import { describe, expect, it } from "vitest";
import { assign, filledCount, firstOpenRole, roleHeldBy } from "./ballot";

const ROLES = ["planner", "ghost", "joker"];

describe("assign", () => {
  it("puts a player on an open role", () => {
    expect(assign({}, "planner", "ana")).toEqual({ planner: "ana" });
  });

  it("replaces whoever was on the role", () => {
    expect(assign({ planner: "ana" }, "planner", "ben")).toEqual({ planner: "ben" });
  });

  it("moves a player who already holds another role, leaving that one open", () => {
    expect(assign({ planner: "ana", ghost: "ben" }, "ghost", "ana")).toEqual({ ghost: "ana" });
  });

  it("takes a player off a role when they are tapped again", () => {
    expect(assign({ planner: "ana", ghost: "ben" }, "planner", "ana")).toEqual({ ghost: "ben" });
  });

  it("never leaves one player on two roles", () => {
    let ballot = {};
    for (const [role, player] of [
      ["planner", "ana"],
      ["ghost", "ana"],
      ["joker", "ben"],
      ["planner", "ben"],
      ["joker", "ana"],
    ]) {
      ballot = assign(ballot, role, player);
      const players = Object.values(ballot);
      expect(new Set(players).size).toBe(players.length);
    }
    expect(ballot).toEqual({ planner: "ben", joker: "ana" });
  });

  it("does not change the ballot it was given", () => {
    const before = { planner: "ana" };
    assign(before, "ghost", "ana");
    expect(before).toEqual({ planner: "ana" });
  });
});

describe("reading a ballot", () => {
  const ballot = { planner: "ana", joker: "ben" };

  it("finds the role a player holds", () => {
    expect(roleHeldBy(ballot, "ben")).toBe("joker");
    expect(roleHeldBy(ballot, "cleo")).toBeUndefined();
  });

  it("finds the first open role in the order shown", () => {
    expect(firstOpenRole(ROLES, ballot)).toBe("ghost");
    expect(firstOpenRole(ROLES, { ...ballot, ghost: "cleo" })).toBeUndefined();
  });

  it("counts the roles filled in", () => {
    expect(filledCount(ROLES, ballot)).toBe(2);
    expect(filledCount(ROLES, {})).toBe(0);
  });
});
