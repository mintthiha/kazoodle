import { useEffect, useState } from "react";
import { useT } from "../../i18n";
import { useConnection } from "../../net/useConnection";
import { makeHueFor } from "../../players/hues";
import { joinNames } from "../../players/joinNames";
import { makeNameFor } from "../../players/nameFor";
import type { GameViewProps } from "../registry";
import { decodeEncoreEvent } from "./messages";
import type { People } from "./parts/people";
import { fold, stageName, type View } from "./view";

export const GAME_ID = "encore";

/** Everything the phone view and the main-screen view share: the folded view
 * of the season, how to name people, and how to send. */
export function useEncore({ selfId, players, departed }: GameViewProps) {
  const { locale, t } = useT();
  const { snapshot, actions, onGameEvent } = useConnection();
  const [view, setView] = useState<View | null>(null);

  useEffect(() => {
    // onGameEvent replays the events buffered before this effect ran, then
    // streams new ones; the returned cleanup unsubscribes on unmount. A
    // reconnecting phone gets the whole season replayed and folds it back up.
    return onGameEvent((payload) => {
      setView((v) => fold(v, decodeEncoreEvent(payload)));
    });
  }, [onGameEvent]);

  const nameFor = makeNameFor(players, departed, t);
  // A main screen is on the roster but is nobody, so it takes no colour.
  const people: People = {
    nameFor,
    stageFor: (id) => stageName(view?.cast[id], nameFor(id)),
    hueFor: makeHueFor(
      players.filter((p) => !p.screen),
      departed,
    ),
    list: (names) => joinNames(names, locale),
    selfId,
    here: players.filter((p) => !p.screen).map((p) => p.id),
  };

  function send(payload: string) {
    actions.clearError();
    actions.gameAction(GAME_ID, payload);
  }

  return { view, people, send, snapshot, actions };
}
