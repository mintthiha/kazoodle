import { useMemo, useState } from "react";
import { useT, type MessageKey } from "../../../i18n";
import {
  draftProblem,
  edit,
  emptyDraft,
  joinTiles,
  shuffled,
  sortedTiles,
  starterIds,
  type Draft,
  type DraftProblem,
  type EditorAction,
} from "../editor";
import { TileKind, type AnswerPhase, type Tile, type YourPool } from "../gen/wordworks_pb";
import { TileButton } from "./Tiles";

interface Props {
  phase: AnswerPhase;
  pool: YourPool;
  /** The draft the server last saved, to start from after a reload. */
  saved: string[] | null;
  paused: boolean;
  sending: boolean;
  serverError: MessageKey | null;
  /** Called with the answer as it stands after every change, to save it. */
  onDraft: (ids: string[]) => void;
  onSubmit: (ids: string[]) => void;
}

// The answer builder: an answer strip on top, the pool below, and the
// controls between. Tap a pool tile to add it; tap a tile in the answer to
// pick it up, then move it or take it out. With a tile picked up, the next
// tile added goes in right after it, which is how a word gets into the middle
// of a sentence.
//
// The rules of every tap are in editor.ts; this component holds the draft and
// the pool's order in state, and tells the server about the draft after every
// change, so a reload or the clock running out loses nothing.
export function Builder({ phase, pool, saved, paused, sending, serverError, onDraft, onSubmit }: Props) {
  const { t, locale } = useT();
  const byId = useMemo(() => new Map<string, Tile>([...pool.tiles, ...pool.helpers].map((tl) => [tl.id, tl])), [pool]);
  const spent = useMemo(() => new Set(pool.spentIds), [pool]);
  // Starts from what the server saved, if this phone reloaded mid-answer.
  const [draft, setDraft] = useState<Draft>(() =>
    edit(emptyDraft, { type: "restore", ids: (saved ?? []).filter((id) => byId.has(id)) }, phase.maxTiles),
  );
  // The pool's order on screen. Shuffle and Sort only change this; the
  // server never hears about it.
  const [order, setOrder] = useState<Tile[]>(pool.tiles);

  const apply = (a: EditorAction) => {
    const next = edit(draft, a, phase.maxTiles);
    setDraft(next);
    if (next.ids.join(",") !== draft.ids.join(",")) onDraft(next.ids);
  };

  const texts = draft.ids.map((id) => byId.get(id)?.text ?? "");
  const problem = draftProblem(draft.ids, (id) => byId.get(id)?.kind, phase);
  const picked = draft.picked;
  const available = pool.tiles.filter((tl) => !spent.has(tl.id)).map((tl) => tl.id);
  const houseShown = pool.tiles.some((tl) => tl.kind === TileKind.HOUSE);

  return (
    <div className="ww-builder">
      <section className="ww-strip" aria-label={t("ww.answer.yours")}>
        <div className="ww-strip-head">
          <h2>{t("ww.answer.yours")}</h2>
          <p className="status num">{t("ww.answer.count", { n: draft.ids.length, max: phase.maxTiles })}</p>
        </div>
        {draft.ids.length === 0 ? (
          <p className="ww-strip-empty">{t("ww.answer.empty")}</p>
        ) : (
          <>
            <div className="ww-tile-wrap">
              {draft.ids.map((id, i) => {
                const tile = byId.get(id);
                return tile ? (
                  <TileButton key={id} tile={tile} picked={picked === i} onPress={() => apply({ type: "pick", index: i })} />
                ) : null;
              })}
            </div>
            {/* What it reads as, for everyone and for screen readers, who
                hear the sentence once rather than tile by tile. */}
            <p className="ww-preview" aria-live="polite">
              {joinTiles(texts, locale)}
            </p>
          </>
        )}
        <div className="ww-strip-tools">
          <button
            className="secondary"
            disabled={picked === null || picked === 0}
            onClick={() => apply({ type: "move", by: -1 })}
          >
            {t("ww.answer.left")}
          </button>
          <button
            className="secondary"
            disabled={picked === null || picked === draft.ids.length - 1}
            onClick={() => apply({ type: "move", by: 1 })}
          >
            {t("ww.answer.right")}
          </button>
          <button className="secondary" disabled={picked === null} onClick={() => apply({ type: "remove" })}>
            {t("ww.answer.remove")}
          </button>
        </div>
      </section>

      <section className="ww-pool" aria-label={t("ww.answer.pool")}>
        <div className="ww-pool-tools">
          <button className="secondary" onClick={() => setOrder(shuffled(order, Math.random))}>
            {t("ww.answer.shuffle")}
          </button>
          <button className="secondary" onClick={() => setOrder(sortedTiles(order, locale))}>
            {t("ww.answer.sort")}
          </button>
          <button
            className="secondary"
            disabled={draft.ids.length >= phase.maxTiles}
            onClick={() => apply({ type: "starter", ids: starterIds(available, draft.ids, Math.random) })}
          >
            {t("ww.answer.starter")}
          </button>
          <button className="secondary" disabled={draft.ids.length === 0} onClick={() => apply({ type: "clear" })}>
            {t("ww.answer.clear")}
          </button>
        </div>
        <h2>{t("ww.answer.pool")}</h2>
        <div className="ww-tile-wrap">
          {order.map((tile) => (
            <TileButton
              key={tile.id}
              tile={tile}
              used={draft.ids.includes(tile.id)}
              spent={spent.has(tile.id)}
              onPress={() => apply({ type: "add", id: tile.id })}
            />
          ))}
        </div>
        {houseShown && <p className="status ww-legend">{t("ww.answer.house")}</p>}
        {spent.size > 0 && <p className="status ww-legend">{t("ww.answer.spent")}</p>}
        {pool.helpers.length > 0 && (
          <>
            <h2>{t("ww.answer.helpers")}</h2>
            <div className="ww-tile-wrap">
              {pool.helpers.map((tile) => (
                <TileButton
                  key={tile.id}
                  tile={tile}
                  used={draft.ids.includes(tile.id)}
                  onPress={() => apply({ type: "add", id: tile.id })}
                />
              ))}
            </div>
          </>
        )}
      </section>

      <div className="dock">
        {serverError && <p className="hint">{t(serverError)}</p>}
        <button
          className="primary"
          disabled={problem !== null || sending || paused}
          onClick={() => onSubmit(draft.ids)}
        >
          {problem ? problemLabel(problem, phase, t) : t("ww.answer.submit")}
        </button>
        {phase.autoSubmit && <p className="status ww-dock-note">{t("ww.answer.autoHelp")}</p>}
      </div>
    </div>
  );
}

/** What the submit button says while the draft cannot be sent. */
function problemLabel(p: DraftProblem, phase: AnswerPhase, t: ReturnType<typeof useT>["t"]): string {
  switch (p) {
    case "tooFew":
      return t("ww.answer.tooFew", { n: phase.minTiles });
    case "tooMany":
      return t("ww.answer.tooMany");
    case "onlyHelpers":
      return t("ww.answer.onlyHelpers");
    case "tooManyHelpers":
      return t("ww.answer.tooManyHelpers", { n: phase.maxHelpers });
  }
}
