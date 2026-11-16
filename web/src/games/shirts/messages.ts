// Shirt Showdown's wire messages, carried inside the core protocol's GameEvent /
// GameAction envelopes as proto3 JSON. Shapes come from ./gen/shirts_pb, never
// hand-written.

import { create, fromJsonString, toJsonString, type MessageInitShape } from "@bufbuild/protobuf";
import {
  ShirtsClientMessageSchema,
  ShirtsServerMessageSchema,
  StartOptionsSchema,
  type Drawing,
  type Layout,
  type ShirtsServerMessage,
} from "./gen/shirts_pb";

/** One creation round (a shorter game) or two and a final. */
export const ROUND_COUNTS = [1, 2] as const;
export type RoundCount = (typeof ROUND_COUNTS)[number];

export interface MatchOptions {
  rounds: RoundCount;
}

/** Two rounds and a final is the spec's 15–20 minutes. */
export const DEFAULT_MATCH_OPTIONS: MatchOptions = { rounds: 2 };

/** The options as StartGame and SetGameOptions carry them. */
export function encodeStartOptions(opts: MatchOptions): string {
  return toJsonString(StartOptionsSchema, create(StartOptionsSchema, { rounds: opts.rounds }));
}

/** The inverse of encodeStartOptions. Empty, malformed or unknown input decodes
 * to the defaults rather than throwing: a stray payload must not crash the lobby. */
export function decodeStartOptions(json: string): MatchOptions {
  if (!json) return DEFAULT_MATCH_OPTIONS;
  try {
    const n = fromJsonString(StartOptionsSchema, json).rounds;
    const known = ROUND_COUNTS.find((c) => c === n);
    return known ? { rounds: known } : DEFAULT_MATCH_OPTIONS;
  } catch {
    return DEFAULT_MATCH_OPTIONS;
  }
}

export const shirtsDefaultOptions = encodeStartOptions(DEFAULT_MATCH_OPTIONS);

/** Decode one game-event payload string into a typed server message. */
export function decodeShirtsEvent(payload: string): ShirtsServerMessage {
  return fromJsonString(ShirtsServerMessageSchema, payload);
}

// Every client message goes through here: build it from its oneof case, then
// to JSON. `body` is typed from the generated schema, so a misspelt case or a
// wrong field is a compile error.
type ClientBody = MessageInitShape<typeof ShirtsClientMessageSchema>["body"];

function encode(body: ClientBody): string {
  return toJsonString(ShirtsClientMessageSchema, create(ShirtsClientMessageSchema, { body }));
}

/** One of this round's drawings. index is which one, so a resend is refused
 * rather than counted twice. */
export const encodeSubmitDrawing = (index: number, drawing: Drawing) =>
  encode({ case: "submitDrawing", value: { index, drawing } });

/** One slogan. */
export const encodeSubmitSlogan = (index: number, text: string) =>
  encode({ case: "submitSlogan", value: { index, text } });

/** Done writing slogans. */
export const encodeFinishSlogans = () => encode({ case: "finishSlogans", value: {} });

/** This round's shirt. An id is "" only when the hand had no card of that kind. */
export const encodeSubmitShirt = (drawingId: string, sloganId: string, layout: Layout) =>
  encode({ case: "submitShirt", value: { drawingId, sloganId, layout } });

/** A vote in the open battle. */
export const encodeCastVote = (shirtId: string) => encode({ case: "castVote", value: { shirtId } });

/** Host: end the current phase now. */
export const encodeHostNext = () => encode({ case: "hostNext", value: {} });

/** Host: end the match now. */
export const encodeHostEnd = () => encode({ case: "hostEnd", value: {} });

/** Host, on the final screen: back to the lobby. */
export const encodeFinish = () => encode({ case: "finish", value: {} });
