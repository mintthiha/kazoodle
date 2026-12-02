// WordWorks' wire messages, carried inside the core protocol's GameEvent /
// GameAction envelopes as proto3 JSON. Shapes come from ./gen/wordworks_pb,
// never hand-written.

import { create, fromJsonString, toJsonString, type MessageInitShape } from "@bufbuild/protobuf";
import {
  ContentFilter,
  StartOptionsSchema,
  WordworksClientMessageSchema,
  WordworksServerMessageSchema,
  type WordworksServerMessage,
} from "./gen/wordworks_pb";

/** The presets the lobby offers. The server clamps whatever it is sent, so
 * these are only the friendly choices. */
export const PROMPT_COUNTS = [1, 2, 3] as const;
export const WARMUP_SECONDS = [60, 90, 120] as const;
export const ANSWER_SECONDS = [60, 75, 90] as const;
export const VOTE_SECONDS = [20, 30, 45] as const;
export const MIN_WORDS = [3, 5, 8] as const;
export const MAX_TILES = [10, 18, 24] as const;
export const POOL_SIZES = [18, 24, 30] as const;
export const WIN_BONUSES = [2, 3, 5] as const;

export interface MatchOptions {
  promptsPerRound: number;
  warmupSeconds: number;
  answerSeconds: number;
  voteSeconds: number;
  minWarmupWords: number;
  maxAnswerTiles: number;
  poolSize: number;
  helpers: boolean;
  consumeTiles: boolean;
  family: boolean;
  namedAnswers: boolean;
  voteChanges: boolean;
  autoSubmit: boolean;
  winBonus: number;
  wordCredit: boolean;
  teamBonus: boolean;
  tieBonus: boolean;
}

/** The spec's suggested defaults. */
export const DEFAULT_MATCH_OPTIONS: MatchOptions = {
  promptsPerRound: 2,
  warmupSeconds: 90,
  answerSeconds: 75,
  voteSeconds: 30,
  minWarmupWords: 5,
  maxAnswerTiles: 18,
  poolSize: 24,
  helpers: true,
  consumeTiles: false,
  family: false,
  namedAnswers: false,
  voteChanges: false,
  autoSubmit: true,
  winBonus: 3,
  wordCredit: true,
  teamBonus: true,
  tieBonus: true,
};

/** The options as StartGame and SetGameOptions carry them. Every switch is
 * sent the way the proto names it ("no_helper_words"), so a default is a zero
 * value the server reads as "its default". */
export function encodeStartOptions(o: MatchOptions): string {
  return toJsonString(
    StartOptionsSchema,
    create(StartOptionsSchema, {
      promptsPerRound: o.promptsPerRound,
      warmupSeconds: o.warmupSeconds,
      answerSeconds: o.answerSeconds,
      voteSeconds: o.voteSeconds,
      minWarmupWords: o.minWarmupWords,
      maxAnswerTiles: o.maxAnswerTiles,
      poolSize: o.poolSize,
      noHelperWords: !o.helpers,
      consumeTiles: o.consumeTiles,
      content: o.family ? ContentFilter.FAMILY : ContentFilter.UNRESTRICTED,
      namedAnswers: o.namedAnswers,
      voteChanges: o.voteChanges,
      noAutoSubmit: !o.autoSubmit,
      scoring: {
        winBonus: o.winBonus,
        noWordCredit: !o.wordCredit,
        noTeamBonus: !o.teamBonus,
        noTieBonus: !o.tieBonus,
      },
    }),
  );
}

/** One of the presets, or the default when the value is not one of them. */
function preset(value: number, presets: readonly number[], fallback: number): number {
  return presets.includes(value) ? value : fallback;
}

/** The inverse of encodeStartOptions. Empty, malformed or unknown input decodes
 * to the defaults rather than throwing: a stray payload must not crash the lobby. */
export function decodeStartOptions(json: string): MatchOptions {
  if (!json) return DEFAULT_MATCH_OPTIONS;
  try {
    const o = fromJsonString(StartOptionsSchema, json);
    const d = DEFAULT_MATCH_OPTIONS;
    const sc = o.scoring;
    return {
      promptsPerRound: preset(o.promptsPerRound, PROMPT_COUNTS, d.promptsPerRound),
      warmupSeconds: preset(o.warmupSeconds, WARMUP_SECONDS, d.warmupSeconds),
      answerSeconds: preset(o.answerSeconds, ANSWER_SECONDS, d.answerSeconds),
      voteSeconds: preset(o.voteSeconds, VOTE_SECONDS, d.voteSeconds),
      minWarmupWords: preset(o.minWarmupWords, MIN_WORDS, d.minWarmupWords),
      maxAnswerTiles: preset(o.maxAnswerTiles, MAX_TILES, d.maxAnswerTiles),
      poolSize: preset(o.poolSize, POOL_SIZES, d.poolSize),
      helpers: !o.noHelperWords,
      consumeTiles: o.consumeTiles,
      family: o.content === ContentFilter.FAMILY,
      namedAnswers: o.namedAnswers,
      voteChanges: o.voteChanges,
      autoSubmit: !o.noAutoSubmit,
      winBonus: preset(sc?.winBonus ?? 0, WIN_BONUSES, d.winBonus),
      wordCredit: !sc?.noWordCredit,
      teamBonus: !sc?.noTeamBonus,
      tieBonus: !sc?.noTieBonus,
    };
  } catch {
    return DEFAULT_MATCH_OPTIONS;
  }
}

export const wordworksDefaultOptions = encodeStartOptions(DEFAULT_MATCH_OPTIONS);

/** Decode one game-event payload string into a typed server message. */
export function decodeWordworksEvent(payload: string): WordworksServerMessage {
  return fromJsonString(WordworksServerMessageSchema, payload);
}

// Every client message goes through here: build it from its oneof case, then
// to JSON. `body` is typed from the generated schema, so a misspelt case or a
// wrong field is a compile error.
type ClientBody = MessageInitShape<typeof WordworksClientMessageSchema>["body"];

function encode(body: ClientBody): string {
  return toJsonString(WordworksClientMessageSchema, create(WordworksClientMessageSchema, { body }));
}

/** One warm-up answer, by the icebreaker's place in YourWarmup. */
export const encodeSubmitWarmup = (index: number, text: string) => encode({ case: "submitWarmup", value: { index, text } });

/** The answer being built, as it stands. */
export const encodeSaveDraft = (tileIds: string[]) => encode({ case: "saveDraft", value: { tileIds } });

/** The finished answer, tiles in order. */
export const encodeSubmitAnswer = (tileIds: string[]) => encode({ case: "submitAnswer", value: { tileIds } });

/** A vote for an answer. */
export const encodeCastVote = (answerId: string) => encode({ case: "castVote", value: { answerId } });

/** Host controls. */
export const encodeHostNext = () => encode({ case: "hostNext", value: {} });
export const encodeHostPause = () => encode({ case: "hostPause", value: {} });
export const encodeHostResume = () => encode({ case: "hostResume", value: {} });
export const encodeHostRestartRound = () => encode({ case: "hostRestartRound", value: {} });
export const encodeHostEnd = () => encode({ case: "hostEnd", value: {} });
export const encodeFinish = () => encode({ case: "finish", value: {} });
