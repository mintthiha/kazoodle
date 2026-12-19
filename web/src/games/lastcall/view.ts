// What a phone or the main screen shows in Last Call, as a pure fold over the
// server's messages: the current view plus one message gives the next view.
// No React and no socket, so every transition is testable on its own, and a
// reconnecting phone rebuilds its screen just by folding the replayed
// messages again.
//
// The phone and the main screen fold the same stream. The main screen simply
// never receives the private messages ("Your…"), so those fields stay empty.

import type {
  EscapeIntro,
  EscapeQuestion,
  EscapeResults,
  FloorIntro,
  FloorMove,
  FloorReveal,
  FloorStep,
  GameOver,
  LastcallServerMessage,
  MatchIntro,
  QuestionPhase,
  QuestionReveal,
  RoundResults,
  Runner,
  Standing,
  YourSum,
} from "./gen/lastcall_pb";

/** A phase, with the message that opened it. Switching on `stage.name` tells
 * TypeScript which message `stage.msg` is. */
export type Stage =
  | { name: "intro"; msg: MatchIntro }
  | { name: "question"; msg: QuestionPhase }
  | { name: "reveal"; msg: QuestionReveal }
  | { name: "floorIntro"; msg: FloorIntro }
  | { name: "floor"; msg: FloorStep }
  | { name: "floorReveal"; msg: FloorReveal }
  | { name: "results"; msg: RoundResults }
  | { name: "escapeIntro"; msg: EscapeIntro }
  | { name: "escape"; msg: EscapeQuestion }
  | { name: "escapeResults"; msg: EscapeResults }
  | { name: "over"; msg: GameOver };

export type StageName = Stage["name"];

export interface View {
  /** Everyone dealt into the match, in join order. */
  playerIds: string[];
  /** Who has a body right now. Everyone else in playerIds is a ghost. */
  alive: string[];
  stage: Stage;
  /** Which phase this is. It does not change when the clock is paused and
   * resumed, so a screen keyed by it keeps what the player was doing. */
  phaseKey: string;
  /** Seconds on the current clock, and a key that changes whenever a new
   * clock starts (a resume included), for useCountdown. */
  seconds: number;
  clockKey: string;
  /** The host has stopped the clock, with this much left on it. */
  paused: boolean;
  pausedSeconds: number;
  /** How many times the clock has been resumed this match; part of clockKey. */
  resumes: number;

  round: number;
  maxRounds: number;
  /** Who has acted in the current phase, and who it is waiting on. */
  done: string[];
  waiting: string[];

  /** The question being answered or revealed. */
  question: QuestionPhase | null;
  /** The latest leaderboard, kept across rounds so a phone can show its money
   * at any time. */
  standings: Standing[];
  /** Where everyone was before the latest turn of the Escape, so the track
   * can move them from there. */
  before: Runner[];
  /** Where the dark was then, in spaces from the exit. */
  darkBefore: number;
  /** The length of the corridor. */
  trackLength: number;

  // ── private to this phone, cleared as each phase or step begins ──
  myPick: number | null;
  myMove: FloorMove | null;
  /** Who this phone bet will die: "" for nobody, null for no bet. */
  myBet: string | null;
  mySum: YourSum | null;
  myEntry: string;
  mySelection: number[] | null;
}

const NOTHING_PRIVATE = { myPick: null, myMove: null, myBet: null, mySum: null, myEntry: "", mySelection: null } as const;

/** The view moved into a new phase: a new key, a fresh clock, no pause, and
 * nothing this phone did in the last one. */
function enter(view: View, stage: Stage, where: string, seconds: number): View {
  const phaseKey = `${stage.name}:${where}`;
  return {
    ...view,
    ...NOTHING_PRIVATE,
    stage,
    phaseKey,
    seconds,
    clockKey: `${phaseKey}:${view.resumes}`,
    paused: false,
    pausedSeconds: 0,
    done: [],
    waiting: [],
  };
}

const bodyOf = (runners: Runner[]) => runners.filter((r) => r.alive).map((r) => r.playerId);

/** Apply one server message. Before the match opens there is nothing to show,
 * so anything else is ignored until it does. */
