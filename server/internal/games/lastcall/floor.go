package lastcall

import (
	"maps"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// challenge is one minigame of the Killing Floor. Each is a small type in its
// own file with no data of its own: everything about the challenge being
// played lives in the floor it is handed, which is part of the state and gets
// cloned with it.
//
// Go interfaces are satisfied implicitly. Nothing in poison.go says it
// implements challenge; it has these methods, so it does, and the compiler
// checks that where it is put into the challenges map below.
type challenge interface {
	// fits reports whether the challenge works with this many players at
	// risk and this many others in the match.
	fits(risk, others int) bool
	// steps are what the challenge goes through, in order.
	steps(others int) []step
	// deal sets the challenge up: the letters, the pattern, the sums. It is
	// called once, on a floor the caller owns.
	deal(f *floor, r *rand.Rand)
	// play takes one player's move in the current step and records it on f,
	// or refuses it. The caller has already checked that this player acts in
	// this step and has not finished with it.
	play(f *floor, id string, mv *pb.FloorMove, now time.Time) error
	// resolve decides who died. Whoever handed nothing in gets the
	// challenge's timeout rule.
	resolve(f *floor, r *rand.Rand) outcome
}

// challenges is every minigame there is.
var challenges = map[pb.Challenge]challenge{
	pb.Challenge_CHALLENGE_POISON:   poison{},
	pb.Challenge_CHALLENGE_MEMORY:   memory{},
	pb.Challenge_CHALLENGE_SCRAMBLE: scramble{},
	pb.Challenge_CHALLENGE_SUMS:     sums{},
	pb.Challenge_CHALLENGE_SKETCH:   ballot{drawn: true},
	pb.Challenge_CHALLENGE_GREED:    greed{},
	pb.Challenge_CHALLENGE_BETRAY:   betray{},
	pb.Challenge_CHALLENGE_QUIP:     ballot{},
}

// step is one part of a challenge and how long it lasts.
type step struct {
	kind pb.Step
	time time.Duration
}

// floor is one challenge being played. Only the fields its challenge uses are
// filled in.
type floor struct {
	kind     pb.Challenge
	showdown bool     // only one player leaves alive
	risk     []string // who is at risk and still here; only ever replaced
	others   int      // how many players were not at risk when it began
	steps    []step   // set once
	step     int      // into steps

	round  int // how far into the match, for challenges that get harder
	locale string
	target int // the score someone alone must reach; 0 when not alone

	// ── what was dealt: set once, never written into after ──
	glasses int
	grid    int
	lit     []int32
	letters []string
	sums    []sum
	prompt  string
	pot     int

	// ── what players did ──
	moves map[string]*pb.FloorMove // at-risk player -> their move in the play step
	helps map[string]*pb.FloorMove // other player -> the glass they poisoned
	votes map[string]string        // voter -> entry id
	bets  map[string]string        // other player -> who they say will die, "" for nobody
	runs  map[string]sumRun        // at-risk player -> how far through the sums
	// ballot is the entries up for the vote, in the order shown, made as the
	// vote opens.
	ballot []entry
}

// entry is one drawing or answer on the ballot.
type entry struct {
	id     string
	author string
}

// clone copies the maps a handler writes into. The moves themselves are
// decoded messages nobody changes once they are recorded, so sharing those is
// safe.
func (f *floor) clone() *floor {
	c := *f
	c.moves = maps.Clone(f.moves)
	c.helps = maps.Clone(f.helps)
	c.votes = maps.Clone(f.votes)
	c.bets = maps.Clone(f.bets)
	c.runs = maps.Clone(f.runs)
	return &c
}

func (f *floor) rules() challenge  { return challenges[f.kind] }
func (f *floor) current() step     { return f.steps[f.step] }
func (f *floor) alone() bool       { return len(f.risk) == 1 && !f.showdown }
func (f *floor) at(k pb.Step) bool { return f.current().kind == k }

// takesBets reports whether the players who are not at risk can bet on this
// step. Not where they have something better to do (poison, vote), and not in
// the Showdown, where nearly everyone dies.
func (f *floor) takesBets() bool {
	if f.showdown || !f.at(pb.Step_STEP_PLAY) {
		return false
	}
	switch f.kind {
	case pb.Challenge_CHALLENGE_POISON, pb.Challenge_CHALLENGE_SKETCH, pb.Challenge_CHALLENGE_QUIP:
		return false
	default:
		return true
	}
}

// actors is who the current step is waiting for, out of the players still
// here.
func (f *floor) actors(present []string) []string {
	var out []string
	for _, id := range present {
		risk := slices.Contains(f.risk, id)
		var acts bool
		switch f.current().kind {
		case pb.Step_STEP_POISON:
			acts = !risk
		case pb.Step_STEP_PLAY:
			acts = risk
		case pb.Step_STEP_VOTE:
			// Everyone with something to vote for: an entry that is not
			// their own.
			acts = slices.ContainsFunc(f.ballot, func(e entry) bool { return e.author != id })
		}
		if acts {
			out = append(out, id)
		}
	}
	return out
}

// finished reports whether a player has nothing left to do in this step.
func (f *floor) finished(id string) bool {
	var done bool
	switch f.current().kind {
	case pb.Step_STEP_POISON:
		_, done = f.helps[id]
	case pb.Step_STEP_PLAY:
		if f.kind == pb.Challenge_CHALLENGE_SUMS {
			return f.runs[id].index >= len(f.sums)
		}
		_, done = f.moves[id]
	case pb.Step_STEP_VOTE:
		_, done = f.votes[id]
	}
	return done
}

// outcome is how a challenge ended. The results are in the wire's own shape,
// since showing them is all that is ever done with them.
type outcome struct {
	results    []*pb.FloorReveal_Result
	poisonings []*pb.FloorReveal_Poisoning
	bets       []*pb.FloorReveal_Bet
	bestWord   string
	houseChose bool
	deaths     int
}

// byPlayer makes one result per player at risk, filled in by fill.
func (f *floor) byPlayer(fill func(id string, r *pb.FloorReveal_Result)) []*pb.FloorReveal_Result {
	out := make([]*pb.FloorReveal_Result, 0, len(f.risk))
	for _, id := range f.risk {
		_, moved := f.moves[id]
		r := &pb.FloorReveal_Result{PlayerId: id, Missed: !moved}
		fill(id, r)
		out = append(out, r)
	}
	return out
}

// killLowest marks everyone with the lowest score as dead, ties included,
// except anyone with a score of safe or more. Someone alone has no one to
// compare with, so they are measured against the floor's target instead.
func (f *floor) killLowest(results []*pb.FloorReveal_Result, safe int) {
	if len(results) == 0 {
		return
	}
	if f.alone() {
		results[0].Died = int(results[0].Score) < f.target
		return
	}
	lowest := results[0].Score
	for _, r := range results {
		lowest = min(lowest, r.Score)
	}
	for _, r := range results {
		r.Died = r.Score == lowest && int(r.Score) < safe
	}
}

// pickChallenge chooses a challenge that fits the table, from those the host
// left on, among the ones this match has played least, and never the same one
// twice running when there is another.
func pickChallenge(disabled, played []pb.Challenge, risk, others int, r *rand.Rand) pb.Challenge {
	pool := possible(disabled, risk, others)
	if len(pool) == 0 {
		// The host turned off everything that fits. Four challenges work at
		// any size, so ignoring the setting always finds one.
		pool = possible(nil, risk, others)
	}

	uses := make(map[pb.Challenge]int)
	for _, c := range played {
		uses[c]++
	}
	if len(played) > 0 {
		uses[played[len(played)-1]] += 1000 // the last one: only if it must be
	}
	fewest := uses[pool[0]]
	for _, c := range pool {
		fewest = min(fewest, uses[c])
	}
	pool = slices.DeleteFunc(pool, func(c pb.Challenge) bool { return uses[c] > fewest })
	return pool[r.IntN(len(pool))]
}

// possible is the challenges that fit and are not disabled. A map has no order
// in Go (ranging over one is deliberately shuffled), so the result is sorted:
// the same state has to make the same choice every time.
func possible(disabled []pb.Challenge, risk, others int) []pb.Challenge {
	var out []pb.Challenge
	for kind, c := range challenges {
		if c.fits(risk, others) && !slices.Contains(disabled, kind) {
			out = append(out, kind)
		}
	}
	slices.Sort(out)
	return out
}

// openFloor sets up the challenge the match is about to play, for the players
// in s.atRisk.
func (s *state) openFloor() {
	others := len(s.present) - len(s.atRisk)
	showdown := s.reason == pb.FloorReason_FLOOR_REASON_SHOWDOWN
	kind := pb.Challenge_CHALLENGE_SUMS // the one that can always rank everyone
	if !showdown {
		kind = pickChallenge(s.opts.disabled, s.challenges, len(s.atRisk), others, s.rng(rngChallenge))
	}
	f := &floor{
		kind:     kind,
		showdown: showdown,
		risk:     s.atRisk,
		others:   others,
		steps:    challenges[kind].steps(others),
		round:    s.round,
		locale:   s.locale,
		moves:    make(map[string]*pb.FloorMove),
		helps:    make(map[string]*pb.FloorMove),
		votes:    make(map[string]string),
		bets:     make(map[string]string),
		runs:     make(map[string]sumRun),
	}
	r := s.rng(rngDeal)
	// Prompts come off the match's list, so none is used twice; the rest of
	// what a challenge deals is made up on the spot.
	var t text
	var key string
	switch kind {
	case pb.Challenge_CHALLENGE_SKETCH:
		t, key = pickFresh("sketch", content.sketches, s.asked, r)
	case pb.Challenge_CHALLENGE_QUIP:
		t, key = pickFresh("quip", content.quips, s.asked, r)
	}
	if key != "" {
		f.prompt = t.in(s.locale)
		s.asked[key] = true
	}
	f.rules().deal(f, r)

	s.challenges = append(s.challenges, kind)
	s.floor = f
	s.phase = phaseFloorIntro
}

// nextStep moves the challenge on, and reports false when it has no steps
// left. A vote with fewer than two entries has nothing to choose between, so
// it is passed over.
func (s *state) nextStep() bool {
	f := s.floor
	for f.step+1 < len(f.steps) {
		f.step++
		if !f.at(pb.Step_STEP_VOTE) {
			return true
		}
		f.openBallot(s.rng(rngDeal))
		if len(f.ballot) >= 2 {
			return true
		}
	}
	return false
}

// closeFloor decides the challenge: ghosts are made, money is paid, bets are
// settled.
func (s *state) closeFloor() {
	f := s.floor
	out := f.rules().resolve(f, s.rng(rngResolve))

	dead := make(map[string]bool)
	for _, r := range out.results {
		s.pay(r.PlayerId, int(r.Money))
		if r.Died {
			dead[r.PlayerId] = true
			s.setAlive(r.PlayerId, false)
		}
	}
	for _, p := range out.poisonings {
		s.pay(p.PlayerId, int(p.Money))
	}
	for _, id := range sortedKeys(f.bets) {
		b := &pb.FloorReveal_Bet{PlayerId: id, TargetId: f.bets[id]}
		b.Won = dead[b.TargetId] || (b.TargetId == "" && len(dead) == 0)
		if b.Won {
			b.Money = rewardBet
			s.pay(id, rewardBet)
		}
		out.bets = append(out.bets, b)
	}
	out.deaths = len(dead)
	s.outcome = out
	s.phase = phaseFloorReveal
}

// advanceFloor takes one move on the Killing Floor.
func advanceFloor(st *state, id string, mv *pb.FloorMove) (game.State, []game.Effect, error) {
	if err := inPhase(st, id, phaseFloor); err != nil {
		return st, nil, err
	}
	if err := running(st); err != nil {
		return st, nil, err
	}
	if bet, ok := mv.GetMove().(*pb.FloorMove_Bet); ok {
		return advanceBet(st, id, bet.Bet, mv)
	}
	if !slices.Contains(st.floor.actors(st.present), id) {
		return st, nil, game.Reject(codeNotYours, "%s has nothing to do in this step", id)
	}
	if st.floor.finished(id) {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already played this step", id)
	}

	next := st.clone()
	f := next.floor
	if err := f.rules().play(f, id, mv, st.now); err != nil {
		// next is thrown away here, so whatever play wrote into it never
		// happened.
		return st, nil, err
	}
	reply := yourMove(mv)
	if f.kind == pb.Challenge_CHALLENGE_SUMS {
		reply = yourSum(f, id, st.now)
		if !f.finished(id) {
			// One sum of many: nobody else needs to hear about it, and the
			// clock runs on.
			return next, []game.Effect{game.Send{To: []string{id}, Msg: reply}, game.KeepTimer{}}, nil
		}
	}
	return next, []game.Effect{
		game.Send{To: []string{id}, Msg: reply},
		game.Send{Msg: progress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceBet takes a bet on who will die. A bet is a side show: nobody waits
// for one, so the step's clock is left alone.
func advanceBet(st *state, id, target string, mv *pb.FloorMove) (game.State, []game.Effect, error) {
	f := st.floor
	if !f.takesBets() || slices.Contains(f.risk, id) {
		return st, nil, game.Reject(codeNotYours, "%s cannot bet here", id)
	}
	if _, placed := f.bets[id]; placed {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already bet", id)
	}
	if target != "" && !slices.Contains(f.risk, target) {
		return st, nil, game.Reject(codeBadMove, "%q is not at risk", target)
	}
	next := st.clone()
	next.floor.bets[id] = target
	return next, []game.Effect{game.Send{To: []string{id}, Msg: yourMove(mv)}, game.KeepTimer{}}, nil
}
