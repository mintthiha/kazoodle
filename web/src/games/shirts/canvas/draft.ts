// The drawing in progress, kept in sessionStorage so a reload, a crashed tab or
// a phone that killed the page in the background does not lose a half-finished
// picture. Only ever a convenience: storage can be full, blocked or missing
// (private mode, a test runner), so every access is wrapped and a failure just
// means no draft.

import type { PadStroke } from "./history";

const PREFIX = "shirts:draft:";

/** Which drawing a draft belongs to: one room, one round, one slot. */
export function draftKey(roomCode: string, round: number, index: number): string {
  return `${PREFIX}${roomCode}:${round}:${index}`;
}

export function loadDraft(key: string): PadStroke[] | null {
  try {
    const raw = sessionStorage.getItem(key);
    if (!raw) return null;
    const parsed: unknown = JSON.parse(raw);
    return Array.isArray(parsed) ? (parsed as PadStroke[]) : null;
  } catch {
    return null;
  }
}

export function saveDraft(key: string, strokes: PadStroke[]): void {
  try {
    if (strokes.length === 0) sessionStorage.removeItem(key);
    else sessionStorage.setItem(key, JSON.stringify(strokes));
  } catch {
    // Full or blocked: the draft is only a convenience.
  }
}

export function clearDraft(key: string): void {
  try {
    sessionStorage.removeItem(key);
  } catch {
    // As above.
  }
}
