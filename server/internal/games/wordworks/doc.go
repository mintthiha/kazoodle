// Package wordworks is WordWorks: a very strange group job interview. Every
// round opens with a warm-up of short icebreakers; the server cuts those
// answers into word tiles that remember who wrote them, and deals each player
// a pool of mostly other people's words. Players then build answers to
// interview questions out of their tiles, everyone votes for a favourite, and
// points go both to the answer's author and to whoever's words it used. Three
// rounds: the interview, office hypotheticals, and the personal pitch.
//
// The package is pure game logic: it implements game.Game and game.Leaver and
// never touches a socket or a goroutine. Time is the room's job: every phase
// returns a game.Timer, and the room hands its expiry back as an event.
//
// Where things live: flow.go is the state machine (what ending a phase leads
// to, what entering one announces); wordworks.go takes player actions and host
// controls; tiles.go cuts text into tiles and joins tiles into sentences;
// pool.go deals the pools; score.go is the points ledger and the leaderboard;
// content.go picks from content.json; messages.go is the wire.
package wordworks
