package lastcall

import (
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// scramble is the Word Scramble: the longest word out of the same ten letters.
type scramble struct{}

// soloWord is how many letters someone alone on the floor needs.
const soloWord = 5

func (scramble) fits(risk, _ int) bool { return risk >= 1 }

func (scramble) steps(int) []step {
	return []step{{pb.Step_STEP_PLAY, 35 * time.Second}}
}

func (scramble) deal(f *floor, r *rand.Rand) {
	f.letters = dealLetters(dictionaryFor(f.locale), r)
	if f.alone() {
		f.target = soloWord
	}
}

// play takes any word the letters can make. Whether it is a real word is not
// said until the reveal, so a wild guess is a gamble and not a lookup.
func (scramble) play(f *floor, id string, mv *pb.FloorMove, _ time.Time) error {
	m, ok := mv.GetMove().(*pb.FloorMove_Word)
	if !ok {
		return game.Reject(codeBadMove, "this step takes a word")
	}
	word := normalise(m.Word)
	if word == "" {
		return game.Reject(codeTextEmpty, "the word is empty")
	}
	have := countLetters(strings.ToLower(strings.Join(f.letters, "")))
	if len(word) > len(f.letters) || strings.Trim(word, "abcdefghijklmnopqrstuvwxyz") != "" || !fits(word, have) {
		return game.Reject(codeBadLetters, "%q cannot be made from %v", word, f.letters)
	}
	f.moves[id] = mv
	return nil
}

// resolve: a word's score is its length, or nothing if the dictionary does not
// have it. The shortest dies, ties included. Every letter of a real word is
// paid for, dead or alive.
func (scramble) resolve(f *floor, _ *rand.Rand) outcome {
	dict := dictionaryFor(f.locale)
	results := f.byPlayer(func(id string, res *pb.FloorReveal_Result) {
		word := normalise(f.moves[id].GetWord())
		res.Word = strings.ToUpper(word)
		res.WordValid = dict.has(word)
		if res.WordValid {
			res.Score = int32(len(word))
			res.Money = res.Score * rewardLetter
		}
	})
	f.killLowest(results, math.MaxInt) // no word is long enough to be safe
	return outcome{results: results, bestWord: strings.ToUpper(dict.longest(f.letters))}
}
