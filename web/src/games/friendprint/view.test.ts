import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import { FriendprintServerMessageSchema, TieOutcome } from "./gen/friendprint_pb";
import { fold, isDone, isPlaying, isWaitedOn, roleOf, type View } from "./view";

type Body = MessageInitShape<typeof FriendprintServerMessageSchema>["body"];

const msg = (body: Body) => create(FriendprintServerMessageSchema, { body });

/** Folds a list of messages from nothing, as a phone joining a match does. */
function play(...bodies: Body[]): View | null {
  return bodies.reduce<View | null>((view, body) => fold(view, msg(body)), null);
}

const themeVote = (round = 1): Body => ({
  case: "themeVotePhase",
  value: {
    round,
    rounds: 3,
    seconds: 20,
    themes: [
      { id: "trip", name: "Group Trip" },
      { id: "guild", name: "Fantasy Guild" },
      { id: "office", name: "The Office Survival Kit" },
    ],
    playerIds: ["ana", "ben", "cleo"],
  },
});

const roles: Body = {
  case: "rolesPhase",
  value: {
    round: 1,
    seconds: 9,
    theme: { id: "trip", name: "Group Trip" },
    roles: [
      { id: "navigator", name: "The Navigator" },
      { id: "lost", name: "The Lost One" },
      { id: "dj", name: "The Road DJ" },
    ],
  },
};

const reveal = (index: number, value: Record<string, unknown> = {}): Body => ({
  case: "roleReveal",
  value: { round: 1, seconds: 8, index, total: 3, roleId: "navigator", ...value },
});

