# web

The browser client: React + Vite + TypeScript, mobile-first. Two screens so
far — join a room, then a lobby that shows who's connected and can round-trip a
test message. No games yet.

## Run

```bash
npm install
npm run dev            # http://localhost:5173
```

Needs the Go server running on `:8080` (see ../server). The client connects
straight to `ws://<host>:8080/ws` — there is no HTTP proxy. Override with
`VITE_WS_URL` if the server is elsewhere; the account endpoints follow it.

## Checks

```bash
npm run typecheck      # tsc --noEmit
npm run lint           # eslint
npm test               # vitest run
npm run build          # tsc + vite build
```

## Browser tests

Playwright, driving a phone-sized Edge. Run on demand, not part of `npm test`.
Starts the dev server if one isn't running. No Go server is needed except for the
one test that proves the online door still opens a socket.

```bash
npm run test:e2e         # headless, about two minutes
npm run test:e2e:watch   # in a real window you can watch
npm run test:e2e:report  # the HTML report, with a video of every test
```

Setting `PW_SLOWMO=400` slows it down enough to follow (in PowerShell,
`$env:PW_SLOWMO=400; npm run test:e2e:watch`), and `PW_CHANNEL=chrome` uses Chrome
instead of Edge.

## Layout

```
src/
  net/                 the ONLY place that touches the socket
    gen/protocol_pb.ts   generated wire types (do not edit; see ../schema)
    messages.ts          encode/decode wire frames using the generated schema
    backoff.ts           exponential backoff with jitter (pure)
    connection.ts        one socket, reconnect, roster state, immutable snapshot
    useConnection.ts     React hook over a single app-wide Connection
    auth.ts              the account endpoints: plain HTTP, login kept in a cookie
    serverUrl.ts         where the session server is
  account/               <AccountProvider> and useAccount(): who is logged in
  i18n/
    messages.ts          en + fr catalogues and the pure translate()
    index.tsx            <LocaleProvider> and useT()
  screens/
    JoinScreen.tsx        name + create / join by code
    LobbyScreen.tsx       room code, player list, echo box, leave
    ConnBanner.tsx        connecting / reconnecting / disconnected strip
  screens/account/       /account: log in, sign up, and the profile, where you choose an
                         avatar from a ring of them. Always optional
  avatars/               the characters: names, colours and pictures (made in ../art/avatars)
  screens/bigscreen/     a main screen (TV) hosting a room: auto-create, big code
  games/fibblash/        Fibblash: view.ts (pure fold), a phone view and a TV view
  games/shirts/          Shirt Showdown: view.ts (pure fold), canvas/ (drawing pad,
                         undo history, drafts), a phone view and a TV view
  games/meltdown/        Internet Meltdown: view.ts (pure fold), parts/PostCard.tsx
                         (one post per fake platform), a phone view and a TV view
  games/friendprint/     Friendprint: view.ts (pure fold), ballot.ts (editing a
                         ballot), a phone view and a TV view
  games/encore/          Encore House: view.ts (pure fold), parts/Show.tsx (what
                         phones and the TV both show), a phone view and a TV view
  games/wordworks/       WordWorks: view.ts (pure fold), editor.ts (every tap of
                         the answer builder), a phone view and a TV view
  games/lastcall/        Last Call: view.ts (pure fold), floor/ (one phone screen
                         per challenge), parts/ (what phones and the TV share),
                         a phone view and a TV view
  drawing/               canvas points, shared by the games with a drawing pad
  clock/                 the shared server-clock countdown
  games/imposter/local/  Imposter on one phone: no server, no socket
    localGame.ts           the rules, as pure functions
    customCategories.ts    rules for categories a group writes itself
    words.gen.json         generated from the server's word list (see below)
  App.tsx                picks the screen from the URL
  main.tsx               entry
```

### Conventions (see ../CLAUDE.md)

- Components never open a socket or parse a frame — they use `useConnection()`.
- Wire types are always imported from `net/gen`, never hand-written.
- Every screen has a visible reconnecting state; a dropped connection is normal.
- Every user-facing string goes through `t()`; English and French ship together.

### The one-phone word list

`server/internal/games/imposter/words.go` is the only list anyone edits. After
changing it, regenerate the web copy from `server/`:

```bash
go test ./internal/games/imposter -run TestWebWordsMatch -update
```

`go test ./...` fails if the copy is out of date.

### Offline

A production build installs a service worker that keeps the app's own files, so
one-phone mode opens with no signal and the app can be added to a home screen. It
does not exist in `npm run dev`, on purpose: a cache in front of a dev server would
serve stale code. `pwa/offlineShell.ts` builds it and `e2e/offline.spec.ts` tests it.

### The simulation

`npm run sim` plays a whole party live on your screen: one browser window per player,
tiled side by side, with a narrator along the bottom. It plays a seven-player online
match with phones dropping out, then a one-phone game with no network, and every step
asserts its result. `SIM_PACE` adds to the pause between steps in milliseconds,
`SIM_HOLD` sets how long the windows stay open at the end in seconds, and
`SIM_HEADLESS=1` hides the windows. A replay is also left at `sim/output/replay.html`.
Each game has its own run too, `npm run sim:<game>` (see `package.json`), leaving
`sim/output/<game>-replay.html`. `npm run sim:wordworks` plays a whole WordWorks match
with a main screen and five phones; its players build real sentences from the tiles
they were dealt.

### Reconnecting

A dropped socket does not cost a player their seat. `RoomJoined` carries a session
token, kept in `sessionStorage`, and `ResumeRoom` reclaims the seat from a new socket
or after a reload. The server holds the seat for 30 seconds in a lobby and 2 minutes
in a game (`server/internal/room/presence.go`), and replays the player's game events
so the screen rebuilds. `e2e/online-imposter.spec.ts` tests it against the real server.

### Known gaps (intentional, pre-alpha)

- The single `Connection` is created once and never torn down on unmount — fine
  for a one-page app, revisit if routing is added.
