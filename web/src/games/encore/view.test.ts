import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import { Advantage, ContestantSchema, EncoreServerMessageSchema, RoundKind, ScoreReason } from "./gen/encore_pb";
import { decodeStartOptions, encodeStartOptions } from "./messages";
import { minutesFor } from "./rules";
import { authorOf, fold, isDone, isPlaying, isWaitedOn, promptFor, stageName, targetsFor, type View } from "./view";

type Body = MessageInitShape<typeof EncoreServerMessageSchema>["body"];

const msg = (body: Body) => create(EncoreServerMessageSchema, { body });

/** Folds a list of messages from nothing, as a phone joining a season does. */
function play(...bodies: Body[]): View | null {
  return bodies.reduce<View | null>((view, body) => fold(view, msg(body)), null);
}

const casting: Body = {
  case: "castingPhase",
  value: {
    seconds: 45,
    playerIds: ["ana", "ben", "cleo"],
    tags: ["Karaoke Legend", "Sleepwalker"],
    looks: [{ id: "crown", emoji: "👑" }],
    maxTagLength: 32,
    rounds: 5,
  },
};

const contestant = (playerId: string, nameFormat = "{name}", look = "👑") => ({ playerId, nameFormat, tag: "Spy", look, version: 1 });

const cast: Body = {
  case: "castReveal",
  value: { seconds: 7, contestants: [contestant("ana"), contestant("ben"), contestant("cleo")] },
};

const intro = (round: number, kind = RoundKind.PREMIERE, extra: Record<string, unknown> = {}): Body => ({
  case: "roundIntro",
  value: { round, rounds: 5, kind, seconds: 7, prompt: "Why are you here?", maxLength: 100, playerIds: ["ana", "ben", "cleo"], ...extra },
});

const answers: Body = {
  case: "answersPhase",
  value: {
    seconds: 10,
    answers: [
      { id: "a1", text: "for the snacks" },
      { id: "a2", text: "" },
      { id: "a3", text: "revenge" },
    ],
  },
};

describe("fold", () => {
  it("shows nothing until casting opens", () => {
    expect(play(intro(1))).toBeNull();
  });

  it("follows a round from casting to the re-entry", () => {
    let v = play(
      casting,
      { case: "yourScore", value: { score: 5, delta: 5, reason: ScoreReason.START } },
      { case: "yourProfile", value: { tag: "Spy", lookId: "crown" } },
      { case: "progress", value: { players: [{ playerId: "ana", done: true }, { playerId: "ben" }] } },
    )!;
    expect(v.stage).toBe("casting");
    expect(v.myScore?.score).toBe(5);
    expect(v.myProfile?.tag).toBe("Spy");
    expect(isWaitedOn(v, "ben")).toBe(true);
    expect(isDone(v, "ana")).toBe(true);
    expect(isDone(v, "ben")).toBe(false);

    v = play(casting, cast, intro(1))!;
    expect(v.stage).toBe("intro");
    expect(Object.keys(v.cast)).toEqual(["ana", "ben", "cleo"]);
    expect(v.progress).toEqual([]);

    v = [
      { case: "writePhase", value: { seconds: 60 } },
      { case: "yourAnswer", value: { text: "hello" } },
      answers,
      { case: "yourEntry", value: { answerId: "a1" } },
      { case: "votePhase", value: { seconds: 25 } },
      { case: "yourVote", value: { answerId: "a3" } },
    ].reduce<View>((view, body) => fold(view, msg(body as Body))!, v);
    expect(v.stage).toBe("vote");
    expect(v.myAnswer).toBe("hello");
    expect(v.myEntry).toBe("a1");
    expect(v.myVote).toBe("a3");
    // The anonymous answers say nothing about their authors yet.
    expect(authorOf(v, "a3")).toBe("");

    v = fold(v, msg({
      case: "challengeResult",
      value: {
        seconds: 12,
        results: [
          { answerId: "a1", authorId: "ana", votes: 0 },
          { answerId: "a3", authorId: "cleo", votes: 2 },
        ],
        winnerIds: ["cleo"],
        advantage: Advantage.IMMUNITY,
      },
    }))!;
    expect(v.stage).toBe("result");
    expect(authorOf(v, "a3")).toBe("cleo");

    v = fold(v, msg({ case: "eliminationVotePhase", value: { seconds: 25, candidateIds: ["ana", "ben", "cleo"], protectedIds: ["cleo"] } }))!;
    v = fold(v, msg({ case: "yourEliminationVote", value: { playerId: "ben" } }))!;
    expect(v.myElimVote).toBe("ben");
    const firstKey = v.clockKey;

    // A runoff is the same phase with a new clock and a fresh vote.
    v = fold(v, msg({ case: "eliminationVotePhase", value: { seconds: 20, candidateIds: ["ana", "ben"], runoff: true } }))!;
    expect(v.stage).toBe("elimVote");
    expect(v.clockKey).not.toBe(firstKey);
    expect(v.myElimVote).toBeNull();

    v = fold(v, msg({ case: "eliminationResult", value: { seconds: 10, eliminatedId: "ben", tallies: [{ playerId: "ben", votes: 2 }] } }))!;
    expect(v.stage).toBe("elimResult");

    v = fold(v, msg({
      case: "reentry",
      value: { seconds: 12, playerId: "ben", goodbye: "bye", before: contestant("ben"), after: contestant("ben", "Turbo {name}", "🦄") },
    }))!;
    expect(v.stage).toBe("reentry");
    expect(v.cast.ben.nameFormat).toBe("Turbo {name}");
    expect(v.cast.ana.nameFormat).toBe("{name}");
  });

  it("clears the round as the next one is introduced, and keeps the cast and score", () => {
    let v = play(casting, cast, { case: "yourScore", value: { score: 7, delta: 2 } }, intro(1), answers, { case: "yourVote", value: { answerId: "a1" } })!;
    v = fold(v, msg(intro(2, RoundKind.CONNECTIONS)))!;
    expect(v.answers).toEqual([]);
    expect(v.myVote).toBeNull();
    expect(v.round?.round).toBe(2);
    expect(v.myScore?.score).toBe(7);
    expect(Object.keys(v.cast)).toHaveLength(3);
  });

  it("a new season starts from scratch", () => {
    const v = play(casting, cast, intro(3), casting)!;
    expect(v.stage).toBe("casting");
    expect(v.cast).toEqual({});
    expect(v.round).toBeNull();
  });
});

