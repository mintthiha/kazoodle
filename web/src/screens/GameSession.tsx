import { useEffect, useRef, useState, type ReactNode } from "react";
import { useConnection } from "../net/useConnection";
import { codeFromSearch } from "../nav/joinLink";
import { useT } from "../i18n";
import { GAMES, onlineGames } from "../games/registry";
import { BackNav } from "./BackNav";
import { ConnBanner } from "./ConnBanner";
import { JoinScreen } from "./JoinScreen";
import { JoinBackdrop } from "./JoinBackdrop";
import { LobbyScreen } from "./LobbyScreen";
import { OfflineNotice } from "./OfflineNotice";
import { RoomNotice } from "./RoomNotice";
import "./join.css";

interface Props {
  /** Which game the hub sent us here to play: it decides the lobby's setup and
   * what Start starts. The running view comes from the server's own game id. */
  gameId: string;
  onExit: () => void;
}

// Everything behind a picked game: the socket, the join screen, the lobby and
// the running game. Mounting this component is what opens the connection —
// useConnection creates the socket on its first call — so the hub stays
// network-free until someone actually picks a game.
export function GameSession({ gameId, onExit }: Props) {
  const { snapshot, actions } = useConnection();
  const { locale, t } = useT();
  // Read once, when the session opens: a scanned QR code lands here as
  // /<game>?code=ABCD. Kept for the session, so leaving a room returns to a
  // join screen still holding that code.
  const [linkCode] = useState(() => codeFromSearch(window.location.search));

  // Leaving this screen while still in a room — browser Back, mostly — has to
  // tell the server, or that player stays on the roster as a phantom nobody
  // can vote out. The ref holds the latest value for the cleanup to read: the
  // cleanup below runs once, at unmount, and a closure over `snapshot` would
  // have captured whatever it was on the first render.
  const inRoom = useRef(false);
  inRoom.current = snapshot.room !== null;

  useEffect(() => {
    const leave = actions.leaveRoom;
    return () => {
      if (inRoom.current) leave();
    };
  }, [actions.leaveRoom]);

  let content: ReactNode;
  if (snapshot.room && snapshot.game) {
    const GameView = onlineGames[snapshot.game.id]?.view;
    content = GameView ? (
      <GameView
        selfId={snapshot.room.selfId}
        players={snapshot.room.players}
        departed={snapshot.room.departed}
        isHost={snapshot.room.hostId === snapshot.room.selfId}
      />
    ) : (
      <main className="screen">
        <p className="hint">{t("game.unknown")}</p>
      </main>
    );
  } else if (snapshot.room) {
    content = (
      <LobbyScreen
        room={snapshot.room}
        gameId={gameId}
        game={onlineGames[gameId]}
        minPlayers={GAMES.find((g) => g.id === gameId)?.minPlayers ?? 3}
        lastEcho={snapshot.lastEcho}
        lastError={snapshot.lastError}
        isHost={snapshot.room.hostId === snapshot.room.selfId}
        onStartGame={(opts) => actions.startGame(gameId, opts)}
        onSetOptions={(opts) => actions.setGameOptions(gameId, opts)}
        onEcho={actions.echo}
        onLeave={actions.leaveRoom}
        onKick={actions.kickPlayer}
      />
    );
  } else {
    content = (
      <JoinScreen
        snapshot={snapshot}
        initialCode={linkCode}
        onCreate={(name) => actions.createRoom(name, locale)}
        onJoin={(code, name) => actions.joinRoom(code, name, locale)}
      />
    );
  }

  return (
    <>
      <ConnBanner state={snapshot.state} />
      {/* Only inside a room: a departure from the room someone just left is
          not news on the join screen. */}
      {snapshot.room && (
        <RoomNotice departure={snapshot.lastDeparture} gameEnd={snapshot.lastGameEnd} />
      )}
      {snapshot.room && <OfflineNotice room={snapshot.room} />}
      {/* Back to the shelf, offered only before joining a room: once players
          are in a room, Leave is the way out, and two exits side by side is
          one too many. */}
      {!snapshot.room && <BackNav onExit={onExit} />}
      {/* Before a room, the page wears the game's hub colours, so picking a
          game on the hub doesn't drop the player onto plain black. Its own
          element, not a background on the screen: the screen's entrance
          animation would trap a fixed backdrop inside its box. The cast's
          scene from the hub carries on along its bottom. */}
      {!snapshot.room && <JoinBackdrop gameId={gameId} />}
      {content}
    </>
  );
}
