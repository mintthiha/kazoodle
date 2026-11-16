// Package shirts is Shirt Showdown: players draw pictures and write slogans,
// the server deals everyone a hand of other people's work, each player puts one
// drawing and one slogan on a shirt, and the shirts meet in a gauntlet of
// head-to-head votes until one is left. One or two creation rounds, and with
// two, a final between the round winners.
//
// The package is pure game logic: it implements game.Game and game.Leaver and
// never touches a socket or a goroutine. Time is the room's job: every phase
// returns a game.Timer, and the room hands its expiry back as an event.
//
// Where things live: flow.go is the state machine (what ending a phase leads
// to, what entering one announces); shirts.go takes player actions and host
// controls; art.go checks drawings and layouts; text.go cleans slogans;
// deal.go hands out the pooled cards; gauntlet.go runs a showdown;
// messages.go is the wire.
package shirts
