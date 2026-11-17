// Package friendprint is Friendprint: each round the room votes for a theme,
// the theme deals one role per player, and everyone privately matches every
// role to a different person in the room. The person most ballots gave a role
// to takes it; a shared lead is settled by a tie-break in which the tied
// players each defend themselves in one word and the others vote. A point for
// every role you matched the way the room did, two for winning a tie-break,
// and at the end everyone gets a title built from the roles they earned.
//
// The package is pure game logic: it implements game.Game and game.Leaver and
// never touches a socket or a goroutine. Time is the room's job: every phase
// returns a game.Timer, and the room hands its expiry back as an event.
//
// Where things live: flow.go is the state machine (what ending a phase leads
// to, what entering one announces); friendprint.go takes player actions and
// host controls; ballot.go and tally.go are the rules for a ballot and for
// counting them; score.go is the leaderboard; title.go builds the final
// titles; content.go loads the themes from themes.json; text.go cleans what
// players type; messages.go is the wire.
package friendprint
