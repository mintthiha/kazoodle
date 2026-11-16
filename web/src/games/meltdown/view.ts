// What a phone or the main screen shows in Internet Meltdown, as a pure fold
// over the server's messages: the current view plus one message gives the next
// view. No React and no socket, so every transition is testable on its own,
// and a reconnecting phone rebuilds its screen just by folding the replayed
// messages again.
//
// The phone and the main screen fold the same stream. The main screen simply
// never receives the private messages ("Your…"), so those fields stay empty.

import type {
  FinalResult,
  Leaderboard,
  MeltdownServerMessage,
  Picture,
  PlayerProgress,
  Post,
  RoundIntro,
  RoundResults,
  YourTask,
} from "./gen/meltdown_pb";

export type Stage = "intro" | "answer" | "pick" | "shuffle" | "twist" | "vote" | "results" | "standings" | "final";

export interface View {
  /** The round being played, as announced. */
  intro: RoundIntro;
  stage: Stage;
  /** Seconds on the current phase's clock, and a key that changes whenever a
   * new clock starts, for useCountdown. */
  seconds: number;
  clockKey: string;

  /** Who is done with the current answer, pick or twist phase. */
  progress: PlayerProgress[];

  // ── answer ──
  maxLength: number;
  question: string | null;
  myAnswer: string | null;

  // ── pick ──
  pictures: Picture[];
  myPick: string | null;

  // ── twist ──
  task: YourTask | null;
  myTwist: string | null;

  // ── vote ──
  posts: Post[];
  /** The post this phone made, which it may not vote for. */
  ownPost: string;
  voted: number;
  voters: number;
  myVote: string | null;

  results: RoundResults | null;
  leaderboard: Leaderboard | null;
  /** The latest leaderboard of the match, kept across rounds so a phone can
   * show its score at any time. */
  standings: Leaderboard | null;
  final: FinalResult | null;
}

/** The fresh view a round opens with. Only the standings carry over. */
function opening(intro: RoundIntro, prev: View | null): View {
  return {
    intro,
    stage: "intro",
    seconds: intro.seconds,
    clockKey: `${intro.round}:intro`,
    progress: [],
    maxLength: 0,
    question: null,
    myAnswer: null,
    pictures: [],
    myPick: null,
    task: null,
    myTwist: null,
    posts: [],
    ownPost: "",
    voted: 0,
    voters: 0,
    myVote: null,
    results: null,
    leaderboard: null,
    standings: prev?.standings ?? null,
    final: null,
  };
}

/** Apply one server message. Before the first round there is nothing to show,
 * so anything else is ignored until one arrives. */
export function fold(view: View | null, msg: MeltdownServerMessage): View | null {
  const body = msg.body;
  if (body.case === "roundIntro") return opening(body.value, view);
  if (view === null) return null;

  const r = view.intro.round;
  switch (body.case) {
    case "answerPhase":
      return {
        ...view,
        stage: "answer",
        seconds: body.value.seconds,
        clockKey: `${r}:answer`,
        maxLength: body.value.maxLength,
        progress: [],
      };
    case "yourQuestion":
      return { ...view, question: body.value.text };
    case "yourAnswer":
      return { ...view, myAnswer: body.value.text };

    case "pickPhase":
      return { ...view, stage: "pick", seconds: body.value.seconds, clockKey: `${r}:pick`, progress: [] };
    case "yourPictures":
      return { ...view, pictures: body.value.pictures };
    case "yourPick":
      return { ...view, myPick: body.value.pictureId };

    case "phaseProgress":
      return { ...view, progress: body.value.players };

    case "shufflePhase":
      return { ...view, stage: "shuffle", seconds: body.value.seconds, clockKey: `${r}:shuffle` };

    case "twistPhase":
      return { ...view, stage: "twist", seconds: body.value.seconds, clockKey: `${r}:twist`, progress: [] };
    case "yourTask":
      return { ...view, task: body.value };
    case "yourTwist":
      return { ...view, myTwist: body.value.text };

    case "votePhase":
      return {
        ...view,
        stage: "vote",
        seconds: body.value.seconds,
        clockKey: `${r}:vote`,
        posts: body.value.posts,
        voted: 0,
        voters: 0,
        myVote: null,
      };
    case "yourBallot":
      return { ...view, ownPost: body.value.ownPostId };
    case "voteProgress":
      return { ...view, voted: body.value.voted, voters: body.value.total };
    case "yourVote":
      return { ...view, myVote: body.value.postId };

    case "roundResults":
      return {
        ...view,
        stage: "results",
        seconds: body.value.seconds,
        clockKey: `${r}:results`,
        results: body.value,
      };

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
  return view.intro.playerIds.includes(selfId);
}

/** Whether a player is done with the current answer, pick or twist phase. */
export function isDone(view: View, playerId: string): boolean {
  return view.progress.find((p) => p.playerId === playerId)?.done ?? false;
}

/** Which name the round goes by: the first three text rounds have their own,
 * a fourth text round its own, and the picture round is always the final
 * upload. */
export type RoundName = "checkIn" | "outOfContext" | "disaster" | "meltdown" | "finalUpload";

export function roundName(intro: RoundIntro, picture: boolean): RoundName {
  if (picture) return "finalUpload";
  const names: RoundName[] = ["checkIn", "outOfContext", "disaster", "meltdown"];
  return names[Math.min(intro.round - 1, names.length - 1)];
}
