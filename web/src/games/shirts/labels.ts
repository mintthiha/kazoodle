import type { MessageKey } from "../../i18n";
import { TextPlacement } from "./gen/shirts_pb";

// Translation keys for things the server sends as plain values. Typed as
// MessageKey so a key missing from the catalogue is a compile error.

/** The drawing ideas, by the key the server sends (server: rules.go ideas). */
export const IDEA_KEYS: Record<string, MessageKey> = {
  cat: "ss.idea.cat",
  dragon: "ss.idea.dragon",
  robot: "ss.idea.robot",
  pizza: "ss.idea.pizza",
  ghost: "ss.idea.ghost",
  dinosaur: "ss.idea.dinosaur",
  alien: "ss.idea.alien",
  cactus: "ss.idea.cactus",
  shark: "ss.idea.shark",
  taco: "ss.idea.taco",
  wizard: "ss.idea.wizard",
  volcano: "ss.idea.volcano",
  snail: "ss.idea.snail",
  rocket: "ss.idea.rocket",
  banana: "ss.idea.banana",
  octopus: "ss.idea.octopus",
  skeleton: "ss.idea.skeleton",
  cloud: "ss.idea.cloud",
  frog: "ss.idea.frog",
  unicorn: "ss.idea.unicorn",
  burger: "ss.idea.burger",
  moon: "ss.idea.moon",
  bee: "ss.idea.bee",
  penguin: "ss.idea.penguin",
  toaster: "ss.idea.toaster",
  mushroom: "ss.idea.mushroom",
  crab: "ss.idea.crab",
  sloth: "ss.idea.sloth",
  cupcake: "ss.idea.cupcake",
  knight: "ss.idea.knight",
  duck: "ss.idea.duck",
  llama: "ss.idea.llama",
};

/** Names for the ink palette, in palette order, for screen readers. */
export const INK_NAMES: MessageKey[] = [
  "ss.colour.black",
  "ss.colour.white",
  "ss.colour.red",
  "ss.colour.orange",
  "ss.colour.yellow",
  "ss.colour.green",
  "ss.colour.blue",
  "ss.colour.purple",
  "ss.colour.pink",
  "ss.colour.brown",
];

/** Names for the shirt palette, in palette order. */
export const SHIRT_NAMES: MessageKey[] = [
  "ss.colour.white",
  "ss.colour.black",
  "ss.colour.grey",
  "ss.colour.red",
  "ss.colour.navy",
  "ss.colour.green",
  "ss.colour.gold",
  "ss.colour.pink",
  "ss.colour.sky",
  "ss.colour.orange",
];

export const PLACEMENT_LABELS: { value: TextPlacement; key: MessageKey }[] = [
  { value: TextPlacement.TOP, key: "ss.design.textTop" },
  { value: TextPlacement.MIDDLE, key: "ss.design.textMiddle" },
  { value: TextPlacement.BOTTOM, key: "ss.design.textBottom" },
];
