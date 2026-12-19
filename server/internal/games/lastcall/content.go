package lastcall

import (
	// Imported only for its side effect: it makes the //go:embed comments
	// below work. The underscore says "nothing from it is used by name".
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
)

// Everything the show says and asks is data, not code: four JSON files next to
// this one. Adding a question means editing a file and nothing else.
//
// The comments below are compiler directives. At build time Go reads each file
// into the variable under it, so the content travels inside the binary.

//go:embed trivia.json
var triviaJSON []byte

//go:embed escape.json
var escapeJSON []byte

//go:embed prompts.json
var promptsJSON []byte

//go:embed lines.json
var linesJSON []byte

// locales are the languages the content is written in. The first is the
// fallback for a player who reads neither.
var locales = []string{"en", "fr"}

// text is one string in both languages.
type text struct {
	en, fr string
}

// UnmarshalJSON lets the content files write a text as a pair,
// ["Gold", "L’or"], or as one plain string when both languages say the same
// thing ("Apple", "42"). Any type with a method of this name is given its own
// slice of the JSON to read however it likes: encoding/json checks for the
// method, and nothing here has to declare that it implements anything.
//
// The receiver is a pointer (*text) because the method has to fill in the
// caller's value. With a plain text receiver it would fill in a copy.
func (t *text) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		t.en, t.fr = one, one
		return nil
	}
	var both []string
	if err := json.Unmarshal(data, &both); err != nil {
		return fmt.Errorf("a text is a string or an [en, fr] pair: %w", err)
	}
	if len(both) != 2 {
		return fmt.Errorf("a text pair has %d parts: %s", len(both), data)
	}
	t.en, t.fr = both[0], both[1]
	return nil
}

// in is the text in a locale.
func (t text) in(locale string) string {
	if locale == "fr" {
		return t.fr
	}
	return t.en
}

// blank reports whether either language is missing.
func (t text) blank() bool {
	return strings.TrimSpace(t.en) == "" || strings.TrimSpace(t.fr) == ""
}

// question is one trivia question. The `json:"id"` after each field is a
// struct tag: it tells encoding/json which key fills the field. Fields must be
// exported (capitalised) for encoding/json to see them.
type question struct {
	ID         string `json:"id"`
	Category   string `json:"c"`
	Difficulty int    `json:"d"` // 1 to 3
	Prompt     text   `json:"q"`
	// Answers always lists the right one first; pickQuestion's caller
	// shuffles them.
	Answers []text `json:"a"`
	// Explanation is shown with the answer.
	Explanation text `json:"x"`
}

// escapeCategory is one category of the final race.
type escapeCategory struct {
	ID   string `json:"id"`
	Name text   `json:"name"`
	In   []text `json:"in"`  // things that belong
	Out  []text `json:"out"` // things that do not
}

// catalogue is everything in the JSON files, checked.
type catalogue struct {
	categories map[string]text
	questions  []question
	byID       map[string]question
	escape     []escapeCategory
	sketches   []text
	quips      []text
	lines      map[cue][]text
}

// cue is a moment the host of the show has something to say about.
type cue string

const (
	cueIntro      cue = "intro"
	cueQuestion   cue = "question"
	cueRight      cue = "right"
	cueWrong      cue = "wrong"
	cueStreak     cue = "streak"
	cueFloor      cue = "floor"
	cueShowdown   cue = "showdown"
	cueDeaths     cue = "deaths"
	cueNobodyDied cue = "nobodyDied"
	cueResults    cue = "results"
	cueRevived    cue = "revived"
	cueEscape     cue = "escape"
	cueRun        cue = "run"
	cueSteal      cue = "steal"
	cueDark       cue = "dark"
	cueEscaped    cue = "escaped"
	cueDarkEnd    cue = "darkEnd"
	cueEarly      cue = "early"
)

var allCues = []cue{
	cueIntro, cueQuestion, cueRight, cueWrong, cueStreak, cueFloor, cueShowdown,
	cueDeaths, cueNobodyDied, cueResults, cueRevived, cueEscape, cueRun, cueSteal,
	cueDark, cueEscaped, cueDarkEnd, cueEarly,
}

// content is the catalogue every match plays from. It is read once, when the
// program starts, and never changed after, so every room can read it at once
// without a lock.
var content = mustLoad()

// mustLoad parses and checks the catalogue, and panics if it is unusable. The
// files are compiled in, so a broken one is a mistake by whoever edited it,
// not something a player did: crashing at startup (and in the tests) beats a
// server that fails mid-match.
func mustLoad() catalogue {
	c, err := load(triviaJSON, escapeJSON, promptsJSON, linesJSON)
	if err != nil {
		panic(fmt.Sprintf("lastcall: content: %v", err))
	}
	return c
}

