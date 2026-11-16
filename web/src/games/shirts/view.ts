// What a phone or the main screen shows in Shirt Showdown, as a pure fold over
// the server's messages: the current view plus one message gives the next
// view. No React and no socket, so every transition is testable on its own,
// and a reconnecting phone rebuilds its screen just by folding the replayed
// messages again.
//
// The phone and the main screen fold the same stream. The main screen simply
// never receives the private messages ("Your…"), so those fields stay empty.

import type {
  BattlePhase,
  BattleResult,
  Credits,
  Drawing,
  FinalResult,
  Progress,
  RoundIntro,
  RoundWinner,
  Shirt,
  ShirtsServerMessage,
  YourHand,
} from "./gen/shirts_pb";

export type Stage =
  | "intro"
  | "draw"
  | "slogans"
  | "design"
  | "gallery"
  | "battle"
  | "battleResult"
  | "roundWinner"
  | "final";

export interface View {
  /** The round being played, as announced. */
  intro: RoundIntro;
  stage: Stage;
  /** Seconds on the current phase's clock, and a key that changes whenever a
   * new clock starts, for useCountdown. */
  seconds: number;
  clockKey: string;

  /** How far everyone has got in the current creation phase. */
  progress: Progress[];

  // ── draw ──
  drawCount: number;
  secondsEach: number;
  /** How many of this round's drawings the server has accepted from this phone. */
  drawDone: number;
  ideas: string[];
  myDrawings: Drawing[];

  // ── slogans ──
  sloganMin: number;
  sloganMax: number;
  maxLength: number;
  mySlogans: string[];
  slogansDone: boolean;

  // ── design ──
  hand: YourHand | null;
  myShirt: Shirt | null;

  // ── showdown ──
  /** Every shirt this screen has been shown, across the match, by id. */
  shirts: Record<string, Shirt>;
  /** The current showdown's shirts, in the order they come on stage. */
  lineup: string[];
  battle: BattlePhase | null;
  voted: number;
  voters: number;
  myVote: string | null;
  result: BattleResult | null;
  /** Who made each shirt whose makers have been revealed, by shirt id. */
  credits: Record<string, Credits>;
  winner: RoundWinner | null;
  final: FinalResult | null;
}

/** The fresh view a round opens with. Shirts and credits seen so far carry
 * over, because the final shows round winners again. */
function opening(intro: RoundIntro, prev: View | null): View {
  return {
    intro,
    stage: "intro",
    seconds: intro.seconds,
    clockKey: `${intro.round}:intro`,
    progress: [],
    drawCount: 0,
    secondsEach: 0,
    drawDone: 0,
    ideas: [],
    myDrawings: [],
    sloganMin: 0,
    sloganMax: 0,
    maxLength: 0,
    mySlogans: [],
    slogansDone: false,
    hand: null,
    myShirt: null,
    shirts: prev?.shirts ?? {},
    lineup: [],
    battle: null,
    voted: 0,
    voters: 0,
    myVote: null,
    result: null,
    credits: prev?.credits ?? {},
    winner: null,
    final: null,
  };
}

function withShirts(shirts: Record<string, Shirt>, more: Shirt[]): Record<string, Shirt> {
  const out = { ...shirts };
  for (const s of more) out[s.id] = s;
  return out;
}

function withCredits(credits: Record<string, Credits>, more: (Credits | undefined)[]): Record<string, Credits> {
  const out = { ...credits };
  for (const c of more) if (c) out[c.shirtId] = c;
  return out;
}

/** Apply one server message. Before the first round there is nothing to show,
 * so anything else is ignored until one arrives. */
export function fold(view: View | null, msg: ShirtsServerMessage): View | null {
  const body = msg.body;
  if (body.case === "roundIntro") return opening(body.value, view);
  if (view === null) return null;

  const r = view.intro.round;
  switch (body.case) {
    case "drawPhase":
      return {
        ...view,
        stage: "draw",
        seconds: body.value.seconds,
        clockKey: `${r}:draw`,
        drawCount: body.value.count,
        secondsEach: body.value.secondsEach,
        progress: [],
      };
    case "yourDrawing": {
      const d = body.value.drawing;
      return {
        ...view,
        drawDone: body.value.done,
        ideas: body.value.ideas,
        myDrawings: d ? [...view.myDrawings, d] : view.myDrawings,
      };
    }

    case "sloganPhase":
      return {
        ...view,
        stage: "slogans",
        seconds: body.value.seconds,
        clockKey: `${r}:slogans`,
        sloganMin: body.value.min,
        sloganMax: body.value.max,
        maxLength: body.value.maxLength,
        progress: [],
      };
    case "yourSlogan":
      return { ...view, mySlogans: body.value.texts, slogansDone: body.value.done };

    case "phaseProgress":
      return { ...view, progress: body.value.players };

    case "designPhase":
      return {
        ...view,
        stage: "design",
        seconds: body.value.seconds,
        clockKey: `${r}:design`,
        maxLength: body.value.maxLength,
        progress: [],
      };
    case "yourHand":
      return { ...view, hand: body.value };
    case "yourShirt":
      return {
        ...view,
        myShirt: body.value.shirt ?? null,
        shirts: body.value.shirt ? withShirts(view.shirts, [body.value.shirt]) : view.shirts,
      };

    case "gallery":
      return {
        ...view,
        // A gallery sent alongside a round winner (a showdown of one) is not a
        // stage of its own: it only introduces the shirt.
        stage: view.stage === "roundWinner" ? view.stage : "gallery",
        clockKey: `${r}:gallery`,
        shirts: withShirts(view.shirts, body.value.shirts),
        lineup: body.value.shirts.map((s) => s.id),
      };

    case "battlePhase": {
      const b = body.value;
      return {
        ...view,
        stage: "battle",
        battle: b,
        seconds: b.seconds,
        clockKey: `${r}:battle:${b.battle}:${b.rematch}`,
        voted: 0,
        voters: 0,
        myVote: null,
        result: null,
      };
    }
    case "voteProgress":
      return { ...view, voted: body.value.voted, voters: body.value.total };
    case "yourVote":
      return { ...view, myVote: body.value.shirtId };

    case "battleResult": {
      const res = body.value;
      return {
        ...view,
        stage: "battleResult",
        result: res,
        seconds: res.seconds,
        clockKey: `${r}:result:${res.battle}:${res.tied}:${view.battle?.rematch ?? false}`,
        credits: withCredits(view.credits, [res.loser]),
      };
    }

    case "roundWinner":
      return {
        ...view,
        stage: "roundWinner",
        winner: body.value,
        seconds: body.value.seconds,
        clockKey: `${r}:winner`,
        credits: withCredits(view.credits, [body.value.credits]),
      };

    case "finalResult":
      return {
        ...view,
        stage: "final",
        final: body.value,
        seconds: 0,
        clockKey: "final",
        shirts: withShirts(view.shirts, body.value.shirts),
        credits: withCredits(view.credits, body.value.credits),
      };

    default:
      return view;
  }
}

/** Whether this player is taking part in the current round. A phone that
 * joined the room after the match started only watches. */
export function isPlaying(view: View, selfId: string): boolean {
  return view.intro.playerIds.includes(selfId);
}

/** How far one player has got in the current creation phase. */
export function progressOf(view: View, playerId: string): Progress | undefined {
  return view.progress.find((p) => p.playerId === playerId);
}