describe("names and prompts", () => {
  it("fills a stage name pattern with the player's name", () => {
    const c = create(ContestantSchema, contestant("ana", "{name} (The Real One)"));
    expect(stageName(c, "Ana")).toBe("Ana (The Real One)");
    expect(stageName(undefined, "Ana")).toBe("Ana");
  });

  it("names each writer's own partner in the connections round", () => {
    const v = play(
      casting,
      cast,
      intro(2, RoundKind.CONNECTIONS, {
        prompt: "What did {partner} borrow?",
        pairs: [
          { playerId: "ana", partnerId: "ben" },
          { playerId: "ben", partnerId: "cleo" },
          { playerId: "cleo", partnerId: "ana" },
        ],
      }),
    )!;
    const name = (id: string) => id.toUpperCase();
    expect(promptFor(v, "ana", name, "your partner")).toBe("What did BEN borrow?");
    expect(promptFor(v, "cleo", name, "your partner")).toBe("What did ANA borrow?");
    expect(promptFor(v, "", name, "your partner")).toBe("What did your partner borrow?");
  });

  it("knows who is in the season", () => {
    const v = play(casting)!;
    expect(isPlaying(v, "ana")).toBe(true);
    expect(isPlaying(v, "latecomer")).toBe(false);
  });
});

describe("targetsFor", () => {
  const players = ["ana", "ben", "cleo"];
  it.each([
    [Advantage.BODYGUARD, ["ben", "cleo"]],
    [Advantage.POINT_SWAP, ["ben", "cleo"]],
    [Advantage.VOTE_BLOCK, ["ben", "cleo"]],
    [Advantage.BONUS, ["ana", "ben", "cleo"]],
    [Advantage.VOTE_CANCEL, ["ana", "ben", "cleo"]],
  ])("advantage %s from ana", (adv, want) => {
    expect(targetsFor(adv, "ana", players)).toEqual(want);
  });
});

describe("options", () => {
  it("round-trips, and falls back to the default on anything odd", () => {
    expect(decodeStartOptions(encodeStartOptions({ pace: 150 }))).toEqual({ pace: 150 });
    expect(decodeStartOptions("")).toEqual({ pace: 100 });
    expect(decodeStartOptions("{oops")).toEqual({ pace: 100 });
    expect(decodeStartOptions('{"pacePercent":42}')).toEqual({ pace: 100 });
  });

  it("estimates a longer season for a slower pace and a bigger table", () => {
    const base = minutesFor({ pace: 100 }, 6);
    expect(base).toBeGreaterThanOrEqual(12);
    expect(base).toBeLessThanOrEqual(25);
    expect(minutesFor({ pace: 150 }, 6)).toBeGreaterThan(base);
    expect(minutesFor({ pace: 100 }, 12)).toBeGreaterThan(base);
  });
});
