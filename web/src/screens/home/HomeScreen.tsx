import { type CSSProperties, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { BRAND } from "../../brand";
import { type Locale, useT } from "../../i18n";
import { GAMES } from "../../games/registry";
import { useReducedMotion } from "../../motion";
import { paletteFor } from "../gamePalette";
import { SkitStage } from "../skits/SkitStage";
import { useSkit } from "../skits/useSkit";
import { AccountButton } from "./AccountButton";
import { GameSlide } from "./GameSlide";
import { CAP_CENTRE, FRAME_W, LAYER_TRAVEL, type Layer, PHONE_CAP_CENTRE, fitWord } from "./slideMath";
import { measureInk, useFontsReady, useStage } from "./stageHooks";
import { useParallax } from "./useParallax";
import { useSlider } from "./useSlider";
import "./fonts.css";
import "./home.css";

interface Props {
  onPick: (gameId: string) => void;
  onPickLocal: (gameId: string) => void;
  onPickScreen: (gameId: string) => void;
  onAccount: () => void;
}

const LOCALES: Locale[] = ["en", "fr"];

/** The opening: the first slide's layers glide in from the right, then the
 * nav and the controls rise into place one after another. */
const INTRO_EASE = "cubic-bezier(0.22, 0.8, 0.3, 1)";
const RISE_FIRST_MS = 250;
const RISE_STEP_MS = 80;

/** Where the cast's feet land, in design pixels: just under the hero on a
 * desktop, and lower on a phone, where the hero fills the width and would
 * hide them. */
const FLOOR = 622;
const PHONE_FLOOR = 730;

// The hub: every game as a full-screen slide in its own colour, its name drawn
// huge behind its cover art. It holds no connection — the socket opens only
// once a game is picked (see GameSession), so browsing costs the server nothing.
export function HomeScreen({ onPick, onPickLocal, onPickScreen, onAccount }: Props) {
  const { t, locale, setLocale } = useT();
  const stage = useStage();
  const reduced = useReducedMotion();
  const fontsReady = useFontsReady();
  const slider = useSlider(GAMES.length, reduced);
  const stageRef = useRef<HTMLDivElement>(null);
  useParallax(stageRef, !reduced);

  const game = GAMES[slider.active];
  const localOnly = !game.online;

  // The cast's scene, the same one on every slide and at the same moment (see
  // SkitStage), so it carries on unbroken through a change of slide. It plays
  // across the whole window, which on a wide one is more than the frame.
  // The exception is a game's own scene: only its slide has that one, so the
  // wipe takes it away with the slide.
  const showing = useSkit(game.id, slider.chosen);
  const ownedBy = showing?.skit.game;
  const halfW = stage.left / stage.u + FRAME_W / 2;
  const lane = { left: FRAME_W / 2 - halfW, right: FRAME_W / 2 + halfW };
  const scene = showing && (
    <SkitStage key={showing.skit.key} showing={showing} lane={lane} floor={stage.phone ? PHONE_FLOOR : FLOOR} />
  );

  // Someone who picked a game gets to see its scene to the end.
  const { hold } = slider;
  const held = ownedBy === game.id && slider.chosen;
  useEffect(() => hold(held), [hold, held]);

  // A name is as wide as the frame allows on a desktop, and 92% of the part
  // of the frame a phone actually shows. Re-measured once the real font is in.
  const limit = stage.phone ? stage.visibleW * 0.92 : FRAME_W - 40;
  const fits = useMemo(
    () => GAMES.map((g) => fitWord(t(g.nameKey), measureInk, limit, stage.phone ? PHONE_CAP_CENTRE : CAP_CENTRE)),
    // fontsReady is not read inside, but measureInk's answer changes with it.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [t, limit, stage.phone, fontsReady],
  );

  const frame: CSSProperties = {
    left: stage.left,
    top: stage.top,
    transform: `scale(${stage.u})`,
  };

  // The underline sits under the active tab, measured from the real buttons so
  // it fits whatever the names are in either language.
  const tabsRef = useRef<HTMLDivElement>(null);
  const [line, setLine] = useState({ x: 0, w: 0 });
  useLayoutEffect(() => {
    const row = tabsRef.current;
    const tab = row?.querySelectorAll<HTMLElement>("[data-tab]")[slider.active];
    if (!row || !tab) return;
    setLine({ x: tab.offsetLeft, w: tab.offsetWidth });
    // On a phone the row scrolls: bring the active tab to its middle.
    row.scrollTo({
      left: tab.offsetLeft - (row.clientWidth - tab.offsetWidth) / 2,
      behavior: reduced ? "auto" : "smooth",
    });
  }, [slider.active, locale, fontsReady, stage, reduced]);

  // Until the fonts are in, the slide and the controls stay hidden, so the
  // opening never plays in a fallback font and then jumps.
  const [introDone, setIntroDone] = useState(reduced);
  const rootRef = useRef<HTMLElement>(null);
  const played = useRef(false);
  useEffect(() => {
    if (!fontsReady || played.current) return;
    played.current = true;
    const root = rootRef.current;
    if (!reduced && root) {
      const first = root.querySelector(".hs-slide");
      for (const el of first?.querySelectorAll<HTMLElement>("[data-layer]") ?? []) {
        const from = LAYER_TRAVEL[el.dataset.layer as Layer] * FRAME_W;
        el.animate([{ transform: `translateX(${from}px)` }, { transform: "translateX(0px)" }], {
          duration: 900,
          easing: INTRO_EASE,
        });
      }
      // The separate `translate` property, not transform, so the rise never
      // fights a control's own transform.
      root.querySelectorAll<HTMLElement>("[data-rise]").forEach((el) => {
        el.animate(
          [
            { opacity: 0, translate: "0 14px" },
            { opacity: 1, translate: "0 0" },
          ],
          {
            duration: 1000,
            delay: RISE_FIRST_MS + Number(el.dataset.rise) * RISE_STEP_MS,
            easing: INTRO_EASE,
            fill: "backwards",
          },
        );
      });
    }
    setIntroDone(true);
  }, [fontsReady, reduced]);

  const { ink } = paletteFor(game);

  return (
    <main
      ref={rootRef}
      className="home-slider"
      data-phone={stage.phone || undefined}
      data-intro={introDone ? undefined : "pending"}
      style={{ "--stage": game.cover, "--ink": ink } as CSSProperties}
    >
      <div className="hs-stage" ref={stageRef} onPointerDown={slider.onStagePointerDown}>
        {GAMES.map((g, i) => (
          <GameSlide
            key={g.id}
            game={g}
            fit={fits[i]}
            frame={frame}
            scene={ownedBy && ownedBy !== g.id ? null : scene}
            ref={slider.slideRef(i)}
          />
        ))}
      </div>

      <div className="hs-ui">
        <header className="hs-head">
          <h1 className="hs-logo" data-rise="0">
            {BRAND.name}
          </h1>
          <button
            className="hs-auto"
            aria-label={t(slider.autoplay ? "home.autoStop" : "home.autoStart")}
            title={t(slider.autoplay ? "home.autoStop" : "home.autoStart")}
            onClick={slider.toggleAutoplay}
            data-rise="2"
          >
            <svg viewBox="0 0 28 28" aria-hidden="true">
              <path d={slider.autoplay ? "M10 7v14 M18 7v14" : "M10 6.5v15l12-7.5z"} />
            </svg>
          </button>
          <AccountButton onClick={onAccount} />
          <div className="hs-lang" role="group" aria-label={t("app.language")} data-rise="2">
            {LOCALES.map((l, i) => (
              <span key={l} className="hs-lang-item">
                {i > 0 && (
                  <span className="hs-sep" aria-hidden="true">
                    |
                  </span>
                )}
                <button aria-pressed={locale === l} onClick={() => setLocale(l)}>
                  {l.toUpperCase()}
                </button>
              </span>
            ))}
          </div>
        </header>

        <nav className="hs-tabs" aria-label={t("home.games")} data-rise="1">
          <div className="hs-tab-row" ref={tabsRef}>
            {GAMES.map((g, i) => (
              <button
                key={g.id}
                data-tab
                className="hs-tab"
                aria-current={i === slider.active ? "true" : undefined}
                onClick={() => slider.goTo(i)}
              >
                {t(g.nameKey)}
              </button>
            ))}
            <span className="hs-underline" style={{ width: line.w, transform: `translateX(${line.x}px)` }} />
          </div>
        </nav>

        <div className="hs-foot">
          {/* Keyed on the game, so a new game's line arrives rather than
              swapping in place. */}
          <div className="hs-about" key={game.id} data-rise="3">
            <p className="hs-hook">{t(game.hookKey)}</p>
            <p className="hs-meta">
              {t("home.players", { min: game.minPlayers })} · {t(game.lengthKey)}
              {localOnly && ` · ${t("home.onePhone")}`}
            </p>
          </div>

          <div className="hs-actions">
            <button
              className="hs-arrow"
              data-dir="prev"
              aria-label={t("home.prev")}
              onClick={() => slider.step(-1)}
              data-rise="4"
            >
              <svg viewBox="0 0 28 28" aria-hidden="true">
                <path d="M24 14H4 M12 6l-8 8 8 8" />
              </svg>
            </button>
            <button
              className="hs-play"
              onClick={() => (localOnly ? onPickLocal(game.id) : onPick(game.id))}
              data-rise="5"
            >
              {t("home.play")}
            </button>
            <button
              className="hs-arrow"
              data-dir="next"
              aria-label={t("home.next")}
              onClick={() => slider.step(1)}
              data-rise="6"
            >
              <svg viewBox="0 0 28 28" aria-hidden="true">
                <path d="M4 14h20 M16 6l8 8-8 8" />
              </svg>
            </button>
          </div>

          {/* Always laid out, empty or not, so the Play row never jumps when
              the next game has fewer ways in. */}
          <div className="hs-more" data-rise="7">
            {game.localView && !localOnly && (
              <button className="hs-link" onClick={() => onPickLocal(game.id)}>
                {t("local.entry")}
              </button>
            )}
            {game.online?.screen && (
              <button className="hs-link" onClick={() => onPickScreen(game.id)}>
                {t("home.bigScreen")}
              </button>
            )}
          </div>
        </div>
      </div>
    </main>
  );
}