describe("fold", () => {
  it("shows nothing until a round opens", () => {
    expect(play({ case: "progress", value: {} })).toBeNull();
  });

  it("opens a round on its theme vote", () => {
    const view = play(themeVote())!;
    expect(view.stage).toBe("theme");
    expect(view.round.themes).toHaveLength(3);
    expect(view.seconds).toBe(20);
    expect(isPlaying(view, "ben")).toBe(true);
    expect(isPlaying(view, "latecomer")).toBe(false);
  });

  it("keeps this phone's theme vote and who is still choosing", () => {
    const view = play(
      themeVote(),
      { case: "yourThemeVote", value: { themeId: "guild" } },
      { case: "progress", value: { players: [{ playerId: "ana", done: true }, { playerId: "ben" }] } },
    )!;
    expect(view.myThemeVote).toBe("guild");
    expect(isDone(view, "ana")).toBe(true);
    expect(isDone(view, "ben")).toBe(false);
    expect(isWaitedOn(view, "ben")).toBe(true);
    expect(isWaitedOn(view, "cleo")).toBe(false);
  });

  it("holds the server's copy of the ballot, the latest one winning", () => {
    const view = play(
      themeVote(),
      roles,
      { case: "assignPhase", value: { round: 1, seconds: 60 } },
      { case: "yourBallot", value: { assignments: { navigator: "ben" } } },
      { case: "yourBallot", value: { assignments: { navigator: "ben", lost: "ana" } } },
    )!;
    expect(view.stage).toBe("assign");
    expect(view.ballot).toEqual({ navigator: "ben", lost: "ana" });
    expect(view.locked).toBe(false);
    expect(roleOf(view, "lost")?.name).toBe("The Lost One");

    const locked = fold(view, msg({ case: "yourBallot", value: { assignments: view.ballot, locked: true } }))!;
    expect(locked.locked).toBe(true);
  });

  it("gives every reveal, and every lap of a tie-break, its own clock", () => {
    const keys: string[] = [];
    let view = play(themeVote(), roles);
    for (const body of [
      reveal(1, { tiedIds: ["ana", "ben"] }),
      { case: "defencePhase", value: { seconds: 25, candidateIds: ["ana", "ben"] } },
      { case: "tieVotePhase", value: { seconds: 20, voterIds: ["cleo"] } },
      { case: "defencePhase", value: { seconds: 25, candidateIds: ["ana", "ben"], suddenDeath: true } },
      { case: "tieVotePhase", value: { seconds: 20, voterIds: ["cleo"], suddenDeath: true } },
      { case: "tieResult", value: { seconds: 7, winnerId: "ana", outcome: TieOutcome.CHANCE } },
      reveal(2, { winnerId: "cleo" }),
    ] as Body[]) {
      view = fold(view, msg(body));
      keys.push(view!.clockKey);
    }
    expect(new Set(keys).size).toBe(keys.length);
  });

  it("clears a tie-break when the next role is revealed", () => {
    const view = play(
      themeVote(),
      roles,
      reveal(1, { tiedIds: ["ana", "ben"] }),
      { case: "defencePhase", value: { seconds: 25, candidateIds: ["ana", "ben"] } },
      { case: "yourDefence", value: { word: "maps" } },
      { case: "tieVotePhase", value: { seconds: 20, voterIds: ["cleo"] } },
      { case: "yourTieVote", value: { playerId: "ana" } },
      { case: "tieResult", value: { seconds: 7, winnerId: "ana", outcome: TieOutcome.VOTE, bonus: 2 } },
    )!;
    expect(view.stage).toBe("verdict");
    expect(view.myDefence).toBe("maps");
    expect(view.myTieVote).toBe("ana");
    expect(view.verdict?.bonus).toBe(2);

    const next = fold(view, msg(reveal(2, { winnerId: "cleo" })))!;
    expect(next.stage).toBe("reveal");
    expect(next.defence).toBeNull();
    expect(next.tieVote).toBeNull();
    expect(next.verdict).toBeNull();
    expect(next.myDefence).toBeNull();
    expect(next.myTieVote).toBeNull();
  });

  it("forgets a first defence when sudden death opens", () => {
    const view = play(
      themeVote(),
      roles,
      reveal(1, { tiedIds: ["ana", "ben"] }),
      { case: "defencePhase", value: { seconds: 25, candidateIds: ["ana", "ben"] } },
      { case: "yourDefence", value: { word: "maps" } },
      { case: "tieVotePhase", value: { seconds: 20 } },
      { case: "defencePhase", value: { seconds: 25, candidateIds: ["ana", "ben"], suddenDeath: true } },
    )!;
    expect(view.stage).toBe("defence");
    expect(view.myDefence).toBeNull();
    expect(view.defence?.suddenDeath).toBe(true);
  });

  it("starts the next round clean but keeps the standings", () => {
    const view = play(
      themeVote(),
      { case: "yourThemeVote", value: { themeId: "trip" } },
      roles,
      { case: "yourBallot", value: { assignments: { navigator: "ben" }, locked: true } },
      reveal(1, { winnerId: "ben" }),
      { case: "roundRecap", value: { round: 1, seconds: 9 } },
      { case: "leaderboard", value: { round: 1, rounds: 3, seconds: 8, standings: [{ playerId: "ana", score: 3, rank: 1 }] } },
      themeVote(2),
    )!;
    expect(view.stage).toBe("theme");
    expect(view.round.round).toBe(2);
    expect(view.myThemeVote).toBeNull();
    expect(view.roles).toBeNull();
    expect(view.ballot).toEqual({});
    expect(view.locked).toBe(false);
    expect(view.reveal).toBeNull();
    expect(view.recap).toBeNull();
    expect(view.leaderboard).toBeNull();
    expect(view.standings?.standings[0].score).toBe(3);
  });

  it("ends on the final result, with no clock", () => {
    const view = play(themeVote(), {
      case: "finalResult",
      value: { winnerIds: ["ana"], titles: [{ playerId: "ana", title: "The All-Knowing Navigator" }] },
    })!;
    expect(view.stage).toBe("final");
    expect(view.seconds).toBe(0);
    expect(view.final?.titles[0].title).toBe("The All-Knowing Navigator");
  });
});
