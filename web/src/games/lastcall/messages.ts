// Last Call's wire messages, carried inside the core protocol's GameEvent /
// GameAction envelopes as proto3 JSON. Shapes come from ./gen/lastcall_pb,
// never hand-written.

import { create, fromJsonString, toJsonString, type MessageInitShape } from "@bufbuild/protobuf";
import {
  Challenge,
  FloorMoveSchema,
  LastcallClientMessageSchema,
  LastcallServerMessageSchema,
  StartOptionsSchema,
  type LastcallServerMessage,
} from "./gen/lastcall_pb";

/** The presets the lobby offers. The server clamps whatever it is sent, so
 * these are only the friendly choices. */
export const MAX_ROUNDS = [6, 9, 12] as const;
export const QUESTION_SECONDS = [10, 15, 20] as const;

/** Every challenge of the Killing Floor, in the order the lobby lists them. */
export const CHALLENGES = [
  Challenge.POISON,
  Challenge.MEMORY,
  Challenge.SCRAMBLE,
  Challenge.SUMS,
  Challenge.SKETCH,
  Challenge.GREED,
  Challenge.BETRAY,
  Challenge.QUIP,
] as const;

export interface MatchOptions {
  maxRounds: number;
  questionSeconds: number;
  /** Challenges left out of the pool. */
  disabled: Challenge[];
}

export const DEFAULT_MATCH_OPTIONS: MatchOptions = { maxRounds: 9, questionSeconds: 15, disabled: [] };

/** The options as StartGame and SetGameOptions carry them. */
export function encodeStartOptions(o: MatchOptions): string {
  return toJsonString(StartOptionsSchema, create(StartOptionsSchema, o));
}

/** The inverse of encodeStartOptions. Empty, malformed or unknown input decodes
 * to the defaults rather than throwing: a stray payload must not crash the lobby. */
export function decodeStartOptions(json: string): MatchOptions {
  const d = DEFAULT_MATCH_OPTIONS;
  if (!json) return d;
  try {
    const o = fromJsonString(StartOptionsSchema, json);
    const preset = (value: number, presets: readonly number[], fallback: number) => (presets.includes(value) ? value : fallback);
    return {
      maxRounds: preset(o.maxRounds, MAX_ROUNDS, d.maxRounds),
      questionSeconds: preset(o.questionSeconds, QUESTION_SECONDS, d.questionSeconds),
      disabled: CHALLENGES.filter((c) => o.disabled.includes(c)),
    };
  } catch {
    return d;
  }
}

export const lastcallDefaultOptions = encodeStartOptions(DEFAULT_MATCH_OPTIONS);

/** Decode one game-event payload string into a typed server message. */
export function decodeLastcallEvent(payload: string): LastcallServerMessage {
  return fromJsonString(LastcallServerMessageSchema, payload);
}

// Every client message goes through here: build it from its oneof case, then
// to JSON. `body` is typed from the generated schema, so a misspelt case or a
// wrong field is a compile error.
type ClientBody = MessageInitShape<typeof LastcallClientMessageSchema>["body"];

function encode(body: ClientBody): string {
  return toJsonString(LastcallClientMessageSchema, create(LastcallClientMessageSchema, { body }));
}

/** The answer to the trivia question, by its place. */
export const encodePick = (answer: number) => encode({ case: "pickAnswer", value: { answer } });

/** What a player can do on the Killing Floor, as { case, value }. */
export type Move = NonNullable<MessageInitShape<typeof FloorMoveSchema>["move"]>;

export const encodeMove = (move: Move) => encode({ case: "floorMove", value: { move } });

/** The escape options that belong. None is an answer too. */
export const encodeSelection = (selected: number[]) => encode({ case: "submitSelection", value: { selected } });

/** Host controls. */
export const encodeHostNext = () => encode({ case: "hostNext", value: {} });
export const encodeHostPause = () => encode({ case: "hostPause", value: {} });
export const encodeHostResume = () => encode({ case: "hostResume", value: {} });
export const encodeHostEnd = () => encode({ case: "hostEnd", value: {} });
export const encodeFinish = () => encode({ case: "finish", value: {} });
