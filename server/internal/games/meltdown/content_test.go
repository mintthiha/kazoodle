package meltdown

import (
	"regexp"
	"testing"

	"github.com/mintthiha/party-games/server/internal/games/meltdown/pb"
)

// These tests hold the content to the rules written above each list, so a bad
// entry fails here rather than in front of a party.

var colour = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func checkLocalized(t *testing.T, where string, s localized, required bool) {
	t.Helper()
	if required && s.en == "" {
		t.Errorf("%s: no English", where)
	}
	if (s.en == "") != (s.fr == "") {
		t.Errorf("%s: one language only (en %q, fr %q)", where, s.en, s.fr)
	}
}

func TestQuestionBank(t *testing.T) {
	// The spec asks for 100 at least. A family match must still have enough
	// for the biggest table to get a fresh question every round.
	if len(questionBank) < 100 {
		t.Errorf("%d questions, want at least 100", len(questionBank))
	}
	family := 0
	seen := make(map[string]bool)
	for _, q := range questionBank {
		if q.id == "" || seen[q.id] {
			t.Errorf("question id %q is empty or repeated", q.id)
		}
		seen[q.id] = true
		if q.category == "" {
			t.Errorf("%s: no category", q.id)
		}
		checkLocalized(t, q.id, q.text, true)
		if !q.edgy {
			family++
		}
	}
	if need := maxPlayers * defaultRounds; family < need {
		t.Errorf("%d family-friendly questions, want at least %d", family, need)
	}
}

func TestFallbackAnswers(t *testing.T) {
	// One per player at the biggest table, so nobody in a round shares one.
	if len(fallbackAnswers) < maxPlayers {
		t.Errorf("%d fallback answers, want at least %d", len(fallbackAnswers), maxPlayers)
	}
	for i, f := range fallbackAnswers {
		checkLocalized(t, "fallback", f, true)
		if len([]rune(f.en)) > maxAnswerLength || len([]rune(f.fr)) > maxAnswerLength {
			t.Errorf("fallback %d is longer than an answer may be", i)
		}
	}
}

func TestScenarios(t *testing.T) {
	if len(scenarioList) < 20 {
		t.Errorf("%d scenarios, want at least 20", len(scenarioList))
	}
	// Every twister in a round gets a different one.
	if n := len(textScenarios()); n < maxPlayers {
		t.Errorf("%d text scenarios, want at least %d", n, maxPlayers)
	}
	if len(photoScenarios()) == 0 {
		t.Error("no scenarios for the picture round")
	}
	seen := make(map[string]bool)
	for _, s := range scenarioList {
		if s.id == "" || seen[s.id] {
			t.Errorf("scenario id %q is empty or repeated", s.id)
		}
		seen[s.id] = true
		if _, ok := pb.Platform_name[int32(s.platform)]; !ok || s.platform == pb.Platform_PLATFORM_UNSPECIFIED {
			t.Errorf("%s: no platform", s.id)
		}
		checkLocalized(t, s.id+" site", s.site, true)
		checkLocalized(t, s.id+" instruction", s.instruction, true)
		checkLocalized(t, s.id+" kicker", s.kicker, false)
		checkLocalized(t, s.id+" placeholder", s.placeholder, false)
		checkLocalized(t, s.id+" lead", s.lead, false)
		if s.maxLength < 20 || s.maxLength > 120 {
			t.Errorf("%s: max length %d", s.id, s.maxLength)
		}
		isReview := s.platform == pb.Platform_PLATFORM_REVIEW
		if isReview != (s.stars >= 1 && s.stars <= 5) {
			t.Errorf("%s: %d stars", s.id, s.stars)
		}
	}
}

func TestPictures(t *testing.T) {
	if len(pictureList) < 30 {
		t.Errorf("%d pictures, want at least 30", len(pictureList))
	}
	// Twelve players offered two each, with no picture offered twice.
	if need := maxPlayers * 2; len(pictureList) < need {
		t.Errorf("%d pictures, want at least %d", len(pictureList), need)
	}
	seen := make(map[string]bool)
	for _, p := range pictureList {
		if p.id == "" || seen[p.id] {
			t.Errorf("picture id %q is empty or repeated", p.id)
		}
		seen[p.id] = true
		if !colour.MatchString(p.sky) || !colour.MatchString(p.ground) {
			t.Errorf("%s: colours %q, %q", p.id, p.sky, p.ground)
		}
		checkLocalized(t, p.id+" alt", p.alt, true)
		if len(p.stickers) == 0 || len(p.stickers) > 5 {
			t.Errorf("%s: %d stickers", p.id, len(p.stickers))
		}
		for _, s := range p.stickers {
			if s.glyph == "" || s.x < 0 || s.x > 100 || s.y < 0 || s.y > 100 || s.size < 4 || s.size > 60 {
				t.Errorf("%s: sticker %+v", p.id, s)
			}
		}
	}
}

func TestPickQuestions(t *testing.T) {
	used := map[string]bool{}
	for round := range 4 {
		qs := pickQuestions(questionBank, true, used, maxPlayers, seeded(uint64(round)))
		for _, q := range qs {
			if q.edgy {
				t.Errorf("round %d: family match asked edgy %s", round, q.id)
			}
			if used[q.id] {
				t.Errorf("round %d: %s asked twice", round, q.id)
			}
			used[q.id] = true
		}
	}
}

func TestPickQuestionsRepeatsOnlyWhenItMust(t *testing.T) {
	bank := questionBank[:3]
	used := map[string]bool{bank[0].id: true, bank[1].id: true}
	qs := pickQuestions(bank, false, used, 2, seeded(1))
	if qs[0].id != bank[2].id {
		t.Errorf("first pick %s, want the one not asked yet", qs[0].id)
	}
}

func TestPickScenarios(t *testing.T) {
	twisters := ids(maxPlayers)
	seen := map[string]bool{}
	for round := range 2 {
		got := pickScenarios(textScenarios(), twisters, seen, seeded(uint64(round)))
		taken := map[string]bool{}
		for _, p := range twisters {
			sc := got[p]
			if taken[sc.id] {
				t.Errorf("round %d: %s given to two twisters", round, sc.id)
			}
			taken[sc.id] = true
			if seen[p+"|"+sc.id] {
				t.Errorf("round %d: %s got %s again", round, p, sc.id)
			}
			seen[p+"|"+sc.id] = true
		}
	}
	// Picture round: more twisters than photo scenarios, so they repeat, but
	// everyone still gets one.
	got := pickScenarios(photoScenarios(), twisters, map[string]bool{}, seeded(9))
	for _, p := range twisters {
		if got[p].platform != pb.Platform_PLATFORM_PHOTO {
			t.Errorf("%s got %+v", p, got[p])
		}
	}
}

func TestOfferPictures(t *testing.T) {
	players := ids(maxPlayers)
	offers := offerPictures(pictureList, players, 2, seeded(3))
	seen := map[string]bool{}
	for _, p := range players {
		if len(offers[p]) != 2 {
			t.Fatalf("%s offered %v", p, offers[p])
		}
		for _, id := range offers[p] {
			if seen[id] {
				t.Errorf("%s offered to two players", id)
			}
			seen[id] = true
		}
	}
}
