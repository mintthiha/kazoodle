// The characters an account can wear. The pictures are rendered from the models
// in web/art/avatars; see its README to change one or add another.

import type { MessageKey } from "../i18n";
import duckCheer from "./art/duck-cheer.webp";
import duckIcon from "./art/duck-icon.webp";
import duckOffer from "./art/duck-offer.webp";
import frogCheer from "./art/frog-cheer.webp";
import frogIcon from "./art/frog-icon.webp";
import frogOffer from "./art/frog-offer.webp";
import cactusCheer from "./art/cactus-cheer.webp";
import cactusIcon from "./art/cactus-icon.webp";
import cactusOffer from "./art/cactus-offer.webp";
import ghostCheer from "./art/ghost-cheer.webp";
import ghostIcon from "./art/ghost-icon.webp";
import ghostOffer from "./art/ghost-offer.webp";
import toastCheer from "./art/toast-cheer.webp";
import toastIcon from "./art/toast-icon.webp";
import toastOffer from "./art/toast-offer.webp";
import monsterCheer from "./art/monster-cheer.webp";
import monsterIcon from "./art/monster-icon.webp";
import monsterOffer from "./art/monster-offer.webp";
import catCheer from "./art/cat-cheer.webp";
import catIcon from "./art/cat-icon.webp";
import catOffer from "./art/cat-offer.webp";
import penguinCheer from "./art/penguin-cheer.webp";
import penguinIcon from "./art/penguin-icon.webp";
import penguinOffer from "./art/penguin-offer.webp";

export interface Character {
  /** What the server stores: lowercase letters only. Never rename one, or
   * everyone who picked it loses it. */
  id: string;
  /** The flat colour behind it. Light, so that dark ink reads on it, and unlike
   * the character's own colour, so that it stands out. */
  colour: string;
  nameKey: MessageKey;
  lineKey: MessageKey;
  /** Holding its prop out at you. */
  offer: string;
  /** Arms in the air. */
  cheer: string;
  /** Its face, for a round icon. */
  icon: string;
}

export const CAST: readonly Character[] = [
  {
    id: "duck",
    colour: "#7cc4f0",
    nameKey: "avatar.duck.name",
    lineKey: "avatar.duck.line",
    offer: duckOffer,
    cheer: duckCheer,
    icon: duckIcon,
  },
  {
    id: "frog",
    colour: "#ff9fc0",
    nameKey: "avatar.frog.name",
    lineKey: "avatar.frog.line",
    offer: frogOffer,
    cheer: frogCheer,
    icon: frogIcon,
  },
  {
    id: "cactus",
    colour: "#ffc27a",
    nameKey: "avatar.cactus.name",
    lineKey: "avatar.cactus.line",
    offer: cactusOffer,
    cheer: cactusCheer,
    icon: cactusIcon,
  },
  {
    id: "ghost",
    colour: "#a99bf0",
    nameKey: "avatar.ghost.name",
    lineKey: "avatar.ghost.line",
    offer: ghostOffer,
    cheer: ghostCheer,
    icon: ghostIcon,
  },
  {
    id: "toast",
    colour: "#8fd0a0",
    nameKey: "avatar.toast.name",
    lineKey: "avatar.toast.line",
    offer: toastOffer,
    cheer: toastCheer,
    icon: toastIcon,
  },
  {
    id: "monster",
    colour: "#d3e86a",
    nameKey: "avatar.monster.name",
    lineKey: "avatar.monster.line",
    offer: monsterOffer,
    cheer: monsterCheer,
    icon: monsterIcon,
  },
  {
    id: "cat",
    colour: "#6fcdc6",
    nameKey: "avatar.cat.name",
    lineKey: "avatar.cat.line",
    offer: catOffer,
    cheer: catCheer,
    icon: catIcon,
  },
  {
    id: "penguin",
    colour: "#ff9d8a",
    nameKey: "avatar.penguin.name",
    lineKey: "avatar.penguin.line",
    offer: penguinOffer,
    cheer: penguinCheer,
    icon: penguinIcon,
  },
];

/** The character with this id. Undefined for an empty id, and for one that only
 * a newer version of the app knows. */
export function characterFor(id: string): Character | undefined {
  return CAST.find((c) => c.id === id);
}
