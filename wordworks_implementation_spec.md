# WordWorks — Party Game Implementation Specification

*A party-writing game inspired by the word-recombination and voting concept of Jackbox's Job Job. WordWorks is a new title and this document describes an original implementation, not a reproduction of proprietary code, assets, or exact prompt content.*

## 1. Game concept

Players compete in a ridiculous group job interview. During warm-up prompts, everyone writes short responses. The game collects the words from these responses and redistributes a shuffled pool to each player. Players then construct interview answers using words available in their pool, creating unexpected, funny, awkward, or surprisingly convincing responses. Everyone votes on the answers; points reward both the answer's author and contributors whose words were used.

- **Players:** 3–10
- **Typical duration:** about 15–20 minutes
- **Genre:** social writing / word construction / party voting
- **Devices:** one host display, each player on a phone or browser
- **Goal:** earn the most points by producing popular answers and contributing useful words

## 2. Core loop

1. Players join a room, choose a nickname and optional avatar.
2. A short warm-up phase collects players' written responses.
3. The game tokenizes and shuffles submitted text into individual word tiles, then redistributes a pool to each player.
4. Players assemble answers to prompts using eligible word tiles.
5. Submitted answers are displayed anonymously or under a configured display mode.
6. Players vote for their favorite answer, excluding their own.
7. Points are awarded to the answer author and, where applicable, to the owners of words used in that answer.
8. Repeat with new prompt types for each round, then announce the winner.

## 3. Suggested round structure

### Round 1 — Warm-up & interview

**Warm-up:** Each player answers 2 short, light icebreaker prompts. Require a minimum of 5 words per response. Players may answer freely; the warm-up prompts are primarily a source of words, not a judged round.

**Word pool:** Combine eligible words from warm-up responses. Shuffle the pool and distribute a usable selection to each player. The implementation should allow words from multiple contributors and track each tile's original author.

**Interview:** Give players 2 interview questions. For each, they build a response using tiles from their pool.

### Round 2 — Office hypotheticals

Repeat the word-collection / word-pool / answer / voting process, with 2 prompts focused on hypothetical workplace situations, absurd workplace policies, teamwork, or office mishaps. Optionally use new warm-up answers as the word source to keep the pool fresh.

### Round 3 — Personal pitch

Players use a final word pool to complete or answer 1–2 personal-pitch prompts, such as explaining why they are the ideal candidate or describing a questionable talent. Finish with a final vote and score reveal.

> The prompt bank should be original, editable, and categorized. Do not hard-code specific prompts from the source game.

## 4. Word tile mechanics

- Responses are split into word tiles; preserve punctuation as attached to a tile or handle punctuation as separate tiles consistently.
- Normalize whitespace and optionally filter empty tokens. Preserve capitalization where it improves the assembled sentence.
- Track metadata on every tile: `tileId`, `text`, `sourcePlayerId`, `sourceResponseId`, and whether it is a bonus or prompt-derived tile.
- Players may tap/click tiles to add or remove them from the draft.
- Players may rearrange selected tiles before submitting.
- A tile can be used at most once per answer unless the rules explicitly grant duplicates.
- Include **Shuffle** (randomizes the available tile order), **Sort** (sorts alphabetically or by length; select one consistent behavior), and **Starter** (selects a small set of random tiles as a starting suggestion).
- Optionally allow a small number of connector words from the prompt or a built-in word bank. Make this configurable; if enabled, clearly mark these as non-contributor tiles.
- Establish a configurable minimum and maximum answer length. Suggested defaults: minimum 2 tiles and maximum 18 tiles.
- A player's available tiles should be sufficient to construct both answers in a phase. Define whether tiles are consumed between answers; suggested behavior: tiles are reusable within a phase but each tile may appear only once in an individual answer.

## 5. Prompts

Create a prompt-bank data structure with categories:

