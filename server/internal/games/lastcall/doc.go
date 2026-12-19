// Package lastcall is Last Call: a deadly late-night quiz. Everyone answers
// trivia; the living who get it wrong go down to the Killing Floor, where a
// short challenge turns some of them into ghosts. Ghosts keep playing. When one
// player is left alive, or the rounds run out, the survivor and every ghost
// race down a corridor for the only exit, with the dark behind them, and a
// ghost who catches the survivor takes their body.
//
// The package is pure game logic: it implements game.Game and game.Leaver and
// never touches a socket or a goroutine. Time is the room's job: every phase
// returns a game.Timer, and the room hands its expiry back as an event.
//
// Where things live: flow.go is the state machine (what ending a phase leads
// to, what entering one announces); lastcall.go takes player actions and host
// controls; floor.go is what every challenge shares, and each challenge is its
// own file (poison.go, memory.go, scramble.go, sums.go, ballot.go, greed.go,
// betray.go); escape.go is the final race; money.go is the leaderboard;
// content.go and words.go load the JSON and the dictionaries; messages.go is
// the wire.
package lastcall
