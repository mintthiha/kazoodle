import { useEffect, useRef } from "react";

/** Hands in what a player has on screen as their clock reads zero, if they
 * have started on anything. The server waits a moment past the time it shows
 * (timings.grace in rules.go), which is what this lands in. Nothing depends on
 * it arriving: the server ends the phase either way. */
export function useAutoSend(secondsLeft: number | null, ready: boolean, send: () => void) {
  // The latest values, kept in a ref so the effect below runs when the clock
  // hits zero and not on every keystroke.
  const latest = useRef({ ready, send });
  useEffect(() => {
    latest.current = { ready, send };
  });
  const up = secondsLeft === 0;
  useEffect(() => {
    if (up && latest.current.ready) latest.current.send();
  }, [up]);
}