- `warmup`: personal, silly, everyday, non-work questions that generate varied vocabulary
- `interview`: conventional interview questions that can be answered creatively
- `officeHypothetical`: bizarre, awkward, or imaginative workplace scenarios
- `personalPitch`: self-descriptions, talents, weaknesses, ambitions, or claims

Prompt selection should be random, avoid repeats in the same game, and be configurable by host. Add a family-friendly / moderation option for filtering inappropriate content.

## 6. Answer and voting flow

For each answer prompt:

1. Display the question and each player's word pool.
2. Start a countdown (suggested 60–90 seconds, configurable).
3. Players build and submit their answer.
4. When all have submitted, or time expires, lock answers. If a player has not submitted, allow an empty answer or automatically submit their current draft according to the host setting.
5. Present answers in a randomized order, without revealing their authors initially.
6. Each eligible voter chooses their favorite answer. A player cannot vote for their own answer. Do not permit duplicate votes or vote changes after the voting phase ends (host may configure vote changes before lock).
7. Reveal authors and vote results. Award points and show a brief contributor breakdown.

For a small group, voting may occur on each answer prompt individually. If a presentation mode is preferred, collect answers first and show them in batches, but keep each vote tied to its question.

## 7. Scoring model

Use a simple configurable scoring model. Suggested default:

