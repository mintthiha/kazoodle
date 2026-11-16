// Package meltdown is Internet Meltdown: every player answers a harmless
// question, the server secretly hands each answer to someone else, and that
// person puts it in a ridiculous internet context — a headline, a hashtag, the
// product it is a review of. Everyone votes for the post that makes its
// author look worst. Three or four rounds; the last can be a picture round
// where players caption a picture someone else chose, and its points count
// double.
//
// The package is pure game logic: it implements game.Game and game.Leaver and
// never touches a socket or a goroutine. Time is the room's job: every phase
// returns a game.Timer, and the room hands its expiry back as an event.
//
// Where things live: flow.go is the state machine (what ending a phase leads
// to, what entering one announces); meltdown.go takes player actions and host
// controls; deal.go decides who twists whose answer; score.go is the points
// and the leaderboard; content.go picks from the content in bank.go,
// scenarios.go and pictures.go; text.go cleans what players type;
// messages.go is the wire.
package meltdown
