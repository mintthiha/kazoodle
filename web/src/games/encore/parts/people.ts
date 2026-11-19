// What every Encore House part needs to turn player ids into people on
// screen. Built once per render by the phone or main-screen root and passed
// down, so the parts stay plain data-in, markup-out.
export interface People {
  /** The player's own name, as they joined with it. */
  nameFor: (id: string) => string;
  /** Their name on the show right now: "Turbo Maya" after a recast. */
  stageFor: (id: string) => string;
  hueFor: (id: string) => number;
  /** "Ana, Ben and Cleo", in the reader's language. */
  list: (names: readonly string[]) => string;
  /** This phone's player id, or "" on the main screen. */
  selfId: string;
  /** The players in the room right now (main screen left out). */
  here: string[];
}
