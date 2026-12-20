import { type CSSProperties, useEffect, useLayoutEffect, useRef } from "react";
import { CAST } from "../../avatars/cast";
import { Bubble } from "./Bubble";
import { fitFor } from "./fits";
import type { Showing } from "./director";
import {
  FALL,
  HIT_FRAMES,
  HIT_MS,
  type Lane,
  RISE,
  bubbleFrames,
  flightFrames,
  hopRuns,
  jumpFrames,
  lookFrames,
  moveFrames,
  netFrames,
  place,
  poseFrames,
  shownFrames,
  walkFrames,
} from "./keyframes";
import { REACTIONS } from "./reactions";
import { type Actor, type Flight, SIZE, type Wear } from "./skits";
import { Banana, Beam, Bomb, Boom, Boulder, Trampoline, Ufo } from "./contraptions";
import { Disguise, Heart, NET_H, NET_W, NetArt, Snowball, Tile, Tomato, Volleyball } from "./things";
import { Worn } from "./Worn";
import "./skits.css";

interface Props {
  showing: Showing;
  /** The visible stretch, in this stage's own pixels. */
  lane: Lane;
  /** Where feet land, in this stage's own pixels from its top. */
  floor: number;
}

/** One hop: squashed flat on landing, stretched at the top. */
const HOP_FRAMES: Keyframe[] = [
  { transform: "translateY(0px) scale(1.08, 0.92)", easing: RISE },
  { offset: 0.5, transform: "translateY(-30px) scale(0.96, 1.04)", easing: FALL },
  { transform: "translateY(0px) scale(1.08, 0.92)" },
];
/** The floor shadow shrinking while its owner is in the air. */
const SHADOW_FRAMES: Keyframe[] = [
  { transform: "scale(1)", opacity: 1, easing: RISE },
  { offset: 0.5, transform: "scale(0.6)", opacity: 0.5, easing: FALL },
  { transform: "scale(1)", opacity: 1 },
];
/** Snow bursting outward: big and solid at once, then spreading and fading. */
const SPLAT_FRAMES: Keyframe[] = [
  { transform: "scale(0.7)", opacity: 1 },
  { offset: 0.45, opacity: 1 },
  { transform: "scale(1.7)", opacity: 0 },
];
const SPLAT_MS = 520;

/** Everything an actor puts on during a scene, once each. */
function wardrobe(actor: Actor): Wear[] {
  return [...new Set(actor.wears.map((w) => w.value))].filter((w) => w !== null);
}

function Thing({ flight, lane }: { flight: Flight; lane: Lane }) {
  switch (flight.kind) {
    case "snow":
      return <Snowball />;
    case "ball":
      return <Volleyball />;
    case "tomato":
      return <Tomato />;
    case "heart":
      return <Heart />;
    case "disguise":
      return <Disguise />;
    case "tile":
      return <Tile letter={flight.letter ?? ""} />;
    case "banana":
      return <Banana />;
    case "bomb":
      return <Bomb />;
    case "boom":
      return <Boom />;
    case "boulder":
      return <Boulder back={place(lane, flight.to.at) < place(lane, flight.from.at)} />;
    case "trampoline":
      return <Trampoline />;
    case "ufo":
      return <Ufo />;
    case "beam":
      return <Beam />;
  }
}

/** Plays a tapped character's reaction (reactions.ts) over whatever the scene
 * has it doing. A tap in the middle of one is ignored rather than starting it
 * again, which would snap the character back to the floor. */
function react(box: HTMLElement, id: string) {
  const reaction = REACTIONS[id];
  const reply = box.querySelector(".sk-reply");
  if (!reaction || !reply || reply.getAnimations().length > 0) return;
  const { duration, lift, turn, cheer } = reaction;
  reply.animate(bubbleFrames(duration), duration);
  if (lift) box.querySelector(".sk-lift")?.animate(lift, duration);
  if (turn) box.querySelector(".sk-turn")?.animate(turn, duration);
  if (cheer) {
    // Started after the scene's own pose track, so these win until they end.
    box.querySelector(".sk-offer")?.animate({ opacity: [0, 0] }, duration);
    box.querySelector(".sk-cheer")?.animate({ opacity: [1, 1] }, duration);
  }
}

