// What a phone or the main screen shows in WordWorks, as a pure fold over the
// server's messages: the current view plus one message gives the next view.
// No React and no socket, so every transition is testable on its own, and a
// reconnecting phone rebuilds its screen just by folding the replayed
// messages again.
//
// The phone and the main screen fold the same stream. The main screen simply
// never receives the private messages ("Your…"), so those fields stay empty.

import type {
  AnswerPhase,
  FinalResult,
  Leaderboard,
  PlayerProgress,
  PromptResults,
  RoundIntro,
  VotePhase,
  WarmupPhase,
  WordworksServerMessage,
  YourAnswer,
  YourPool,
} from "./gen/wordworks_pb";

export type Stage = "intro" | "warmup" | "pool" | "answer" | "vote" | "results" | "standings" | "final";

export interface View {
  /** The round being played, as announced. */
  intro: RoundIntro;
  stage: Stage;
  /** Which phase this is: round, restart, prompt and stage. It does not
   * change when the clock is paused and resumed, so a screen keyed by it
   * keeps what the player was doing. */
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

  /** Who is done with the current warm-up or answer. */
  progress: PlayerProgress[];

  // ── warm-up ──
  warmup: WarmupPhase | null;
  icebreakers: string[];
  /** What this phone sent for each icebreaker, by index; null until sent. */
  responses: (string | null)[];

  // ── pool ──
  words: string[];

  // ── answer ──
  answer: AnswerPhase | null;
  pool: YourPool | null;
  /** The draft the server last saved for this phone. */
  draft: string[] | null;
  myAnswer: YourAnswer | null;

  // ── vote ──
  vote: VotePhase | null;
  /** The answer this phone wrote, which it may not vote for. */
  ownAnswer: string;
  voted: number;
  voters: number;
  myVote: string | null;

  results: PromptResults | null;
  leaderboard: Leaderboard | null;
  /** The latest leaderboard of the match, kept across rounds so a phone can
   * show its score at any time. */
  standings: Leaderboard | null;
  final: FinalResult | null;
}

/** The fresh view a round opens with. Only the standings and the resume
 * count carry over. */
function opening(intro: RoundIntro, prev: View | null): View {
  const resumes = prev?.resumes ?? 0;
  const phaseKey = `${intro.round}.${intro.restarts}:0:intro`;
  return {
    intro,
    stage: "intro",
    phaseKey,
    seconds: intro.seconds,
    clockKey: `${phaseKey}:${resumes}`,
    paused: false,
    pausedSeconds: 0,
    resumes,
    progress: [],
    warmup: null,
    icebreakers: [],
    responses: [],
    words: [],
    answer: null,
    pool: null,
    draft: null,
    myAnswer: null,
    vote: null,
    ownAnswer: "",
    voted: 0,
    voters: 0,
    myVote: null,
    results: null,
    leaderboard: null,
    standings: prev?.standings ?? null,
    final: null,
  };
}

/** The view moved into a new phase: a new key, a fresh clock, no pause. */
function enter(view: View, stage: Stage, prompt: number, seconds: number): View {
  const phaseKey = `${view.intro.round}.${view.intro.restarts}:${prompt}:${stage}`;
  return {
    ...view,
    stage,
    phaseKey,
    seconds,
    clockKey: `${phaseKey}:${view.resumes}`,
    paused: false,
    pausedSeconds: 0,
  };
}

/** Apply one server message. Before the first round there is nothing to show,
 * so anything else is ignored until one arrives. */
export function fold(view: View | null, msg: WordworksServerMessage): View | null {
  const body = msg.body;
  if (body.case === "roundIntro") return opening(body.value, view);
  if (view === null) return null;

  switch (body.case) {
    case "warmupPhase":
      return { ...enter(view, "warmup", 0, body.value.seconds), warmup: body.value, progress: [] };
    case "yourWarmup":
      return { ...view, icebreakers: body.value.prompts, responses: body.value.prompts.map(() => null) };
    case "yourResponse": {
      const responses = [...view.responses];
      responses[body.value.index] = body.value.text;
      return { ...view, responses };
    }
    case "phaseProgress":
      return { ...view, progress: body.value.players };

    case "poolPhase":
      return { ...enter(view, "pool", 0, body.value.seconds), words: body.value.words };

    case "answerPhase":
      return {
        ...enter(view, "answer", body.value.promptIndex, body.value.seconds),
        answer: body.value,
        progress: [],
        draft: null,
        myAnswer: null,
        vote: null,
        ownAnswer: "",
        myVote: null,
        results: null,
      };
    case "yourPool":
      return { ...view, pool: body.value };
    case "yourDraft":
      return { ...view, draft: body.value.tileIds };
    case "yourAnswer":
      return { ...view, myAnswer: body.value };

    case "votePhase":
      return {
        ...enter(view, "vote", body.value.promptIndex, body.value.seconds),
        vote: body.value,
        voted: 0,
        voters: 0,
        myVote: null,
      };
    case "yourBallot":
      return { ...view, ownAnswer: body.value.ownAnswerId };
    case "voteProgress":
      return { ...view, voted: body.value.voted, voters: body.value.total };
    case "yourVote":
      return { ...view, myVote: body.value.answerId };

    case "promptResults":
      return { ...enter(view, "results", body.value.promptIndex, body.value.seconds), results: body.value };

    case "leaderboard":
      return {
        ...enter(view, "standings", 0, body.value.seconds),
        leaderboard: body.value,
        standings: body.value,
      };

    case "finalResult":
      return { ...enter(view, "final", 0, 0), final: body.value };

    case "paused":
      // seconds 0 takes the countdown off screen; the pause banner shows
      // what is left instead.
      return { ...view, paused: true, pausedSeconds: body.value.seconds, seconds: 0 };
    case "resumed": {
      const resumes = view.resumes + 1;
      return {
        ...view,
        paused: false,
        pausedSeconds: 0,
        resumes,
        seconds: body.value.seconds,
        clockKey: `${view.phaseKey}:${resumes}`,
      };
    }

    default:
      return view;
  }
}

/** Whether this player is taking part in the current round. A phone that
 * joined the room after the match started only watches. */
export function isPlaying(view: View, selfId: string): boolean {
  return view.intro.playerIds.includes(selfId);
}

/** Whether a player is done with the current warm-up or answer. */
export function isDone(view: View, playerId: string): boolean {
  return view.progress.find((p) => p.playerId === playerId)?.done ?? false;
}

/** The points this player earned from the prompt just revealed. */
export function earnedFrom(results: PromptResults | null, playerId: string): number {
  return (results?.ledger ?? []).reduce((sum, l) => sum + (l.playerId === playerId ? l.amount : 0), 0);
}
