import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import { ContentFilter, MeltdownServerMessageSchema, RoundKind, StartOptionsSchema, type MeltdownServerMessage } from "./gen/meltdown_pb";
import { DEFAULT_MATCH_OPTIONS, decodeStartOptions, encodeStartOptions } from "./messages";
import { columnsFor } from "./parts/layout";
import { meltdownRules, minutesFor } from "./rules";
import { fold, isDone, isPlaying, roundName, type View } from "./view";
import { toJsonString } from "@bufbuild/protobuf";

type Body = MessageInitShape<typeof MeltdownServerMessageSchema>["body"];

const msg = (body: Body): MeltdownServerMessage => create(MeltdownServerMessageSchema, { body });

const intro = (round: number, kind = RoundKind.TEXT, doubled = false) =>
  msg({ case: "roundIntro", value: { round, rounds: 4, kind, doubled, seconds: 5, playerIds: ["p1", "p2", "p3"] } });

const scenario = { id: "social-hashtag", site: "Chirpr", instruction: "Add a hashtag", maxLength: 40 };

const play = (...msgs: MeltdownServerMessage[]): View | null => msgs.reduce<View | null>(fold, null);

describe("fold", () => {
  it("ignores everything before the first round", () => {
    expect(play(msg({ case: "voteProgress", value: { voted: 1, total: 3 } }))).toBeNull();
  });

  it("walks a text round, collecting this phone's own part", () => {
    let v = play(intro(1));
    expect(v).toMatchObject({ stage: "intro", clockKey: "1:intro" });
    expect(isPlaying(v!, "p2")).toBe(true);
    expect(isPlaying(v!, "late")).toBe(false);

    v = fold(v, msg({ case: "answerPhase", value: { round: 1, seconds: 60, maxLength: 120 } }));
    v = fold(v, msg({ case: "yourQuestion", value: { text: "What's in the box?" } }));
    expect(v).toMatchObject({ stage: "answer", seconds: 60, maxLength: 120, question: "What's in the box?", myAnswer: null });
    v = fold(v, msg({ case: "yourAnswer", value: { text: "my socks" } }));
    v = fold(v, msg({ case: "phaseProgress", value: { players: [{ playerId: "p1", done: true }] } }));
    expect(v?.myAnswer).toBe("my socks");
    expect(isDone(v!, "p1")).toBe(true);
    expect(isDone(v!, "p2")).toBe(false);

    v = fold(v, msg({ case: "shufflePhase", value: { round: 1, seconds: 4 } }));
    expect(v).toMatchObject({ stage: "shuffle", clockKey: "1:shuffle" });

    v = fold(v, msg({ case: "twistPhase", value: { round: 1, seconds: 75 } }));
    // A new phase clears who was done with the last.
    expect(v?.progress).toEqual([]);
    v = fold(v, msg({ case: "yourTask", value: { scenario, answer: "I nap at work" } }));
    v = fold(v, msg({ case: "yourTwist", value: { text: "#Fired" } }));
    expect(v).toMatchObject({ stage: "twist", myTwist: "#Fired" });
    expect(v?.task?.answer).toBe("I nap at work");

    v = fold(
      v,
      msg({
        case: "votePhase",
        value: { round: 1, seconds: 30, posts: [{ id: "A", scenario, answer: "x", twist: "y" }, { id: "B", scenario, answer: "z", twist: "w" }] },
      }),
    );
    v = fold(v, msg({ case: "yourBallot", value: { ownPostId: "B" } }));
    v = fold(v, msg({ case: "voteProgress", value: { voted: 1, total: 3 } }));
    v = fold(v, msg({ case: "yourVote", value: { postId: "A" } }));
    expect(v).toMatchObject({ stage: "vote", ownPost: "B", myVote: "A", voted: 1, voters: 3 });
    expect(v?.posts.map((p) => p.id)).toEqual(["A", "B"]);

    v = fold(v, msg({ case: "roundResults", value: { round: 1, seconds: 9, multiplier: 1, results: [] } }));
    expect(v?.stage).toBe("results");

    v = fold(
      v,
      msg({ case: "leaderboard", value: { round: 1, rounds: 4, seconds: 8, standings: [{ playerId: "p1", score: 250, delta: 250, rank: 1 }] } }),
    );
    expect(v?.stage).toBe("standings");

    // The next round starts clean but keeps the scores.
    v = fold(v, intro(2));
    expect(v).toMatchObject({ stage: "intro", myAnswer: null, myTwist: null, myVote: null, task: null, posts: [] });
    expect(v?.standings?.standings[0].score).toBe(250);
  });

  it("walks the picture round's pick", () => {
    let v = play(intro(4, RoundKind.PICTURE, true));
    v = fold(v, msg({ case: "pickPhase", value: { round: 4, seconds: 25 } }));
    v = fold(v, msg({ case: "yourPictures", value: { pictures: [{ id: "cat-chair" }, { id: "dog-shades" }] } }));
    v = fold(v, msg({ case: "yourPick", value: { pictureId: "dog-shades" } }));
    expect(v).toMatchObject({ stage: "pick", myPick: "dog-shades", clockKey: "4:pick" });
    expect(v?.intro.doubled).toBe(true);
  });

  it("ends on the final screen", () => {
    const v = play(intro(1), msg({ case: "finalResult", value: { winnerIds: ["p2"], endedEarly: true } }));
    expect(v).toMatchObject({ stage: "final", seconds: 0 });
    expect(v?.final?.winnerIds).toEqual(["p2"]);
  });
});