- **Answer win:** the answer receiving the most votes earns 3 points for its author.
- **Vote points:** each vote received earns 1 point for the answer author (including the winning answer's votes; this is separate from the win bonus).
- **Word contribution:** each distinct source player represented by tiles in a voted-for answer earns 1 contribution point for that vote, excluding the answer's author if desired. For simplicity, contribution points are awarded only once per voter per answer, regardless of how many tiles from the same contributor are used.
- **Bonus:** optionally award 1 extra point if an answer uses words from at least 3 different contributors and receives at least one vote. This bonus should be toggleable.
- **Tie:** tied answers for highest vote count receive the win bonus, or the host may configure no tie bonus. Suggested default: each tied answer author receives the bonus.

Avoid awarding contribution points for an answer with zero votes. Track a full score ledger for transparency.

## 8. UI / UX requirements

### Host / shared screen

- Lobby with room code, player list, readiness state, and host controls.
- Round and prompt title, countdown, and phase instructions.
- Answer display with clear vote progress and results.
- Scoreboard between rounds and winner reveal.
- Host controls: start, pause, resume, skip timer, advance phase, restart round, and end game. Confirm disruptive actions.
- Responsive, high-contrast, accessible layout.

### Player device

- Join by room code; nickname and avatar selection.
- Warm-up text input with word-count feedback and minimum-word validation.
- Word pool displayed as tappable tiles. Selected tiles appear in a clearly editable answer strip.
- Remove selected tile, rearrange selected tiles, shuffle pool, sort pool, and starter controls.
- Submission confirmation, waiting screen, vote screen, and personal score summary.
- Show a player's own answer clearly during result reveal; prevent self-voting.

## 9. Game state / state machine

Suggested phases:

`LOBBY → WARMUP_INPUT → WARMUP_REVEAL_OR_PROCESS → WORD_POOL_BUILD → ANSWER_INPUT → ANSWER_REVEAL → VOTING → RESULTS → ROUND_SCORE → (next round) → FINAL_RESULTS`

Use server-authoritative transitions. Each phase has:
- phase identifier and round index
- prompt(s) and prompt identifiers
- deadline / timer state
- expected submissions or votes
- phase-specific data
- transition guard and idempotent transition logic

Do not rely on client clocks for phase transitions. Clients may display countdowns based on server deadline timestamps.

## 10. Suggested data models

```ts
type Player = {
  id: string;
  roomId: string;
  nickname: string;
  avatar?: string;
  connected: boolean;
  score: number;
};

type WarmupResponse = {
  id: string;
  playerId: string;
  promptId: string;
  text: string;
  tokens: WordTile[];
};

type WordTile = {
  id: string;
  text: string;
  sourcePlayerId: string;
  sourceResponseId: string;
};

type DraftAnswer = {
  id: string;
  playerId: string;
  promptId: string;
  selectedTileIds: string[];
  textSnapshot: string;
  submittedAt?: number;
};

type Vote = {
  voterId: string;
  answerId: string;
};

type ScoreEvent = {
  playerId: string;
  amount: number;
  reason: "vote" | "winBonus" | "wordContribution" | "multiContributorBonus";
  sourceAnswerId?: string;
  sourceVoteId?: string;
};
```

Use persistent room/game data or an equivalent server-side store. Do not treat these illustrative types as a required database schema; adapt them to the project's architecture.

## 11. Multiplayer and server requirements

- Create/join rooms with short, unique, case-insensitive room codes.
- Support 3–10 active players.
- Host authority: only the host may start or control phases.
- Synchronize submissions, votes, timers, phase transitions, and scores over WebSockets or an equivalent real-time transport.
- Validate all actions server-side: room membership, current phase, deadline, player eligibility, tile ownership/availability, answer limits, vote eligibility, and duplicate submissions.
- Handle reconnects by restoring the player's current phase, pool, draft if saved, and score.
- If a player disconnects, retain their slot. Apply configurable grace period; do not silently remove their vote or score.
- Prevent race conditions with atomic phase changes and duplicate-event protection.
- Keep answer order and vote counts server-controlled; don't expose vote totals before reveal.

## 12. Edge cases

- Player disconnects or reconnects during writing or voting.
- Player submits too few words during warm-up.
- Empty or invalid word pool after tokenization.
- Player fails to submit before deadline.
- Player is the only eligible voter for a displayed answer set or self-voting restrictions leave no eligible votes (adjust presentation or omit voting gracefully).
- Vote ties, zero-vote answers, or all players abstain.
- Duplicate nickname (allow, but use unique player IDs).
- Host disconnects (assign host to another connected player or allow recovery).
- Player joins after the game starts (audience/spectator or reject; make the policy explicit).
- Malformed, repeated, or late client events.

## 13. Settings

- Writing and voting timers
- Minimum warm-up word count (default 5)
- Minimum / maximum answer tile count
- Word-pool size or distribution strategy
- Number of prompts per round
- Whether prompt words can be used
- Whether tiles are reusable across answers in a phase
- Voting and win-bonus point values
- Contributor scoring and multi-contributor bonus
- Family-friendly prompt filter
- Anonymous answer reveal
- Late join policy

## 14. Recommended implementation roadmap

1. Build lobby, room codes, player join/reconnect, and host controls.
2. Implement authoritative game state and phase transitions.
3. Build warm-up prompts, submissions, validation, and tokenization.
4. Implement word pools and provenance tracking for each tile.
5. Build tile-selection answer editor, rearranging, shuffle, sort, and starter controls.
6. Implement answer submissions, reveal, and voting.
7. Implement scoring ledger, contributor attribution, tie handling, and scoreboards.
8. Add three-round flow, prompt categories, and finale.
9. Add disconnect recovery, moderation settings, edge-case handling, and accessibility.
10. Test with 3, 4, 6, and 10 players; simulate timeouts, reconnects, ties, duplicate events, and host transfer.

## 15. Definition of done

- A full game can be played from lobby to winner reveal with 3–10 players.
- Warm-up submissions are validated and tokenized into attributable word tiles.
- Each player can construct and submit answers using their pool, with the required editor controls.
- Votes are valid, private until reveal, and cannot be cast for the voter's own answer.
- Scoring and word-contributor points are correctly attributed and visible in a ledger.
- All rounds progress without host-side manual database intervention.
- Reconnects, timeouts, ties, and host disconnects have defined behavior.
- UI is responsive on phone and desktop and includes accessible feedback.
- The game uses its own title, prompt content, visual identity, and audio/assets rather than copying proprietary content.
