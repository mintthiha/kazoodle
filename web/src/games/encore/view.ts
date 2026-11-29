// What a phone or the main screen shows in Encore House, as a pure fold over
// the server's messages: the current view plus one message gives the next
// view. No React and no socket, so every transition is testable on its own,
// and a reconnecting phone rebuilds its screen by folding the replayed
// messages again.
//
// The phone and the main screen fold the same stream. The main screen never
// receives the private messages ("Your…"), so those fields stay empty there —
// which is also why it can never show a score before the finale.

import {
  Advantage,
  type AdvantagePhase,
  type Answer,
  type CastingPhase,
  type ChallengeResult,
  type Contestant,
  type EliminationResult,
  type EliminationVotePhase,
  type EncoreServerMessage,
  type FinalResult,
  type FinaleVotePhase,
  type GoodbyePhase,
  type PlayerProgress,
  type Reentry,
  type RoundIntro,
  type YourAdvantage,
  type YourProfile,
  type YourScore,
} from "./gen/encore_pb";

export type Stage =
  | "casting"
  | "cast"
  | "intro"
  | "write"
  | "answers"
  | "vote"
  | "result"
  | "advantage"
  | "elimVote"
  | "elimResult"
  | "goodbye"
  | "reentry"
  | "finaleVote"
  | "final";

export interface View {
  stage: Stage;
  /** Seconds on the current phase's clock, and a key that changes whenever a
   * new clock starts, for useCountdown. */
  seconds: number;
  clockKey: string;
  /** Who the current phase is waiting on, and whether each is done. */
  progress: PlayerProgress[];

  casting: CastingPhase;
  myProfile: YourProfile | null;
  /** Everyone as the show presents them now, by player id. A re-entry
   * replaces one. */
  cast: Record<string, Contestant>;
  /** This phone's own score, and the last change to it. Never anyone else's. */
  myScore: YourScore | null;

  round: RoundIntro | null;
  myAnswer: string | null;
  /** Who this phone's answer accuses, in the accusation round. */
  myTarget: string | null;
  answers: Answer[];
  /** Which of the answers is this phone's. */
  myEntry: string | null;
  myVote: string | null;
  result: ChallengeResult | null;
  /** The advantage this phone holds this round, if it won one. */
  myAdvantage: YourAdvantage | null;
  advantage: AdvantagePhase | null;
  elim: EliminationVotePhase | null;
  myElimVote: string | null;
  elimResult: EliminationResult | null;
  goodbye: GoodbyePhase | null;
  myGoodbye: string | null;
  reentry: Reentry | null;
  finaleVote: FinaleVotePhase | null;
  myFinaleVote: string | null;
  final: FinalResult | null;
  /** Victory speeches given on the final screen, by winner. */
  speeches: Record<string, string>;
}

/** The fresh view a season opens with. */
function opening(casting: CastingPhase): View {
  return {
    stage: "casting",
    seconds: casting.seconds,
    clockKey: "casting",
    progress: [],
    casting,
    myProfile: null,
    cast: {},
    myScore: null,
    ...freshRound(null),
  };
}

/** The round-level fields, cleared as each round is introduced. */
function freshRound(round: RoundIntro | null) {
  return {
    round,
    myAnswer: null,
    myTarget: null,
    answers: [],
    myEntry: null,
    myVote: null,
    result: null,
    myAdvantage: null,
    advantage: null,
    elim: null,
    myElimVote: null,
    elimResult: null,
    goodbye: null,
    myGoodbye: null,
    reentry: null,
    finaleVote: null,
    myFinaleVote: null,
    final: null,
    speeches: {},
  };
}

/** Apply one server message. Before casting there is nothing to show, so
 * anything else is ignored until it arrives. */
