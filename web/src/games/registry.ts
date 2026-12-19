import type { ComponentType } from "react";
import type { MessageKey } from "../i18n";
import {
  FriendprintGame,
  FriendprintLobbySetup,
  FriendprintScreen,
  friendprintDefaultOptions,
  friendprintRules,
} from "./friendprint";
import { EncoreGame, EncoreLobbySetup, EncoreScreen, encoreDefaultOptions, encoreRules } from "./encore";
import { ImposterGame, ImposterLobbySetup, IMPOSTER_RULES, LocalImposter, imposterDefaultOptions } from "./imposter";
import { FibblashGame, FibblashLobbySetup, FibblashScreen, fibblashDefaultOptions, fibblashRules } from "./fibblash";
import { LastCallGame, LastCallScreen, LastcallLobbySetup, lastcallDefaultOptions, lastcallRules } from "./lastcall";
import { MeltdownGame, MeltdownLobbySetup, MeltdownScreen, meltdownDefaultOptions, meltdownRules } from "./meltdown";
import { ShirtsGame, ShirtsLobbySetup, ShirtsScreen, shirtsDefaultOptions, shirtsRules } from "./shirts";
import { LocalWavelength, WavelengthGame, WavelengthLobbySetup, wavelengthDefaultOptions, wavelengthRules } from "./wavelength";
import { WordWorksGame, WordWorksScreen, WordworksLobbySetup, wordworksDefaultOptions, wordworksRules } from "./wordworks";

/** Every game view gets the same props: who this player is, the roster, and
 * whether this player is the room's host (the one who can start a new round).
 *
 * `departed` is the other half of the roster: players who have left. A round
 * can outlive a departure, so a game still has to be able to name an id that
 * is no longer in `players` — see imposter/nameFor.ts. */
export interface GameViewProps {
  selfId: string;
  /** The room's roster. A main screen is on it (screen: true) but never in a
   * game, so a game view only meets it when listing the room. */
  players: { id: string; displayName: string; screen?: boolean }[];
  departed: { id: string; displayName: string }[];
  isHost: boolean;
}

/** A game that runs entirely on one device gets only a way back out. It has no
 * room, no connection and no roster from the server. */
export interface LocalGameProps {
  onExit: () => void;
}

/** What a game's lobby setup gets. The options are the game's own StartOptions
 * as proto3-JSON, so the lobby can hold, broadcast and start with them without
 * knowing what is inside. */
export interface LobbySetupProps {
  value: string;
  /** Set for the host, who can change the options. Left out for everyone else,
   * who gets a read-out of the host's picks instead of controls. */
  onChange?: (options: string) => void;
  /** Connected players in the room, for options that only exist at bigger tables. */
  onlineCount: number;
}

/** Everything a game needs to be played online, a phone each, in a room. */
export interface OnlineGame {
  view: ComponentType<GameViewProps>;
  /** The host's match setup in the lobby, and the read-out everyone else sees. */
  Setup: ComponentType<LobbySetupProps>;
  /** The options the lobby starts from, as proto3-JSON. */
  defaultOptions: string;
  /** The lobby's rules card, which can depend on the options picked. */
  rules: (options: string) => MessageKey[];
  /** The start button's label. */
  startKey: MessageKey;
  /** The most players a match takes, when the game has a limit. */
  maxPlayers?: number;
  /** The view for a main screen: a TV or laptop the whole room watches, which
   * hosts the room but never plays. A game with one gets "Host on a big screen"
   * on its tile and a /<id>/screen route. */
  screen?: ComponentType<GameViewProps>;
}

/** One game as the hub advertises it: how to render it, how to describe it,
 * and the colour of its cover. Adding a game means adding one entry here — the
 * hub list, the URL slug and the view map all read from it. */
export interface GameListing {
  id: string;
  /** The online version, played in a room with a phone each. A game without one
   * is one-phone only: the server has never heard of it, and its tile opens the
   * one-phone version directly. */
  online?: OnlineGame;
  /** The one-device version, for a game that has one. A listing needs at least
   * one of `online` and `localView`. */
  localView?: ComponentType<LocalGameProps>;
  nameKey: MessageKey;
  /** One line, in the player's words, of what the game actually is. */
  hookKey: MessageKey;
  lengthKey: MessageKey;
  minPlayers: number;
  /** The flat colour behind the tile's cover art, so a shelf of games reads as
   * distinct games rather than one card repeated. */
  cover: string;
  /** The hub's small text and Play button on this game's slide. Left out, it
   * is worked out from the cover: white, or a deep shade of the cover. */
  ink?: string;
  /** The highlight inside this game's cover art and props (the odd slip, a
   * marked word). Left out, it is the app's marker yellow. */
  accent?: string;
}

