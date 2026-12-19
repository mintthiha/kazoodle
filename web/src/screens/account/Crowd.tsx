import { type CSSProperties, useState } from "react";
import { CAST } from "../../avatars/cast";
import { BRAND } from "../../brand";
import { CROWD_SIZE, pickCrowd } from "./lineup";

// The cast, peeking over the top of the login form, in front of the name. The form
// is drawn on top of them, so their legs are hidden behind it like a counter.
// While a password is being typed they duck down out of sight.
export function Crowd({ hiding }: { hiding: boolean }) {
  // Picked once per visit, not on every render, or they would swap while typing.
  const [crowd] = useState(() => pickCrowd(CAST, CROWD_SIZE));

  return (
    // Decoration: the form says everything, so a screen reader skips this.
    <div className="ac-crowd" data-hiding={hiding} aria-hidden="true">
      <p className="ac-word">{BRAND.name}</p>
      {crowd.map((c, i) => (
        <div className="ac-fig" key={c.id} style={{ "--slot": i } as CSSProperties}>
          <div className="ac-duck">
            <img src={c.offer} alt="" draggable={false} decoding="async" />
          </div>
        </div>
      ))}
    </div>
  );
}