export function fold(view: View | null, msg: EncoreServerMessage): View | null {
  const body = msg.body;
  if (body.case === "castingPhase") return opening(body.value);
  if (view === null) return null;

  // The round, and how many times its prompt was swapped: a swap reruns the
  // intro and the writing, and each rerun needs a clock key of its own.
  const r = view.round ? `${view.round.round}.${view.round.swaps}` : "0";
  // The phases that open a clock all reset progress: the progress message for
  // the new phase follows right behind.
  const phase = (stage: Stage, seconds: number, key: string): View => ({
    ...view,
    stage,
    seconds,
    clockKey: key,
    progress: [],
  });

  switch (body.case) {
    case "yourProfile":
      return { ...view, myProfile: body.value };
    case "progress":
      return { ...view, progress: body.value.players };
    case "yourScore":
      return { ...view, myScore: body.value };

    case "castReveal": {
      const cast: Record<string, Contestant> = {};
      for (const c of body.value.contestants) cast[c.playerId] = c;
      return { ...phase("cast", body.value.seconds, "cast"), cast };
    }

    case "roundIntro":
      return {
        ...phase("intro", body.value.seconds, `${body.value.round}.${body.value.swaps}:intro`),
        ...freshRound(body.value),
      };

    case "writePhase":
      return phase("write", body.value.seconds, `${r}:write`);
    case "yourAnswer":
      return { ...view, myAnswer: body.value.text, myTarget: body.value.targetId || null };

    case "answersPhase":
      return { ...phase("answers", body.value.seconds, `${r}:answers`), answers: body.value.answers };
    case "yourEntry":
      return { ...view, myEntry: body.value.answerId };

    case "votePhase":
      return phase("vote", body.value.seconds, `${r}:vote`);
    case "yourVote":
      return { ...view, myVote: body.value.answerId };

    case "challengeResult":
      return { ...phase("result", body.value.seconds, `${r}:result`), result: body.value };
    case "yourAdvantage":
      return { ...view, myAdvantage: body.value };

    case "advantagePhase":
      return { ...phase("advantage", body.value.seconds, `${r}:advantage`), advantage: body.value };

    case "eliminationVotePhase":
      // A runoff is the same phase again: a new clock and a fresh vote.
      return {
        ...phase("elimVote", body.value.seconds, `${r}:elim:${body.value.runoff}`),
        elim: body.value,
        myElimVote: null,
      };
    case "yourEliminationVote":
      return { ...view, myElimVote: body.value.playerId };

    case "eliminationResult":
      return { ...phase("elimResult", body.value.seconds, `${r}:elimResult`), elimResult: body.value };

    case "goodbyePhase":
      return { ...phase("goodbye", body.value.seconds, `${r}:goodbye`), goodbye: body.value };
    case "yourGoodbye":
      return { ...view, myGoodbye: body.value.text };

    case "reentry": {
      const after = body.value.after;
      const cast = after ? { ...view.cast, [after.playerId]: after } : view.cast;
      return { ...phase("reentry", body.value.seconds, `${r}:reentry`), reentry: body.value, cast };
    }

    case "finaleVotePhase": {
      // The finale shows everyone as they are now; take the latest cards.
      const cast = { ...view.cast };
      for (const c of body.value.contestants) cast[c.playerId] = c;
      return { ...phase("finaleVote", body.value.seconds, "finaleVote"), finaleVote: body.value, cast };
    }
    case "yourFinaleVote":
      return { ...view, myFinaleVote: body.value.playerId };

    case "finalResult":
      return { ...phase("final", 0, "final"), final: body.value };
    case "victorySpeech":
      return { ...view, speeches: { ...view.speeches, [body.value.playerId]: body.value.text } };

    default:
      return view;
  }
}

/** A contestant's stage name: the server's, once they are cast ("Moya"
 * after Maya's first recast). Someone not cast yet goes by the name they
 * joined with. */
export function stageName(c: Contestant | undefined, displayName: string): string {
  return c?.name || displayName;
}

/** The round's prompt as one reader should see it. In the connections round
 * "{partner}" becomes the stage name of whoever this reader writes about; on
 * the main screen, which writes about nobody, it becomes `nobody`. */
export function promptFor(view: View, selfId: string, nameOf: (id: string) => string, nobody: string): string {
  const round = view.round;
  if (!round) return "";
  const partner = round.pairs.find((p) => p.playerId === selfId)?.partnerId;
  return round.prompt.replaceAll("{partner}", partner ? nameOf(partner) : nobody);
}

/** Who wrote this answer, as far as this screen may know: the answer says so
 * outside the anonymous round, and the result says so once the vote is over. */
export function authorOf(view: View, answerId: string): string {
  const fromResult = view.result?.results.find((r) => r.answerId === answerId)?.authorId;
  return fromResult ?? view.answers.find((a) => a.id === answerId)?.authorId ?? "";
}

/** Whether this player is in the season. A phone that joined after it started
 * only watches. */
export function isPlaying(view: View, selfId: string): boolean {
  return view.casting.playerIds.includes(selfId);
}

/** Whether a player the current phase waits on is done. */
export function isDone(view: View, playerId: string): boolean {
  return view.progress.find((p) => p.playerId === playerId)?.done ?? false;
}

/** Whether the current phase is waiting on this player at all. */
export function isWaitedOn(view: View, playerId: string): boolean {
  return view.progress.some((p) => p.playerId === playerId);
}

/** Who this phone can accuse in the accusation round: anyone else in the
 * round who is still here. The server applies the same rule. */
export function accusable(view: View, selfId: string, here: string[]): string[] {
  return (view.round?.playerIds ?? []).filter((id) => id !== selfId && here.includes(id));
}

/** Who an advantage can be aimed at: the same rule the server applies. Bonus
 * Points and Vote Cancel can be used on yourself; the rest are about someone
 * else. */
export function targetsFor(advantage: Advantage, holder: string, players: string[]): string[] {
  const self = advantage === Advantage.BONUS || advantage === Advantage.VOTE_CANCEL;
  return players.filter((id) => self || id !== holder);
}