export const GAMES: GameListing[] = [
  {
    id: "imposter",
    online: {
      view: ImposterGame,
      Setup: ImposterLobbySetup,
      defaultOptions: imposterDefaultOptions,
      rules: () => IMPOSTER_RULES,
      startKey: "lobby.startImposter",
    },
    localView: LocalImposter,
    nameKey: "game.imposter.name",
    hookKey: "game.imposter.hook",
    lengthKey: "game.imposter.length",
    minPlayers: 3,
    // Pale Lavender, Mauve Taupe, Lavender Chrome.
    cover: "#d2b4dc",
    ink: "#6b4547",
    accent: "#a584ad",
  },
  {
    id: "wavelength",
    online: {
      view: WavelengthGame,
      Setup: WavelengthLobbySetup,
      defaultOptions: wavelengthDefaultOptions,
      rules: wavelengthRules,
      startKey: "lobby.startWavelength",
    },
    localView: LocalWavelength,
    nameKey: "game.wavelength.name",
    hookKey: "game.wavelength.hook",
    lengthKey: "game.wavelength.length",
    minPlayers: 3,
    // Cobalt, Studio White, Sun Orange.
    cover: "#0c34b7",
    ink: "#f3f2ee",
    accent: "#ff8a1e",
  },
  {
    id: "fibblash",
    online: {
      view: FibblashGame,
      screen: FibblashScreen,
      Setup: FibblashLobbySetup,
      defaultOptions: fibblashDefaultOptions,
      rules: fibblashRules,
      startKey: "lobby.startFibblash",
      maxPlayers: 12,
    },
    nameKey: "game.fibblash.name",
    hookKey: "game.fibblash.hook",
    lengthKey: "game.fibblash.length",
    minPlayers: 3,
    // Deep Plum, Rice White, Matcha Green.
    cover: "#3d1219",
    ink: "#f7e9d7",
    accent: "#95ca41",
  },
  {
    id: "shirts",
    online: {
      view: ShirtsGame,
      screen: ShirtsScreen,
      Setup: ShirtsLobbySetup,
      defaultOptions: shirtsDefaultOptions,
      rules: shirtsRules,
      startKey: "lobby.startShirts",
      maxPlayers: 12,
    },
    nameKey: "game.shirts.name",
    hookKey: "game.shirts.hook",
    lengthKey: "game.shirts.length",
    minPlayers: 3,
    // Butter Yellow, Chocolate, Cobalt.
    cover: "#fdd77a",
    ink: "#421e0e",
    accent: "#0f41b5",
  },
  {
    id: "meltdown",
    online: {
      view: MeltdownGame,
      screen: MeltdownScreen,
      Setup: MeltdownLobbySetup,
      defaultOptions: meltdownDefaultOptions,
      rules: meltdownRules,
      startKey: "lobby.startMeltdown",
      maxPlayers: 12,
    },
    nameKey: "game.meltdown.name",
    hookKey: "game.meltdown.hook",
    lengthKey: "game.meltdown.length",
    minPlayers: 3,
    // Rose Marble, Oxblood, Jade Green.
    cover: "#dca997",
    ink: "#5c1310",
    accent: "#23b781",
  },
  {
    id: "friendprint",
    online: {
      view: FriendprintGame,
      screen: FriendprintScreen,
      Setup: FriendprintLobbySetup,
      defaultOptions: friendprintDefaultOptions,
      rules: friendprintRules,
      startKey: "lobby.startFriendprint",
      maxPlayers: 12,
    },
    nameKey: "game.friendprint.name",
    hookKey: "game.friendprint.hook",
    lengthKey: "game.friendprint.length",
    minPlayers: 3,
    // Lemon Yellow, Charcoal, Electric Lavender.
    cover: "#fcda25",
    ink: "#2a272c",
    accent: "#9c4bf6",
  },
  {
    id: "encore",
    online: {
      view: EncoreGame,
      screen: EncoreScreen,
      Setup: EncoreLobbySetup,
      defaultOptions: encoreDefaultOptions,
      rules: encoreRules,
      startKey: "lobby.startEncore",
      maxPlayers: 9,
    },
    nameKey: "game.encore.name",
    hookKey: "game.encore.hook",
    lengthKey: "game.encore.length",
    minPlayers: 4,
    // Dawn Blue, Navy, Tangerine.
    cover: "#86baed",
    ink: "#0c1e3b",
    accent: "#ea6b19",
  },
  {
    id: "wordworks",
    online: {
      view: WordWorksGame,
      screen: WordWorksScreen,
      Setup: WordworksLobbySetup,
      defaultOptions: wordworksDefaultOptions,
      rules: wordworksRules,
      startKey: "lobby.startWordworks",
      maxPlayers: 10,
    },
    nameKey: "game.wordworks.name",
    hookKey: "game.wordworks.hook",
    lengthKey: "game.wordworks.length",
    minPlayers: 3,
    // Charcoal, Cream, Violet.
    cover: "#121212",
    ink: "#e6e0d2",
    accent: "#782e93",
  },
  {
    id: "lastcall",
    online: {
      view: LastCallGame,
      screen: LastCallScreen,
      Setup: LastcallLobbySetup,
      defaultOptions: lastcallDefaultOptions,
      rules: lastcallRules,
      startKey: "lobby.startLastcall",
      maxPlayers: 12,
    },
    nameKey: "game.lastcall.name",
    hookKey: "game.lastcall.hook",
    lengthKey: "game.lastcall.length",
    minPlayers: 3,
    // Oxblood Red, Apricot Glow, Electric Cyan.
    cover: "#4a0f14",
    ink: "#f6b27a",
    accent: "#19d3ff",
  },
];

/** game_id -> how to play that game online, for the games that can be. */
export const onlineGames: Record<string, OnlineGame> = Object.fromEntries(
  GAMES.flatMap((g) => (g.online ? [[g.id, g.online]] : [])),
);

/** game_id -> the one-device version, for the games that have one. */
export const localGameViews: Record<string, ComponentType<LocalGameProps>> = Object.fromEntries(
  GAMES.flatMap((g) => (g.localView ? [[g.id, g.localView]] : [])),
);

/** The slugs the router accepts as an online session. A one-phone-only game is
 * left out, so typing its slug falls back to the hub instead of opening a
 * room the server could not start a game in. */
export const GAME_IDS: string[] = Object.keys(onlineGames);

/** The slugs that also accept /<slug>/screen: games with a main-screen view. */
export const SCREEN_GAME_IDS: string[] = GAMES.flatMap((g) => (g.online?.screen ? [g.id] : []));

/** The slugs that also accept /<slug>/local. */
export const LOCAL_GAME_IDS: string[] = Object.keys(localGameViews);
