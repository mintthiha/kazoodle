import { type CSSProperties, useRef, useState } from "react";
import { CAST } from "../../avatars/cast";
import { BRAND } from "../../brand";
import { useReducedMotion } from "../../motion";
import { CROWD_SIZE, pickCrowd } from "./lineup";
import { useGaze } from "./useGaze";
import { useInlineSvg } from "./useInlineSvg";

// The cast, peeking over the top of the login form, in front of the name. The form
// is drawn on top of them, so their legs are hidden behind it like a counter.
// While a password is being typed they duck down out of sight. With a mouse, their
// eyes follow it, and the one under it pops up a little.
export function Crowd({ hiding }: { hiding: boolean }) {
  // Picked once per visit, not on every render, or they would swap while typing.
  const [crowd] = useState(() => pickCrowd(CAST, CROWD_SIZE));
  const ref = useRef<HTMLDivElement>(null);
  useGaze(ref, !useReducedMotion());

  return (
    // Decoration: the form says everything, so a screen reader skips this.
    <div className="ac-crowd" data-hiding={hiding} aria-hidden="true" ref={ref}>
      <p className="ac-word">{BRAND.name}</p>
      {crowd.map((c, i) => (
        <div className="ac-fig" key={c.id} style={{ "--slot": i } as CSSProperties}>
          <div className="ac-duck">
            <Drawing src={c.offer} />
          </div>
        </div>
      ))}
    </div>
  );
}

/** One of them: a plain picture at first, swapped for the same drawing inline as
 * soon as its text arrives, so its pupils can move. */
function Drawing({ src }: { src: string }) {
  const svg = useInlineSvg(src);
  if (!svg) return <img src={src} alt="" draggable={false} decoding="async" />;
  // Safe: it is one of our own drawings from the bundle, never anything a user sent.
  return <div className="ac-art" dangerouslySetInnerHTML={{ __html: svg }} />;
}
