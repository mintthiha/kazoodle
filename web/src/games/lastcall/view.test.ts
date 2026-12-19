import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import { Challenge, FloorReason, LastcallServerMessageSchema, Step, type LastcallServerMessage } from "./gen/lastcall_pb";
import { CHALLENGES, DEFAULT_MATCH_OPTIONS, decodeStartOptions, encodeStartOptions } from "./messages";
import { challengeName, minutesFor } from "./rules";
import { fold, isAlive, isPlaying, lifeOf, moneyOf, trackOf, type View } from "./view";

type Body = MessageInitShape<typeof LastcallServerMessageSchema>["body"];

const msg = (body: Body): LastcallServerMessage => create(LastcallServerMessageSchema, { body });
const play = (...bodies: Body[]): View => bodies.reduce<View | null>((v, b) => fold(v, msg(b)), null)!;

const intro: Body = { case: "matchIntro", value: { playerIds: ["p1", "p2", "p3"], minRounds: 6, maxRounds: 9, seconds: 6 } };
const question = (round: number): Body => ({
  case: "questionPhase",
  value: { round, maxRounds: 9, question: "Q?", answers: ["a", "b", "c", "d"], seconds: 15 },
});
const step = (s: Step, challenge = Challenge.POISON): Body => ({
  case: "floorStep",
  value: { challenge, step: s, seconds: 15, atRiskIds: ["p1"] },
});
const runners = (...at: [string, boolean, number][]) => at.map(([playerId, alive, distance]) => ({ playerId, alive, distance }));

describe("fold", () => {
  it("ignores everything before the match opens", () => {
    expect(fold(null, msg(question(1)))).toBeNull();
  });

  it("starts with everyone alive and nobody else playing", () => {
    const v = play(intro);
    expect(v.alive).toEqual(["p1", "p2", "p3"]);
    expect(isPlaying(v, "p2")).toBe(true);
    expect(isPlaying(v, "late")).toBe(false);
    expect(moneyOf(v, "p1")).toBe(0);
  });

  it("keeps this phone's answer through the reveal and drops it for the next question", () => {
    const pick: Body = { case: "yourPick", value: { answer: 0 } };
    const reveal: Body = { case: "questionReveal", value: { correct: 2, seconds: 8 } };
    const v = play(intro, question(1), pick, reveal);
    // Answer 0 is an answer: it must not be mistaken for none.
    expect(v.myPick).toBe(0);
    expect(v.question?.answers[2]).toBe("c");
    expect(fold(v, msg(question(2)))).toMatchObject({ myPick: null, round: 2 });
  });

  it("starts each step of a challenge with a clean hand", () => {
    const moved: Body = { case: "yourMove", value: { move: { move: { case: "poison", value: 3 } } } };
    const v = play(intro, question(1), step(Step.POISON), moved);
    expect(v.myMove?.move).toEqual({ case: "poison", value: 3 });
    const next = fold(v, msg(step(Step.PLAY)))!;
    expect(next.myMove).toBeNull();
    expect(next.phaseKey).not.toBe(v.phaseKey);
  });

  it("keeps a bet apart from a move, and tells nobody from no bet", () => {
    const bet: Body = { case: "yourMove", value: { move: { move: { case: "bet", value: "" } } } };
    const before = play(intro, question(1), step(Step.PLAY));
    expect(before.myBet).toBeNull();
    const v = fold(before, msg(bet))!;
    expect(v.myBet).toBe("");
    expect(v.myMove).toBeNull();
  });

  it("makes ghosts of whoever a challenge kills", () => {
    const v = play(intro, question(1), {
      case: "floorReveal",
      value: { reason: FloorReason.WRONG, results: [{ playerId: "p1", died: true }, { playerId: "p2" }], seconds: 10 },
    });
    expect(v.alive).toEqual(["p2", "p3"]);
    expect(lifeOf(v, "p1")).toBe("ghost");
  });

  it("takes who is alive from the leaderboard, so a revived player is back", () => {
    const v = play(intro, question(1), {
      case: "roundResults",
      value: { round: 1, revivedId: "p1", standings: [{ playerId: "p1", alive: true, money: 900 }, { playerId: "p2" }, { playerId: "p3" }] },
    });
    expect(v.alive).toEqual(["p1"]);
    expect(moneyOf(v, "p1")).toBe(900);
  });

  it("keeps the phase through a pause, and gives the resumed clock a new key", () => {
    const before = play(intro, question(1));
    const paused = fold(before, msg({ case: "paused", value: { seconds: 7 } }))!;
    expect(paused).toMatchObject({ paused: true, pausedSeconds: 7, phaseKey: before.phaseKey });
    const resumed = fold(paused, msg({ case: "resumed", value: { seconds: 7 } }))!;
    expect(resumed).toMatchObject({ paused: false, seconds: 7, phaseKey: before.phaseKey });
    expect(resumed.clockKey).not.toBe(before.clockKey);
  });

  it("moves the runners from where they were, and the body with the thief", () => {
    const start = play(
      intro,
      { case: "escapeIntro", value: { runners: runners(["p1", true, 14], ["p2", false, 17]), length: 20, seconds: 8 } },
      { case: "escapeQuestion", value: { turn: 1, runners: runners(["p1", true, 14], ["p2", false, 17]), dark: 21, seconds: 15 } },
    );
    // Nobody moves while the options are up.
    expect(trackOf(start).runners).toEqual(trackOf(start).before);

    const v = fold(start, msg({ case: "escapeResults", value: { turn: 1, runners: runners(["p1", false, 14], ["p2", true, 14]), dark: 19 } }))!;
    expect(isAlive(v, "p2")).toBe(true);
    expect(isAlive(v, "p1")).toBe(false);
    const track = trackOf(v);
    expect(track.before[1].distance).toBe(17);
    expect(track.runners[1].distance).toBe(14);
    expect(track).toMatchObject({ darkBefore: 21, dark: 19, length: 20 });
  });
});

describe("options", () => {
  it("survive the trip through the lobby", () => {
    const o = { maxRounds: 12, questionSeconds: 10, disabled: [Challenge.SKETCH, Challenge.QUIP] };
    expect(decodeStartOptions(encodeStartOptions(o))).toEqual(o);
  });

  it.each(["", "not json", "{}", '{"maxRounds": 4000}'])("fall back to the defaults for %j", (json) => {
    expect(decodeStartOptions(json)).toEqual(DEFAULT_MATCH_OPTIONS);
  });
});

describe("rules", () => {
  it("names every challenge differently", () => {
    expect(new Set(CHALLENGES.map(challengeName)).size).toBe(CHALLENGES.length);
  });

  it("promises longer games for more rounds", () => {
    const at = (maxRounds: number) => minutesFor({ ...DEFAULT_MATCH_OPTIONS, maxRounds });
    expect(at(6)).toBeLessThan(at(9));
    expect(at(9)).toBeLessThan(at(12));
    expect(at(9)).toBeGreaterThanOrEqual(10);
    expect(at(9)).toBeLessThanOrEqual(15);
  });
});
