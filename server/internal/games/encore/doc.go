// Package encore is Encore House: everyone is a contestant on a reality show.
// Over five rounds the house answers a writing challenge, votes for the best
// answer, hands the winner an advantage, and then secretly votes someone out.
// Nobody actually leaves: the contestant voted out says goodbye and walks
// straight back in as somebody new — the same name with one vowel changed —
// with the same score and the same phone. After the fifth round everyone
// votes for who deserves to win, and only then are the scores, secret until
// now, revealed. Round four is an accusation: each contestant picks someone
// else to accuse. The rules follow the Comeback Club spec (2026-11-25),
// which reworked the original Encore House brief.
//
// The package is pure game logic: it implements game.Game and game.Leaver and
// never touches a socket or a goroutine. Time is the room's job: every phase
// returns a game.Timer, and the room hands its expiry back as an event.
//
// Where things live: flow.go is the state machine (what ending a phase leads
// to, what entering one announces); encore.go takes player actions and host
// controls; pairing.go, tally.go, advantage.go, score.go and recast.go are the
// rules, each with no I/O; content.go loads content.json (prompts, casting
// details, looks and recast pieces); messages.go is the wire.
package encore