describe("roundName", () => {
  it.each([
    [1, false, "checkIn"],
    [2, false, "outOfContext"],
    [3, false, "disaster"],
    [4, false, "meltdown"],
    [3, true, "finalUpload"],
    [4, true, "finalUpload"],
  ] as const)("round %i, picture %s is %s", (round, picture, want) => {
    const v = play(intro(round))!;
    expect(roundName(v.intro, picture)).toBe(want);
  });
});

describe("start options", () => {
  it("round-trips every setting", () => {
    const o = { rounds: 3 as const, pictureRound: false, family: true, answerSeconds: 45, twistSeconds: 100, voteSeconds: 20 };
    expect(decodeStartOptions(encodeStartOptions(o))).toEqual(o);
  });

  it("decodes nonsense to the defaults", () => {
    expect(decodeStartOptions("")).toEqual(DEFAULT_MATCH_OPTIONS);
    expect(decodeStartOptions("{not json")).toEqual(DEFAULT_MATCH_OPTIONS);
  });

  it("puts a clock that is not a preset back on the default", () => {
    const json = toJsonString(
      StartOptionsSchema,
      create(StartOptionsSchema, { rounds: 4, answerSeconds: 37, content: ContentFilter.UNRESTRICTED }),
    );
    expect(decodeStartOptions(json).answerSeconds).toBe(60);
  });

  it("explains the picture round only when it is on", () => {
    expect(meltdownRules(encodeStartOptions(DEFAULT_MATCH_OPTIONS))).toContain("md.rule.picture");
    expect(meltdownRules(encodeStartOptions({ ...DEFAULT_MATCH_OPTIONS, pictureRound: false }))).toContain("md.rule.double");
  });

  // The spec aims for 15 to 20 minutes, but its own default clocks add up to
  // less. These pin what the lobby tells people, so it stays honest.
  it("estimates the default match at about 10 to 15 minutes, the longest clocks at 15 or more", () => {
    for (const players of [3, 8, 12]) {
      const m = minutesFor(DEFAULT_MATCH_OPTIONS, players);
      expect(m).toBeGreaterThanOrEqual(9);
      expect(m).toBeLessThanOrEqual(15);
    }
    const longest = { ...DEFAULT_MATCH_OPTIONS, answerSeconds: 90, twistSeconds: 100, voteSeconds: 45 };
    expect(minutesFor(longest, 8)).toBeGreaterThanOrEqual(15);
  });
});

describe("columnsFor", () => {
  it.each([
    [1, 1],
    [2, 2],
    [3, 2],
    [4, 2],
    [6, 3],
    [9, 3],
    [12, 4],
  ])("%i posts get %i columns", (n, cols) => {
    expect(columnsFor(n)).toBe(cols);
  });
});