/**
 * Plays one scene (skits.ts). It draws everyone and everything in the scene
 * once, then hands all the movement to the browser as Web Animations: the
 * same idea as CSS animations, started from code. React renders this once per
 * scene; nothing here re-renders while it plays.
 *
 * Every animation's startTime is set to the scene's start, so it plays from
 * wherever the scene has got to. Two stages drawing the same scene are always
 * at the same moment of it, even when one of them appeared later.
 *
 * Each actor is boxes inside boxes, one movement each, so no two animations
 * fight over one transform: across the screen, up in a jump, the bounce of a
 * hop, the shake of a hit, what a tap sets off, a tumble, and which way it
 * faces.
 */
export function SkitStage({ showing, lane, floor }: Props) {
  const root = useRef<HTMLDivElement>(null);
  const { skit, start } = showing;
  // Watched by its two numbers, not the object, which a caller may build anew
  // on every render.
  const { left, right } = lane;

  // A layout effect, so the animations are in place before the first paint
  // and nobody is ever seen standing at the stage's left edge for a frame.
  useLayoutEffect(() => {
    const el = root.current;
    if (!el) return;
    const lane = { left, right };
    const playing: Animation[] = [];
    const run = (target: Element | null, frames: Keyframe[], timing: KeyframeAnimationOptions) => {
      if (!target) return;
      const a = target.animate(frames, timing);
      a.startTime = start;
      playing.push(a);
    };
    const whole: KeyframeAnimationOptions = { duration: skit.duration, fill: "both" };

    skit.actors.forEach((actor, i) => {
      const box = el.querySelector(`[data-actor="${i}"]`);
      if (!box) return;
      const part = (name: string) => box.querySelector(`.sk-${name}`);
      run(box, walkFrames(actor.legs, skit.duration, lane), whole);
      run(part("jump"), jumpFrames(actor.jumps, skit.duration), whole);
      for (const hop of hopRuns(actor.legs)) {
        run(part("hop"), HOP_FRAMES, hop);
        run(part("shadow"), SHADOW_FRAMES, hop);
      }
      for (const t of actor.hits) run(part("react"), HIT_FRAMES, { delay: t, duration: HIT_MS });
      for (const m of actor.moves) run(part("move"), moveFrames(m), { delay: m.t0, duration: m.t1 - m.t0 });
      run(part("look"), lookFrames(actor, skit.duration, lane), whole);
      run(part("offer"), poseFrames(actor, skit.duration, "offer"), whole);
      run(part("cheer"), poseFrames(actor, skit.duration, "cheer"), whole);
      wardrobe(actor).forEach((wear, k) => {
        run(box.querySelector(`[data-wear="${k}"]`), shownFrames(actor.wears, wear, skit.duration), whole);
      });
      actor.says.forEach((s, k) => {
        const ms = s.t1 - s.t0;
        run(box.querySelector(`[data-say="${k}"]`), bubbleFrames(ms), { delay: s.t0, duration: ms });
      });
    });

    skit.flights.forEach((f, i) => {
      const box = el.querySelector(`[data-flight="${i}"]`);
      if (!box) return;
      const { x, y, grow } = flightFrames(f, lane);
      const timing = { delay: f.t0, duration: f.t1 - f.t0 };
      // Visible only while it flies: it is see-through when not animating.
      run(
        box,
        x.map((k) => ({ ...k, opacity: 1 })),
        timing,
      );
      run(box.querySelector(".sk-grow"), grow, timing);
      run(box.querySelector(".sk-arc"), y, timing);
      if (f.splat) run(el.querySelector(`[data-splat="${i}"]`), SPLAT_FRAMES, { delay: f.t1, duration: SPLAT_MS });
    });

    skit.nets.forEach((net, i) => {
      run(el.querySelector(`[data-net="${i}"]`), netFrames(net, skit.duration), whole);
    });

    // A new scene, or the stage resized or taken away: stop this one's
    // animations, so none of them keeps running on an element no one sees.
    return () => playing.forEach((a) => a.cancel());
  }, [skit, start, left, right]);

  // A tap on one of the cast makes it react. Heard on the window and looked up
  // by place, because on the join screen the cast stands behind the page, whose
  // own boxes would swallow the tap. On the press, not the click: most of the
  // time they are running, and would be gone from under the finger by then.
  useEffect(() => {
    const onDown = (e: PointerEvent) => {
      if (!e.isPrimary || e.button !== 0) return;
      for (const hit of document.elementsFromPoint(e.clientX, e.clientY)) {
        // A control in front of one of them gets the tap to itself.
        if (hit.closest("button, a, input, label, select, textarea")) return;
        const box = root.current?.contains(hit) ? hit.closest<HTMLElement>("[data-actor]") : null;
        if (box) return react(box, CAST[skit.actors[Number(box.dataset.actor)].who].id);
      }
    };
    window.addEventListener("pointerdown", onDown);
    return () => window.removeEventListener("pointerdown", onDown);
  }, [skit]);

  return (
    <div className="sk-stage" ref={root} aria-hidden="true" style={{ "--sk-size": `${SIZE}px` } as CSSProperties}>
      {skit.nets.map((net, i) => (
        <div
          key={i}
          className="sk-net"
          data-net={i}
          style={{ left: place(lane, net.at) - NET_W / 2, top: floor - NET_H }}
        >
          <NetArt />
        </div>
      ))}

      {skit.actors.map((actor, i) => {
        const who = CAST[actor.who];
        const head = { top: `${fitFor(who.id).top}%` };
        return (
          <div key={i} className="sk-actor" data-actor={i} style={{ top: floor - 0.925 * SIZE }}>
            <span className="sk-shadow" />
            <div className="sk-jump">
              <div className="sk-hop">
                <div className="sk-react">
                  <div className="sk-lift">
                    <div className="sk-turn">
                      <div className="sk-move">
                        <div className="sk-look">
                          <img className="sk-offer" src={who.offer} alt="" draggable={false} />
                          <img className="sk-cheer" src={who.cheer} alt="" draggable={false} />
                          {wardrobe(actor).map((wear, k) => (
                            <div key={wear} className="sk-wear" data-wear={k}>
                              <Worn wear={wear} id={who.id} />
                            </div>
                          ))}
                        </div>
                      </div>
                    </div>
                    {actor.says.map((s, k) => (
                      <div key={k} className="sk-say" data-say={k} style={head}>
                        <Bubble mark={s.mark} />
                      </div>
                    ))}
                    {REACTIONS[who.id] && (
                      <div className="sk-say sk-reply" style={head}>
                        <Bubble mark={REACTIONS[who.id].mark} />
                      </div>
                    )}
                  </div>
                </div>
              </div>
            </div>
          </div>
        );
      })}

      {skit.flights.map((f, i) => (
        <div key={i} className="sk-flight" data-flight={i} data-kind={f.kind} style={{ top: floor }}>
          <div className="sk-grow">
            <div className="sk-arc">
              <Thing flight={f} lane={lane} />
            </div>
          </div>
        </div>
      ))}

      {skit.flights.map(
        (f, i) =>
          f.splat && (
            <div
              key={i}
              className="sk-splat"
              data-kind={f.kind}
              data-splat={i}
              style={{ left: place(lane, f.to.at, f.to.dx), top: floor - f.to.y }}
            >
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
            </div>
          ),
      )}
    </div>
  );
}