export function fold(view: View | null, msg: LastcallServerMessage): View | null {
  const body = msg.body;
  if (body.case === "matchIntro") {
    const m = body.value;
    const blank: View = {
      ...NOTHING_PRIVATE,
      playerIds: m.playerIds,
      alive: m.playerIds,
      stage: { name: "intro", msg: m },
      phaseKey: "",
      seconds: 0,
      clockKey: "",
      paused: false,
      pausedSeconds: 0,
      resumes: view?.resumes ?? 0,
      round: 0,
      maxRounds: m.maxRounds,
      done: [],
      waiting: [],
      question: null,
      standings: [],
      before: [],
      darkBefore: 0,
      trackLength: 0,
    };
    return enter(blank, blank.stage, "0", m.seconds);
  }
  if (view === null) return null;
  const round = String(view.round);

  switch (body.case) {
    case "questionPhase": {
      const m = body.value;
      return { ...enter(view, { name: "question", msg: m }, String(m.round), m.seconds), question: m, round: m.round };
    }
    case "progress":
      return { ...view, done: body.value.doneIds, waiting: body.value.waitingIds };
    case "yourPick":
      return { ...view, myPick: body.value.answer };
    case "questionReveal": {
      const next = enter(view, { name: "reveal", msg: body.value }, round, body.value.seconds);
      return { ...next, myPick: view.myPick };
    }

    case "floorIntro":
      return enter(view, { name: "floorIntro", msg: body.value }, `${round}:${body.value.reason}`, body.value.seconds);
    case "floorStep":
      return enter(view, { name: "floor", msg: body.value }, `${round}:${body.value.challenge}:${body.value.step}`, body.value.seconds);
    case "yourMove": {
      const move = body.value.move;
      if (move?.move.case === "bet") return { ...view, myBet: move.move.value };
      return { ...view, myMove: move ?? null };
    }
    case "yourSum":
      return { ...view, mySum: body.value };
    case "yourEntry":
      return { ...view, myEntry: body.value.entryId };
    case "floorReveal": {
      const m = body.value;
      const died = m.results.filter((r) => r.died).map((r) => r.playerId);
      const next = enter(view, { name: "floorReveal", msg: m }, `${round}:${m.reason}`, m.seconds);
      return { ...next, alive: view.alive.filter((id) => !died.includes(id)) };
    }

    case "roundResults": {
      const m = body.value;
      // A Showdown has results of its own, in the same round: the leaderboard
      // before it and the one after are two phases.
      const next = enter(view, { name: "results", msg: m }, `${m.round}:${view.phaseKey}`, m.seconds);
      return { ...next, standings: m.standings, alive: m.standings.filter((s) => s.alive).map((s) => s.playerId) };
    }

    case "escapeIntro": {
      const m = body.value;
      const next = enter(view, { name: "escapeIntro", msg: m }, "", m.seconds);
      return { ...next, trackLength: m.length, before: m.runners, darkBefore: m.length + 1, alive: bodyOf(m.runners) };
    }
    case "escapeQuestion": {
      const m = body.value;
      const next = enter(view, { name: "escape", msg: m }, String(m.turn), m.seconds);
      return { ...next, before: m.runners, darkBefore: m.dark, alive: bodyOf(m.runners) };
    }
    case "yourSelection":
      return { ...view, mySelection: body.value.selected };
    case "escapeResults": {
      const m = body.value;
      const next = enter(view, { name: "escapeResults", msg: m }, String(m.turn), m.seconds);
      return { ...next, alive: bodyOf(m.runners) };
    }

    case "gameOver":
      // No clock: the final screen stays up until the host closes it.
      return { ...enter(view, { name: "over", msg: body.value }, "", 0), standings: body.value.standings };

    case "paused":
      return { ...view, paused: true, pausedSeconds: body.value.seconds };
    case "resumed": {
      const resumes = view.resumes + 1;
      return {
        ...view,
        paused: false,
        pausedSeconds: 0,
        seconds: body.value.seconds,
        resumes,
        clockKey: `${view.phaseKey}:${resumes}`,
      };
    }
    default:
      return view;
  }
}

/** Whether this phone was dealt into the match, rather than watching it. */
export const isPlaying = (view: View, id: string) => view.playerIds.includes(id);

export const isAlive = (view: View, id: string) => view.alive.includes(id);

/** How a player's face is drawn. Only the Escape has "caught". */
export type Life = "alive" | "ghost" | "caught";

export const lifeOf = (view: View, id: string): Life => (isAlive(view, id) ? "alive" : "ghost");

/** A player's money as of the last leaderboard. */
export const moneyOf = (view: View, id: string) => view.standings.find((s) => s.playerId === id)?.money ?? 0;

/** The corridor as the current phase shows it: where everyone is, and where
 * they and the dark were a turn ago, for the track to move them from. */
export function trackOf(view: View) {
  const { stage, before, darkBefore, trackLength: length } = view;
  if (stage.name === "escapeResults") return { runners: stage.msg.runners, dark: stage.msg.dark, before, darkBefore, length };
  return { runners: before, dark: darkBefore, before, darkBefore, length };
}
