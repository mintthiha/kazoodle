import type { CSSProperties, ReactNode, Ref } from "react";
import { useT } from "../../i18n";
import type { GameListing } from "../../games/registry";
import { GameCover } from "./GameCover";
import { SLOTS, bobFor, propsFor } from "./pieces";
import type { WordFit } from "./slideMath";

interface Props {
  game: GameListing;
  fit: WordFit;
  /** Where the design frame sits and how big it is drawn: the same for every slide. */
  frame: CSSProperties;
  /** The cast's scene on the floor, the same on every slide; null between
   * scenes, and on the other slides while one game's own scene plays. */
  scene: ReactNode;
  ref: Ref<HTMLElement>;
}

/** How much each game's cover is blown up to stand in the middle of its slide.
 * The covers were drawn for a shelf tile and differ in size, so each gets its
 * own. A game added later gets the default until someone looks at it. */
const HERO_SCALE: Record<string, number> = {
  imposter: 1.55,
  wavelength: 1.7,
  fibblash: 1.55,
  shirts: 1.9,
  meltdown: 1.85,
  friendprint: 1.9,
  encore: 1.9,
  wordworks: 1.9,
  lastcall: 1.9,
};

/** The soft floor shadows, as centre x, centre y, width and height in design
 * pixels: one under the hero and one under each low piece. */
const SHADOWS = [
  [345, 650, 170, 24],
  [720, 668, 380, 30],
  [1298, 638, 160, 22],
  [1045, 770, 150, 22],
] as const;

/** One game's slide: its colour, its name drawn huge behind its cover, and its
 * props floating round it, with the cast now and then playing a little scene
 * on the floor in between. Five layers, back to front, each moved as one
 * by the slider so that a change has depth (see useSlider); the scene sits
 * between the first two and holds still through a change.
 *
 * The giant name is the slide's heading. A hidden slide is visibility: hidden,
 * so only the current game's heading is ever read out. */
export function GameSlide({ game, fit, frame, scene, ref }: Props) {
  const { t } = useT();
  const props = propsFor(game.id, t);

  const pieces = (corner: boolean) =>
    SLOTS.map((slot, i) => {
      if (Boolean(slot.corner) !== corner) return null;
      const bob = bobFor(i);
      return (
        <div
          key={i}
          className="hs-piece"
          // The tilt is set on the piece, not the bob, so a hovered piece
          // can read it too and straighten up.
          style={
            {
              left: slot.x,
              top: slot.y,
              width: slot.w,
              fontSize: slot.w / 6,
              "--rot": `${slot.rot}deg`,
            } as CSSProperties
          }
        >
          <div
            className="hs-bob"
            style={{
              animationDuration: `${bob.duration}s`,
              animationDelay: `${bob.delay}s`,
            }}
          >
            {props[slot.prop]}
          </div>
        </div>
      );
    });

  return (
    // A game's own accent and ink are set on its slide alone, so they recolour
    // that game's cover and props and nothing else on the hub. The ink is set
    // here as well as on the hub's root because the root only holds the
    // current game's: mid-wipe, the outgoing slide would otherwise take the
    // incoming game's ink.
    <section
      ref={ref}
      className="hs-slide"
      style={
        {
          backgroundColor: game.cover,
          ...(game.accent && { "--accent": game.accent }),
          ...(game.ink && { "--ink": game.ink }),
        } as CSSProperties
      }
    >
      <div className="hs-frame" style={frame}>
        <div className="hs-layer" data-layer="word">
          <h2
            className="hs-word"
            style={{
              top: fit.top,
              fontSize: fit.size,
              letterSpacing: `${fit.spacing}em`,
              lineHeight: fit.lineHeight,
            }}
          >
            {fit.lines.map((line, i) => (
              <span key={i} className="hs-word-line">
                {line}
                {i < fit.lines.length - 1 ? " " : ""}
              </span>
            ))}
          </h2>
        </div>

        {/* Not a data-layer: the slider leaves it where it is through a change,
            on both slides, so each of the cast is in the same place on the old slide
            and the new one and the wipe passes over it without a seam. On a
            phone it is drawn in front of the hero instead (home.css). */}
        <div className="hs-layer hs-scene-layer" aria-hidden="true">
          {scene}
        </div>

        <div className="hs-layer" data-layer="shadow" aria-hidden="true">
          {SHADOWS.map(([cx, cy, w, h], i) => (
            <span key={i} className="hs-shadow" style={{ left: cx - w / 2, top: cy - h / 2, width: w, height: h }} />
          ))}
        </div>

        <div className="hs-layer" data-layer="hero">
          <div className="hs-hero" style={{ "--hero-scale": HERO_SCALE[game.id] ?? 1.8 } as CSSProperties}>
            <GameCover gameId={game.id} name={t(game.nameKey)} />
          </div>
        </div>

        <div className="hs-layer" data-layer="pieces" aria-hidden="true">
          {pieces(false)}
        </div>
        <div className="hs-layer" data-layer="corner" aria-hidden="true">
          {pieces(true)}
        </div>
      </div>
    </section>
  );
}
