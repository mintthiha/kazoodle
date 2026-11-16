// Internet Meltdown's wire messages, carried inside the core protocol's
// GameEvent / GameAction envelopes as proto3 JSON. Shapes come from
// ./gen/meltdown_pb, never hand-written.

import { create, fromJsonString, toJsonString, type MessageInitShape } from "@bufbuild/protobuf";
import {
  ContentFilter,
  MeltdownClientMessageSchema,
  MeltdownServerMessageSchema,
  StartOptionsSchema,
  type MeltdownServerMessage,
} from "./gen/meltdown_pb";

export const ROUND_COUNTS = [3, 4] as const;
export type RoundCount = (typeof ROUND_COUNTS)[number];

/** The clock presets the lobby offers, in seconds. The server clamps whatever
 * it is sent, so these are only the friendly choices. */
export const ANSWER_SECONDS = [45, 60, 90] as const;
export const TWIST_SECONDS = [60, 75, 100] as const;
export const VOTE_SECONDS = [20, 30, 45] as const;

export interface MatchOptions {
  rounds: RoundCount;
  pictureRound: boolean;
  family: boolean;
  answerSeconds: number;
  twistSeconds: number;
  voteSeconds: number;
}

/** The spec's recommended defaults: four rounds, the last with pictures,
 * 60 / 75 / 30 second clocks. */
export const DEFAULT_MATCH_OPTIONS: MatchOptions = {
  rounds: 4,
  pictureRound: true,
  family: false,
  answerSeconds: 60,
  twistSeconds: 75,
  voteSeconds: 30,
};

/** The options as StartGame and SetGameOptions carry them. Defaults travel as
 * zero values, which the server reads as "its default". */
export function encodeStartOptions(o: MatchOptions): string {
  return toJsonString(
    StartOptionsSchema,
    create(StartOptionsSchema, {
      rounds: o.rounds,
      noPictureRound: !o.pictureRound,
      content: o.family ? ContentFilter.FAMILY : ContentFilter.UNRESTRICTED,
      answerSeconds: o.answerSeconds,
      twistSeconds: o.twistSeconds,
      voteSeconds: o.voteSeconds,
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
    return {
      rounds: ROUND_COUNTS.find((n) => n === o.rounds) ?? d.rounds,
      pictureRound: !o.noPictureRound,
      family: o.content === ContentFilter.FAMILY,
      answerSeconds: preset(o.answerSeconds, ANSWER_SECONDS, d.answerSeconds),
      twistSeconds: preset(o.twistSeconds, TWIST_SECONDS, d.twistSeconds),
      voteSeconds: preset(o.voteSeconds, VOTE_SECONDS, d.voteSeconds),
    };
  } catch {
    return DEFAULT_MATCH_OPTIONS;
  }
}

export const meltdownDefaultOptions = encodeStartOptions(DEFAULT_MATCH_OPTIONS);

/** Decode one game-event payload string into a typed server message. */
export function decodeMeltdownEvent(payload: string): MeltdownServerMessage {
  return fromJsonString(MeltdownServerMessageSchema, payload);
}

// Every client message goes through here: build it from its oneof case, then
// to JSON. `body` is typed from the generated schema, so a misspelt case or a
// wrong field is a compile error.
type ClientBody = MessageInitShape<typeof MeltdownClientMessageSchema>["body"];

function encode(body: ClientBody): string {
  return toJsonString(MeltdownClientMessageSchema, create(MeltdownClientMessageSchema, { body }));
}

/** This player's answer to their question. */
export const encodeSubmitAnswer = (text: string) => encode({ case: "submitAnswer", value: { text } });

/** One of the pictures this player was offered. */
export const encodePickPicture = (pictureId: string) => encode({ case: "pickPicture", value: { pictureId } });

/** The context for what this player was handed. */
export const encodeSubmitTwist = (text: string) => encode({ case: "submitTwist", value: { text } });

/** A vote for a post. */
export const encodeCastVote = (postId: string) => encode({ case: "castVote", value: { postId } });

/** Host: end the current phase now. */
export const encodeHostNext = () => encode({ case: "hostNext", value: {} });

/** Host: end the match now. */
export const encodeHostEnd = () => encode({ case: "hostEnd", value: {} });

/** Host, on the final screen: back to the lobby. */
export const encodeFinish = () => encode({ case: "finish", value: {} });
