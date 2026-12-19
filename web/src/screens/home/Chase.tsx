import type { CSSProperties } from "react";
import { CAST } from "../../avatars/cast";
import { RUNNER_SIZE, type Run, SPEED, crossingMs, trackFor } from "./chasePlan";

interface Props {
  run: Run;
  /** The window's width and the frame's scale, for where off-screen is. */
  windowW: number;
  u: number;
}

/** A hop's length, in seconds, per runner in the line. Slightly different, so
 * no two runners land in step. */
const HOP_S = [0.3, 0.27, 0.285];

/**
 * One run of the chase: a line of the cast hopping across the floor. Every
 * slide draws the same run, all mounted in the same render, so their
 * animations keep the same time and a runner carries on unbroken across a
 * slide change.
 *
 * Three nested boxes, one movement each, so no two animations fight over one
 * transform: the runner crosses the track, the hop bounces and squashes, and
 * the picture leans into the run and faces its way.
 */
export function Chase({ run, windowW, u }: Props) {
  const track = trackFor(windowW, u, run.dir);
  const crossing = crossingMs(track);

  return (
    <div className="hs-chase" aria-hidden="true">
      {run.runners.map((r, i) => {
        const who = CAST[r.who];
        // The offer picture holds its prop out on the picture's left, so a
        // chaser running right is mirrored to hold it out in front.
        const face = r.gait === "chase" && run.dir === 1 ? -1 : 1;
        const hop = HOP_S[i % HOP_S.length];
        return (
          <div
            key={i}
            className="hs-runner"
            style={
              {
                width: RUNNER_SIZE,
                height: RUNNER_SIZE,
                "--size": `${RUNNER_SIZE}px`,
                "--from": `${track.from - RUNNER_SIZE / 2}px`,
                "--to": `${track.to - RUNNER_SIZE / 2}px`,
                animationDuration: `${crossing}ms`,
                animationDelay: `${(r.lag / SPEED) * 1000}ms`,
                "--hop": `${hop}s`,
                // Each runner starts its hop at a different point.
                "--hop-at": `${-hop * (i / 3)}s`,
                "--dir": run.dir,
                "--face": face,
              } as CSSProperties
            }
          >
            <span className="hs-runner-shadow" />
            <div className="hs-runner-hop">
              <img className="hs-runner-pic" src={r.gait === "flee" ? who.cheer : who.offer} alt="" draggable={false} />
            </div>
          </div>
        );
      })}
    </div>
  );
}