// load parses and checks the four files.
func load(trivia, escape, prompts, lines []byte) (catalogue, error) {
	var c catalogue

	var t struct {
		Categories map[string]text `json:"categories"`
		Questions  []question      `json:"questions"`
	}
	if err := json.Unmarshal(trivia, &t); err != nil {
		return c, fmt.Errorf("trivia.json: %w", err)
	}
	c.categories, c.questions = t.Categories, t.Questions
	c.byID = make(map[string]question, len(t.Questions))
	for _, q := range t.Questions {
		if err := checkQuestion(q, c.categories); err != nil {
			return c, fmt.Errorf("trivia.json: question %q: %w", q.ID, err)
		}
		if _, twice := c.byID[q.ID]; twice {
			return c, fmt.Errorf("trivia.json: two questions are called %q", q.ID)
		}
		c.byID[q.ID] = q
	}

	if err := json.Unmarshal(escape, &c.escape); err != nil {
		return c, fmt.Errorf("escape.json: %w", err)
	}
	if len(c.escape) < maxTurns {
		return c, fmt.Errorf("escape.json: %d categories, a race can need %d", len(c.escape), maxTurns)
	}
	for _, e := range c.escape {
		if e.ID == "" || e.Name.blank() || len(e.In) < escapeOptions || len(e.Out) < escapeOptions {
			return c, fmt.Errorf("escape.json: category %q needs a name and %d options each way", e.ID, escapeOptions)
		}
	}

	var p struct {
		Sketch []text `json:"sketch"`
		Quip   []text `json:"quip"`
	}
	if err := json.Unmarshal(prompts, &p); err != nil {
		return c, fmt.Errorf("prompts.json: %w", err)
	}
	if len(p.Sketch) == 0 || len(p.Quip) == 0 {
		return c, fmt.Errorf("prompts.json: no sketch or no quip prompts")
	}
	c.sketches, c.quips = p.Sketch, p.Quip

	if err := json.Unmarshal(lines, &c.lines); err != nil {
		return c, fmt.Errorf("lines.json: %w", err)
	}
	for _, q := range allCues {
		if len(c.lines[q]) == 0 {
			return c, fmt.Errorf("lines.json: nothing to say for %q", q)
		}
	}
	return c, nil
}

func checkQuestion(q question, categories map[string]text) error {
	if _, ok := categories[q.Category]; !ok {
		return fmt.Errorf("no category %q", q.Category)
	}
	if q.ID == "" || q.Prompt.blank() || q.Explanation.blank() {
		return fmt.Errorf("a text or the id is missing")
	}
	if q.Difficulty < 1 || q.Difficulty > 3 {
		return fmt.Errorf("difficulty %d", q.Difficulty)
	}
	if len(q.Answers) != answersEach {
		return fmt.Errorf("%d answers", len(q.Answers))
	}
	for _, l := range locales {
		seen := make(map[string]bool)
		for _, a := range q.Answers {
			if a.blank() || seen[a.in(l)] {
				return fmt.Errorf("answer %q is blank or there twice in %s", a.in(l), l)
			}
			seen[a.in(l)] = true
		}
	}
	return nil
}

// answersEach is how many answers a trivia question offers.
const answersEach = 4

// difficultyFor is how hard the question of a round is: easy to begin with,
// then mixed, so the late rounds are dangerous without every one being a wall.
func difficultyFor(round int) int {
	pattern := [...]int{1, 1, 2, 1, 2, 3, 2, 3, 2}
	if round >= 1 && round <= len(pattern) {
		return pattern[round-1]
	}
	return 2 + round%2
}

// pickQuestion chooses the question for a round: not asked before this match,
// of the round's difficulty, and from a category the match has used least. It
// falls back step by step rather than ever failing: any difficulty, then a
// question already asked.
func pickQuestion(round int, asked map[string]bool, used []string, r *rand.Rand) question {
	uses := make(map[string]int)
	for _, c := range used {
		uses[c]++
	}
	last := ""
	if len(used) > 0 {
		last = used[len(used)-1]
	}
	want := difficultyFor(round)

	best, bestCost := content.questions[0], int(^uint(0)>>1) // the largest int
	// r.Perm visits every question in a random order, so among equals the
	// winner is random.
	for _, i := range r.Perm(len(content.questions)) {
		q := content.questions[i]
		cost := uses[q.Category] * 10
		if q.Category == last {
			cost += 100
		}
		if q.Difficulty != want {
			cost += 1000
		}
		if asked[q.ID] {
			cost += 10_000
		}
		if cost < bestCost {
			best, bestCost = q, cost
		}
	}
	return best
}

// pickFresh chooses one of texts whose key is not in asked, or any of them
// once they have all been used. It returns the key to mark as asked.
func pickFresh(kind string, texts []text, asked map[string]bool, r *rand.Rand) (t text, key string) {
	order := r.Perm(len(texts))
	for _, i := range order {
		key = fmt.Sprintf("%s:%d", kind, i)
		if !asked[key] {
			return texts[i], key
		}
	}
	return texts[order[0]], key
}

// line is something for the host of the show to say about a cue, chosen by the
// state's own randomness so every screen hears the same one.
func (s *state) line(q cue) string {
	all := content.lines[q]
	return all[s.rng(rngLine).IntN(len(all))].in(s.locale)
}
