import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

// The real answer to a Fibblash question, read from the server's own question
// bank. Phones never learn the truth (that is the game), so a test that wants
// to type it has to look it up the way a player who peeked would.

const BANK = fileURLToPath(new URL("../../../server/internal/games/fibblash/bank.go", import.meta.url));

// A Go string literal: anything but a quote or backslash, or an escape.
const STR = String.raw`"((?:[^"\\]|\\.)*)"`;
// An entry whose prompt is followed straight away by an answer: REAL and
// HYBRID questions. CREATIVE ones have no answer line, so they never match.
const ENTRY = new RegExp(String.raw`prompt:\s*l\(${STR},\s*${STR}\),\s*answer:\s*l\(${STR}`, "g");

/** Go and JSON escape a string's quotes and backslashes the same way. */
const unquote = (s: string): string => JSON.parse(`"${s}"`) as string;

/** The English answer to the question whose prompt reads `shown` on screen,
 * where the blank is drawn as an element and so is missing from the text. */
export function truthFor(shown: string): string {
  const flat = (s: string) => s.replace(/_{2,}/g, "").replace(/\s+/g, " ").trim();
  const want = flat(shown);
  for (const m of readFileSync(BANK, "utf8").matchAll(ENTRY)) {
    if (flat(unquote(m[1])) === want) return unquote(m[3]);
  }
  throw new Error(`no bank entry has the prompt: ${shown}`);
}
