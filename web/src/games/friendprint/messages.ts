// Friendprint's wire messages, carried inside the core protocol's GameEvent /
// GameAction envelopes as proto3 JSON. Shapes come from ./gen/friendprint_pb,
// never hand-written.

import { create, fromJsonString, toJsonString, type MessageInitShape } from "@bufbuild/protobuf";
import {
  FriendprintClientMessageSchema,
  FriendprintServerMessageSchema,
  StartOptionsSchema,
  type FriendprintServerMessage,
} from "./gen/friendprint_pb";

export const ROUND_COUNTS = [2, 3, 4] as const;
export type RoundCount = (typeof ROUND_COUNTS)[number];

/** The pace presets the lobby offers: seconds added to the matching clock for
 * every role on the ballot. The server clamps whatever it is sent, so these
 * are only the friendly choices. */
export const PACES = [6, 10, 15] as const;
export type Pace = (typeof PACES)[number];

export interface MatchOptions {
  rounds: RoundCount;
  secondsPerRole: Pace;
}

/** The brief's recommended match: three rounds, at an unhurried pace. */
export const DEFAULT_MATCH_OPTIONS: MatchOptions = { rounds: 3, secondsPerRole: 10 };

/** The options as StartGame and SetGameOptions carry them. */
export function encodeStartOptions(o: MatchOptions): string {
  return toJsonString(
    StartOptionsSchema,
    create(StartOptionsSchema, { rounds: o.rounds, secondsPerRole: o.secondsPerRole }),
  );
}

/** The inverse of encodeStartOptions. Empty, malformed or unknown input decodes
 * to the defaults rather than throwing: a stray payload must not crash the lobby. */
export function decodeStartOptions(json: string): MatchOptions {
  if (!json) return DEFAULT_MATCH_OPTIONS;
  try {
    const o = fromJsonString(StartOptionsSchema, json);
    return {
      rounds: ROUND_COUNTS.find((n) => n === o.rounds) ?? DEFAULT_MATCH_OPTIONS.rounds,
      secondsPerRole: PACES.find((n) => n === o.secondsPerRole) ?? DEFAULT_MATCH_OPTIONS.secondsPerRole,
    };
  } catch {
    return DEFAULT_MATCH_OPTIONS;
  }
}

export const friendprintDefaultOptions = encodeStartOptions(DEFAULT_MATCH_OPTIONS);

/** Decode one game-event payload string into a typed server message. */
export function decodeFriendprintEvent(payload: string): FriendprintServerMessage {
  return fromJsonString(FriendprintServerMessageSchema, payload);
}

// Every client message goes through here: build it from its oneof case, then
// to JSON. `body` is typed from the generated schema, so a misspelt case or a
// wrong field is a compile error.
type ClientBody = MessageInitShape<typeof FriendprintClientMessageSchema>["body"];

function encode(body: ClientBody): string {
  return toJsonString(FriendprintClientMessageSchema, create(FriendprintClientMessageSchema, { body }));
}

/** A vote for one of the themes on offer. */
export const encodeVoteTheme = (themeId: string) => encode({ case: "voteTheme", value: { themeId } });

/** This player's ballot as it stands: role id -> player id. */
export const encodeSaveBallot = (assignments: Record<string, string>) =>
  encode({ case: "saveBallot", value: { assignments } });

/** Lock the saved ballot. */
export const encodeLockIn = () => encode({ case: "lockIn", value: {} });

/** A tied player's one-word defence. */
export const encodeSubmitDefence = (word: string) => encode({ case: "submitDefence", value: { word } });

/** A tie-break vote for one of the tied players. */
export const encodeVoteTie = (playerId: string) => encode({ case: "voteTie", value: { playerId } });

/** Host: end the current phase now. */
export const encodeHostNext = () => encode({ case: "hostNext", value: {} });

/** Host: end the match now. */
export const encodeHostEnd = () => encode({ case: "hostEnd", value: {} });

/** Host, on the final screen: back to the lobby. */
export const encodeFinish = () => encode({ case: "finish", value: {} });
