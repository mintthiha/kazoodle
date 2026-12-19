import type { ReactNode } from "react";
import { useT, type Locale } from "./i18n";
import { GAMES, GAME_IDS, LOCAL_GAME_IDS, SCREEN_GAME_IDS, localGameViews } from "./games/registry";
import { useRoute } from "./nav/useRoute";
import { routePath, type Route } from "./nav/route";
import { AccountScreen } from "./screens/account/AccountScreen";
import { HomeScreen } from "./screens/home/HomeScreen";
import { GameSession } from "./screens/GameSession";
import { paletteFor, paletteVars } from "./screens/gamePalette";
import { ScreenSession } from "./screens/bigscreen/ScreenSession";

const LOCALES: Locale[] = ["en", "fr"];

// Wiring only: pick the screen the URL asks for, and keep the language footer
// on all of them but the hub, which has its own. "/" is the hub; "/<game-id>" is that game's session;
// "/<game-id>/screen" is the same session hosted from a main screen;
// "/<game-id>/local" is the same game on one device, with no session;
// "/account" is logging in and out.
export function App() {
  const { route, navigate } = useRoute(GAME_IDS, LOCAL_GAME_IDS, SCREEN_GAME_IDS);
  const { locale, setLocale, t } = useT();

  function go(next: Route) {
    navigate(routePath(next));
  }

  const toHome = () => go({ kind: "home" });

  let screen: ReactNode;
  if (route.kind === "game") {
    screen = <GameSession gameId={route.id} onExit={toHome} />;
  } else if (route.kind === "screen") {
    screen = <ScreenSession gameId={route.id} onExit={toHome} />;
  } else if (route.kind === "local") {
    const LocalView = localGameViews[route.id];
    screen = <LocalView onExit={toHome} />;
  } else if (route.kind === "account") {
    screen = <AccountScreen onExit={toHome} />;
  } else {
    screen = (
      <HomeScreen
        onPick={(id) => go({ kind: "game", id })}
        onPickLocal={(id) => go({ kind: "local", id })}
        onPickScreen={(id) => go({ kind: "screen", id })}
        onAccount={() => go({ kind: "account" })}
      />
    );
  }

  // A game's colours ride on the whole app while it is open, the language
  // footer included, for whichever of its screens chooses to wear them.
  const game = route.kind === "game" ? GAMES.find((g) => g.id === route.id) : undefined;

  return (
    <div className="app" style={game && paletteVars(paletteFor(game))}>
      {screen}
      {/* The hub carries its own language switch, in its nav. */}
      {route.kind !== "home" && (
        <footer className="lang">
          <span>{t("app.language")}:</span>
          {LOCALES.map((l) => (
            <button key={l} aria-pressed={locale === l} onClick={() => setLocale(l)}>
              {l.toUpperCase()}
            </button>
          ))}
        </footer>
      )}
    </div>
  );
}
