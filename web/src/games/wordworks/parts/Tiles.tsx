import type { CSSProperties } from "react";
import { TileKind, type Tile } from "../gen/wordworks_pb";
import type { People } from "./people";

// A word tile, the one material of this game: a paper slip with a word on it.
// A tile that belongs to nobody (a house word, a helper) is drawn as an
// outline instead, so it never passes for someone's contribution.

/** The data-kind a tile is drawn with. */
function kindOf(tile: Tile): "word" | "house" | "helper" {
  switch (tile.kind) {
    case TileKind.HOUSE:
      return "house";
    case TileKind.HELPER:
      return "helper";
    default:
      return "word";
  }
}

/** One tile, read-only, for ballots and results. With people and an owner
 * known, the tile wears its writer's hue, so the results can show at a glance
 * whose words an answer used. */
export function TileSlip({ tile, people }: { tile: Tile; people?: People }) {
  const owned = people && tile.sourceId;
  return (
    <span
      className="ww-tile"
      data-kind={kindOf(tile)}
      data-owned={owned ? "true" : undefined}
      style={owned ? ({ "--hue": people.hueFor(tile.sourceId) } as CSSProperties) : undefined}
      title={owned ? people.nameFor(tile.sourceId) : undefined}
    >
      {tile.text}
    </span>
  );
}

/** An answer as a row of tiles, with its sentence for screen readers: the
 * tiles are what is seen, the sentence is what is read. */
export function AnswerTiles({ tiles, text, people }: { tiles: Tile[]; text: string; people?: People }) {
  if (tiles.length === 0) return <p className="ww-answer-text">{text}</p>;
  return (
    <p className="ww-answer-tiles">
      <span className="visually-hidden">{text}</span>
      <span aria-hidden="true" className="ww-tile-row">
        {tiles.map((t, i) => (
          <TileSlip key={`${t.id}-${i}`} tile={t} people={people} />
        ))}
      </span>
    </p>
  );
}

interface ButtonProps {
  tile: Tile;
  /** In the answer already, or used up this round: tapping does nothing. */
  used?: boolean;
  spent?: boolean;
  /** Picked up in the answer strip, ready to move. */
  picked?: boolean;
  onPress: () => void;
  label?: string;
}

/** A tile you can tap: in your pool to add it, in your answer to pick it up.
 * A real button, so it is reachable by keyboard and announced as one. */
export function TileButton({ tile, used = false, spent = false, picked, onPress, label }: ButtonProps) {
  return (
    <button
      type="button"
      className="ww-tile ww-tile-button"
      data-kind={kindOf(tile)}
      data-used={used}
      data-spent={spent}
      aria-pressed={picked}
      aria-label={label}
      disabled={used || spent}
      onClick={onPress}
    >
      {tile.text}
    </button>
  );
}
