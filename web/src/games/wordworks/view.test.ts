import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import { Category, ScoreReason, WordworksServerMessageSchema, type WordworksServerMessage } from "./gen/wordworks_pb";
import { DEFAULT_MATCH_OPTIONS, decodeStartOptions, encodeStartOptions } from "./messages";
import { minutesFor, roundName, wordworksRules } from "./rules";
import { earnedFrom, fold, isDone, isPlaying, type View } from "./view";

type Body = MessageInitShape<typeof WordworksServerMessageSchema>["body"];

const msg = (body: Body): WordworksServerMessage => create(WordworksServerMessageSchema, { body });

const intro = (round: number, restarts = 0) =>
  msg({
    case: "roundIntro",
    value: { round, rounds: 3, category: Category.INTERVIEW, prompts: 2, seconds: 5, playerIds: ["p1", "p2", "p3"], restarts },
  });

const play = (...msgs: WordworksServerMessage[]): View | null => msgs.reduce<View | null>(fold, null);

describe("fold", () => {
  it("ignores everything before the first round", () => {
    expect(play(msg({ case: "voteProgress", value: { voted: 1, total: 3 } }))).toBeNull();
  });

  it("walks the warm-up, collecting this phone's answers", () => {
    let v = play(intro(1));
    expect(v).toMatchObject({ stage: "intro", phaseKey: "1.0:0:intro" });
    expect(isPlaying(v!, "p2")).toBe(true);
    expect(isPlaying(v!, "late")).toBe(false);

    v = fold(v, msg({ case: "warmupPhase", value: { round: 1, seconds: 90, minWords: 5, maxWords: 30, maxLength: 140 } }));
    v = fold(v, msg({ case: "yourWarmup", value: { prompts: ["Breakfast?", "Hats?"] } }));
    expect(v).toMatchObject({ stage: "warmup", seconds: 90, icebreakers: ["Breakfast?", "Hats?"], responses: [null, null] });
    v = fold(v, msg({ case: "yourResponse", value: { index: 1, text: "a very large hat indeed" } }));
    v = fold(v, msg({ case: "phaseProgress", value: { players: [{ playerId: "p1", done: true }] } }));
    expect(v?.responses).toEqual([null, "a very large hat indeed"]);
    expect(isDone(v!, "p1")).toBe(true);
    expect(isDone(v!, "p2")).toBe(false);
  });

  it("walks a prompt: pool, draft, answer, ballot, vote, results", () => {
    let v = play(
      intro(1),
      msg({ case: "poolPhase", value: { round: 1, seconds: 5, words: ["hat", "toast"] } }),
      msg({ case: "answerPhase", value: { round: 1, promptIndex: 1, prompts: 2, prompt: "Tell us about yourself.", seconds: 75, minTiles: 2, maxTiles: 18, maxHelpers: 4, autoSubmit: true } }),
      msg({ case: "yourPool", value: { tiles: [{ id: "w1", text: "hat" }], helpers: [{ id: "c1", text: "the" }] } }),
      msg({ case: "yourDraft", value: { tileIds: ["w1"] } }),
    );
    expect(v).toMatchObject({ stage: "answer", phaseKey: "1.0:1:answer", draft: ["w1"], words: ["hat", "toast"] });
    expect(v?.pool?.tiles).toHaveLength(1);

    v = fold(v, msg({ case: "yourAnswer", value: { tileIds: ["c1", "w1"], text: "The hat" } }));
    expect(v?.myAnswer?.text).toBe("The hat");

    v = fold(v, msg({ case: "votePhase", value: { round: 1, promptIndex: 1, prompt: "Tell us about yourself.", seconds: 30, answers: [{ id: "A", text: "The hat" }, { id: "B", text: "Toast" }] } }));
    v = fold(v, msg({ case: "yourBallot", value: { ownAnswerId: "A" } }));
    v = fold(v, msg({ case: "voteProgress", value: { voted: 1, total: 3 } }));
    v = fold(v, msg({ case: "yourVote", value: { answerId: "B" } }));
    expect(v).toMatchObject({ stage: "vote", ownAnswer: "A", myVote: "B", voted: 1, voters: 3 });

    v = fold(v, msg({
      case: "promptResults",
      value: {
        round: 1,
        promptIndex: 1,
        prompts: 2,
        seconds: 10,
        ledger: [
          { playerId: "p1", amount: 1, reason: ScoreReason.VOTE },
          { playerId: "p2", amount: 1, reason: ScoreReason.WORDS },
          { playerId: "p1", amount: 3, reason: ScoreReason.WIN },
        ],
      },
    }));
    expect(v?.stage).toBe("results");
    expect(earnedFrom(v!.results, "p1")).toBe(4);
    expect(earnedFrom(v!.results, "p3")).toBe(0);

    // The next prompt clears this one's answer and vote; the pool stays.
    v = fold(v, msg({ case: "answerPhase", value: { round: 1, promptIndex: 2, prompts: 2, prompt: "Strengths?", seconds: 75, minTiles: 2, maxTiles: 18 } }));
    expect(v).toMatchObject({ stage: "answer", myAnswer: null, myVote: null, draft: null, ownAnswer: "" });
    expect(v?.pool?.tiles).toHaveLength(1);
  });

  it("pauses and resumes without changing the phase", () => {
    let v = play(intro(1), msg({ case: "warmupPhase", value: { round: 1, seconds: 90, minWords: 5 } }));
    const { phaseKey, clockKey } = v!;
    v = fold(v, msg({ case: "paused", value: { seconds: 42 } }));
    expect(v).toMatchObject({ paused: true, pausedSeconds: 42, seconds: 0, phaseKey, stage: "warmup" });
    v = fold(v, msg({ case: "resumed", value: { seconds: 42 } }));
    expect(v).toMatchObject({ paused: false, seconds: 42, phaseKey });
    // A new clock, so the countdown restarts from 42.
    expect(v?.clockKey).not.toBe(clockKey);
    // A new phase is never paused.
    v = fold(v, msg({ case: "poolPhase", value: { round: 1, seconds: 5 } }));
    expect(v?.paused).toBe(false);
  });

  it("starts a restarted round afresh, keeping the standings", () => {
    let v = play(intro(1), msg({ case: "leaderboard", value: { round: 1, rounds: 3, seconds: 8, standings: [{ playerId: "p1", score: 5, rank: 1 }] } }));
    v = fold(v, msg({ case: "warmupPhase", value: { round: 1, seconds: 90 } }));
    v = fold(v, intro(1, 1));
    expect(v).toMatchObject({ stage: "intro", phaseKey: "1.1:0:intro", icebreakers: [] });
    expect(v?.standings?.standings[0].score).toBe(5);
  });
});

