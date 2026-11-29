// Encore House's wire messages, carried inside the core protocol's GameEvent /
// GameAction envelopes as proto3 JSON. Shapes come from ./gen/encore_pb, never
// hand-written.

import { create, fromJsonString, toJsonString, type MessageInitShape } from "@bufbuild/protobuf";
import {
  EncoreClientMessageSchema,
  EncoreServerMessageSchema,
  StartOptionsSchema,
  type EncoreServerMessage,
} from "./gen/encore_pb";

/** The pace presets the lobby offers: every writing clock as a percentage of
 * its standard length. The server clamps whatever it is sent, so these are
 * only the friendly choices. */
export const PACES = [75, 100, 150] as const;
export type Pace = (typeof PACES)[number];

export interface SeasonOptions {
  pace: Pace;
}

export const DEFAULT_SEASON_OPTIONS: SeasonOptions = { pace: 100 };

/** The options as StartGame and SetGameOptions carry them. */
export function encodeStartOptions(o: SeasonOptions): string {
  return toJsonString(StartOptionsSchema, create(StartOptionsSchema, { pacePercent: o.pace }));
}

/** The inverse of encodeStartOptions. Empty, malformed or unknown input decodes
 * to the defaults rather than throwing: a stray payload must not crash the lobby. */
export function decodeStartOptions(json: string): SeasonOptions {
  if (!json) return DEFAULT_SEASON_OPTIONS;
  try {
    const o = fromJsonString(StartOptionsSchema, json);
    return { pace: PACES.find((p) => p === o.pacePercent) ?? DEFAULT_SEASON_OPTIONS.pace };
  } catch {
    return DEFAULT_SEASON_OPTIONS;
  }
}

export const encoreDefaultOptions = encodeStartOptions(DEFAULT_SEASON_OPTIONS);

/** Decode one game-event payload string into a typed server message. */
export function decodeEncoreEvent(payload: string): EncoreServerMessage {
  return fromJsonString(EncoreServerMessageSchema, payload);
}

// Every client message goes through here: built from its oneof case, then to
// JSON. `body` is typed from the generated schema, so a misspelt case or a
// wrong field is a compile error.
type ClientBody = MessageInitShape<typeof EncoreClientMessageSchema>["body"];

function encode(body: ClientBody): string {
  return toJsonString(EncoreClientMessageSchema, create(EncoreClientMessageSchema, { body }));
}

/** Casting: this player's defining detail and look. */
export const encodeSetProfile = (tag: string, lookId: string) => encode({ case: "setProfile", value: { tag, lookId } });

/** This player's challenge answer; sending again replaces it. In the
 * accusation round targetId is who it accuses; the server ignores it in any
 * other round. */
export const encodeSubmitAnswer = (text: string, targetId = "") =>
  encode({ case: "submitAnswer", value: { text, targetId } });

/** A vote for one answer. */
export const encodeVoteAnswer = (answerId: string) => encode({ case: "voteAnswer", value: { answerId } });

/** Aim the advantage this player holds. */
export const encodeUseAdvantage = (targetId: string) => encode({ case: "useAdvantage", value: { targetId } });

/** A secret vote to eliminate a contestant. */
export const encodeVoteEliminate = (playerId: string) => encode({ case: "voteEliminate", value: { playerId } });

/** The eliminated contestant's parting line. */
export const encodeSubmitGoodbye = (text: string) => encode({ case: "submitGoodbye", value: { text } });

/** The finale: a vote for who deserves to win. */
export const encodeVoteFinale = (playerId: string) => encode({ case: "voteFinale", value: { playerId } });

/** A winner's victory speech, on the final screen. */
export const encodeSubmitSpeech = (text: string) => encode({ case: "submitSpeech", value: { text } });

/** Host: swap the round's prompt for another one. */
export const encodeHostNewPrompt = () => encode({ case: "hostNewPrompt", value: {} });

/** Host: end the current phase now. */
export const encodeHostNext = () => encode({ case: "hostNext", value: {} });

/** Host: end the season now and show the scores. */
export const encodeHostEnd = () => encode({ case: "hostEnd", value: {} });

/** Host, on the final screen: back to the lobby. */
export const encodeFinish = () => encode({ case: "finish", value: {} });
