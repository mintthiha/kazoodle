// What a phone or the main screen shows in Friendprint, as a pure fold over
// the server's messages: the current view plus one message gives the next
// view. No React and no socket, so every transition is testable on its own,
// and a reconnecting phone rebuilds its screen just by folding the replayed
// messages again.
//
// The phone and the main screen fold the same stream. The main screen simply
// never receives the private messages ("Your…"), so those fields stay empty.

import type {
  DefencePhase,
  FinalResult,
  FriendprintServerMessage,
  Leaderboard,
  PlayerProgress,
  Role,
  RoleReveal,
  RolesPhase,
  RoundRecap,
  ThemeVotePhase,
  TieResult,
  TieVotePhase,
} from "./gen/friendprint_pb";

export type Stage =
  | "theme"
  | "roles"
  | "assign"
  | "reveal"
  | "defence"
  | "tieVote"
  | "verdict"
  | "recap"
  | "standings"
  | "final";

export interface View {
  /** The round being played, as its theme vote announced it: its number, the
   * themes on offer and who is taking part. */
  round: ThemeVotePhase;
  stage: Stage;
  /** Seconds on the current phase's clock, and a key that changes whenever a
   * new clock starts, for useCountdown. */
  seconds: number;
  clockKey: string;

  /** Who the current phase is waiting on, and whether each is done. */
  progress: PlayerProgress[];

  myThemeVote: string | null;
  /** The chosen theme and its roles, once the vote is over. */
  roles: RolesPhase | null;

  /** This phone's ballot as the server holds it: role id -> player id. */
  ballot: Record<string, string>;
  locked: boolean;

  /** The role being revealed. */
  reveal: RoleReveal | null;
  /** The tie-break for that role, when it has one. */
  defence: DefencePhase | null;
  myDefence: string | null;
  tieVote: TieVotePhase | null;
  myTieVote: string | null;
  verdict: TieResult | null;

  recap: RoundRecap | null;
  leaderboard: Leaderboard | null;
  /** The latest leaderboard of the match, kept across rounds so a phone can
   * show its score at any time. */
  standings: Leaderboard | null;
  final: FinalResult | null;
}

/** The fresh view a round opens with. Only the standings carry over. */
function opening(round: ThemeVotePhase, prev: View | null): View {
  return {
    round,
    stage: "theme",
    seconds: round.seconds,
    clockKey: `${round.round}:theme`,
    progress: [],
    myThemeVote: null,
    roles: null,
    ballot: {},
    locked: false,
    reveal: null,
    defence: null,
    myDefence: null,
    tieVote: null,
    myTieVote: null,
    verdict: null,
    recap: null,
    leaderboard: null,
    standings: prev?.standings ?? null,
    final: null,
  };
}

/** Apply one server message. Before the first round there is nothing to show,
 * so anything else is ignored until one arrives. */
export function fold(view: View | null, msg: FriendprintServerMessage): View | null {
  const body = msg.body;
  if (body.case === "themeVotePhase") return opening(body.value, view);
  if (view === null) return null;

  const r = view.round.round;
  switch (body.case) {
    case "yourThemeVote":
      return { ...view, myThemeVote: body.value.themeId };

    case "progress":
      return { ...view, progress: body.value.players };

    case "rolesPhase":
      return {
        ...view,
        stage: "roles",
        seconds: body.value.seconds,
        clockKey: `${r}:roles`,
        roles: body.value,
        progress: [],
      };

    case "assignPhase":
      return { ...view, stage: "assign", seconds: body.value.seconds, clockKey: `${r}:assign`, progress: [] };
    case "yourBallot":
      return { ...view, ballot: body.value.assignments, locked: body.value.locked };

    case "roleReveal":
      // A new role: whatever tie-break the last one had is over.
      return {
        ...view,
        stage: "reveal",
        seconds: body.value.seconds,
        clockKey: `${r}:reveal:${body.value.index}`,
        reveal: body.value,
        defence: null,
        myDefence: null,
        tieVote: null,
        myTieVote: null,
        verdict: null,
        progress: [],
      };

    case "defencePhase":
      // Sudden death is a second defence for the same role, so it needs its
      // own clock key and a clean slate.
      return {
        ...view,
        stage: "defence",
        seconds: body.value.seconds,
        clockKey: `${r}:defence:${view.reveal?.index ?? 0}:${body.value.suddenDeath}`,
        defence: body.value,
        myDefence: null,
        tieVote: null,
        myTieVote: null,
        progress: [],
      };
    case "yourDefence":
      return { ...view, myDefence: body.value.word };

    case "tieVotePhase":
      return {
        ...view,
        stage: "tieVote",
        seconds: body.value.seconds,
        clockKey: `${r}:tieVote:${view.reveal?.index ?? 0}:${body.value.suddenDeath}`,
        tieVote: body.value,
        myTieVote: null,
        progress: [],
      };
    case "yourTieVote":
      return { ...view, myTieVote: body.value.playerId };

    case "tieResult":
      return {
        ...view,
        stage: "verdict",
        seconds: body.value.seconds,
        clockKey: `${r}:verdict:${view.reveal?.index ?? 0}`,
        verdict: body.value,
      };

    case "roundRecap":
      return { ...view, stage: "recap", seconds: body.value.seconds, clockKey: `${r}:recap`, recap: body.value };

    case "leaderboard":
      return {
        ...view,
        stage: "standings",
        seconds: body.value.seconds,
        clockKey: `${r}:standings`,
        leaderboard: body.value,
        standings: body.value,
      };

    case "finalResult":
      return { ...view, stage: "final", seconds: 0, clockKey: "final", final: body.value };

    default:
      return view;
  }
}

/** Whether this player is taking part in the current round. A phone that
 * joined the room after the match started only watches. */
export function isPlaying(view: View, selfId: string): boolean {
  return view.round.playerIds.includes(selfId);
}

/** Whether a player the current phase waits on is done. */
export function isDone(view: View, playerId: string): boolean {
  return view.progress.find((p) => p.playerId === playerId)?.done ?? false;
}

/** Whether the current phase is waiting on this player at all. */
export function isWaitedOn(view: View, playerId: string): boolean {
  return view.progress.some((p) => p.playerId === playerId);
}

/** One of this round's roles, by id. */
export function roleOf(view: View, roleId: string): Role | undefined {
  return view.roles?.roles.find((role) => role.id === roleId);
}