describe("options", () => {
  it("round-trips through the wire", () => {
    const o = { ...DEFAULT_MATCH_OPTIONS, promptsPerRound: 3, family: true, consumeTiles: true, tieBonus: false, winBonus: 5, helpers: false };
    expect(decodeStartOptions(encodeStartOptions(o))).toEqual(o);
  });

  it("falls back to the defaults on nonsense", () => {
    expect(decodeStartOptions("")).toEqual(DEFAULT_MATCH_OPTIONS);
    expect(decodeStartOptions("{not json")).toEqual(DEFAULT_MATCH_OPTIONS);
    expect(decodeStartOptions('{"poolSize": 17}').poolSize).toBe(DEFAULT_MATCH_OPTIONS.poolSize);
  });

  it("sends the defaults as zero values the server reads as its own", () => {
    expect(JSON.parse(encodeStartOptions(DEFAULT_MATCH_OPTIONS))).not.toHaveProperty("noHelperWords");
  });
});

describe("rules", () => {
  it("only lists word and team points when they are on", () => {
    expect(wordworksRules(encodeStartOptions(DEFAULT_MATCH_OPTIONS))).toContain("ww.rule.words");
    const off = wordworksRules(encodeStartOptions({ ...DEFAULT_MATCH_OPTIONS, wordCredit: false, teamBonus: false }));
    expect(off).not.toContain("ww.rule.words");
    expect(off).not.toContain("ww.rule.team");
  });

  it("estimates a default match at about the spec's 15 to 20 minutes", () => {
    const m = minutesFor(DEFAULT_MATCH_OPTIONS, 6);
    expect(m).toBeGreaterThanOrEqual(12);
    expect(m).toBeLessThanOrEqual(20);
  });

  it("names each round after its category", () => {
    expect(roundName(Category.INTERVIEW)).toBe("interview");
    expect(roundName(Category.OFFICE)).toBe("office");
    expect(roundName(Category.PITCH)).toBe("pitch");
  });
});
