# Friendprint — Game Design & Implementation Brief

*A social personality party game inspired by the broad concept of Jackbox's Role Models, rebuilt with original content and a scalable ruleset.*

> **Working title:** Friendprint  
> **Tagline:** Your friends know your type. Time to prove it.  
> **Recommended format:** 3–12 players, 15–20 minutes, 3 rounds  
> **Device model:** One shared host screen + each player joins on a phone or browser

---

## 1. The core idea

Friendprint is a group personality-mapping game. In each round, the group receives a theme containing a set of fictional roles or personality types. Every player privately matches the people in the room—including themselves—to the roles they think fit best.

Once everyone submits, the game reveals the group's consensus. The person most commonly associated with each role receives that role. When the group cannot agree between two or more people, those candidates face a quick tie-breaker challenge.

Players earn points for predicting the group's consensus and for winning tie-breakers. At the end, the roles a player earned are combined into a ridiculous custom title that summarizes their "friend group identity."

The main appeal is social recognition and funny disagreements—not trivia knowledge. The best moments happen when the whole group agrees that someone is obviously a certain type, or when a tie-breaker exposes how differently people see each other.

## 2. Format and recommended settings

| Setting | Recommended implementation |
|---|---|
| Players | 3–12 |
| Duration | 15–20 minutes |
| Rounds | 3 |
| Categories per round | 1 selected theme |
| Voting | Private, simultaneous submissions |
| Scoring | One combined leaderboard |
| Winner | Highest total score after the final reveal |
| Audience | Optional spectators; no voting in the first version |

**Original-game reference:** Jackbox lists Role Models as a 3–6 player, approximately 15-minute voting game. This brief keeps its central social-matching loop but proposes 3–12 players and a few implementation choices so it can work as a standalone game.

## 3. How a round works

### Step 1 — Choose a theme

The host screen presents three possible themes. Players vote for the one they want to play. The theme with the most votes is selected; break a category-vote tie randomly.

Examples of original theme ideas:

- **The Office Survival Kit:** The Planner, The Firefighter, The Procrastinator, The Overthinker, The Ghost.
- **Fantasy Guild:** The Leader, The Healer, The Trickster, The Tank, The Wild Card.
- **Group Trip:** The Navigator, The Snack Dealer, The One Who Gets Lost, The Photographer, The Impulse Buyer.
- **School Archetypes:** The Overachiever, The Class Clown, The Quiet Genius, The Last-Minute Hero, The Daydreamer.
- **Apocalypse Crew:** The Negotiator, The Builder, The Scavenger, The Optimist, The First to Panic.
- **Everyday Chaos:** The Alarm Snoozer, The Voice of Reason, The Instigator, The Human Search Engine, The Walking Disaster.

Themes should be funny, easy to understand, and broad enough that everyone can judge everyone else. Include non-pop-culture themes so players do not need to know specific movies, games, or celebrities.

### Step 2 — Reveal the roles

Display the theme's role cards. Each role should have:

- A short role name.
- A one-sentence description explaining the archetype.
- Optionally, a small original icon or illustration.

For example, in **Group Trip**:

| Role | Description |
|---|---|
| The Navigator | Somehow knows where everyone is going. |
| The Snack Dealer | Packed enough food for a week-long expedition. |
| The Photographer | Documents everything instead of living in the moment. |
| The Impulse Buyer | Has already booked an unnecessary activity. |
| The Lost One | Is missing despite standing five metres away. |

For a clean first version, create the same number of roles as players in the lobby. If the theme contains more roles than players, randomly select the required number or allow the game to choose a balanced subset.

### Step 3 — Everyone assigns the roles

Each player privately creates their own complete match-up of the group.

**Recommended rule:** Each player must assign exactly one person to each role, and each person can receive only one role on that player's ballot. In other words, every ballot is a one-to-one mapping between the people playing and the roles in the theme.

Example with four players:

| Role | Player A's ballot |
|---|---|
| The Planner | Alex |
| The Instigator | Sam |
| The Overthinker | Jamie |
| The Wild Card | Taylor |

Players may assign a role to themselves. They cannot see anyone else's ballot before submitting. Allow players to change their choices until they press **Lock In**.

**Mobile UX recommendation:** Show one role at a time with a row/grid of player avatars to choose from. Once selected, mark that player as used and move to the next role. Also provide a progress indicator such as `3 of 6 roles assigned` and a final review screen before submission.

### Step 4 — Reveal the group's results

After all ballots are locked, calculate the results role by role.

For each role:

1. Count how many ballots assigned each player to that role.
2. The player with the most votes is the provisional winner of that role.
3. If there is a single leader, award the role to that player.
4. If two or more players tie for the lead, send those tied players into a tie-breaker.
5. Reveal the winning player and the vote distribution on the shared screen.

Use a dramatic reveal: show the role card first, then reveal the player who received the most votes. A short animation, sound effect, or group reaction pause makes each result more entertaining.

### Step 5 — Resolve ties with a quick experiment

A tie-breaker is a short mini-game between the players tied for a role. It should take about 10–20 seconds, be easy to understand, and work with the devices available.

Possible tie-breaker formats:

- **Fastest Finger:** Tied players tap a button as soon as a signal appears. First valid response wins. Add a randomized delay to prevent timing the signal.
- **One-Word Defence:** Each tied player submits one word explaining why they deserve the role. The rest of the group votes for the best answer.
- **Quick Choice:** The game asks a funny role-related question and tied players make a choice. The group votes for the answer that best fits the role.
- **Tiny Drawing:** Tied players draw a simple prompt in a short time. The group votes for the best drawing.
- **Closest Guess:** Tied players estimate a silly number or quantity. The closest answer wins.

For the MVP, implement **One-Word Defence** or **Quick Choice** first. They are simple to build and create funny moments without requiring complex real-time input handling.

If a tie-breaker itself ends in a tie, run one sudden-death prompt. If that is still tied, randomly select the winner so the round cannot stall.

### Step 6 — Award points

Use a simple, transparent scoring system.

**Recommended scoring rules:**

- **+1 point** to a voter each time their ballot selected the final winner of a role. This rewards predicting the group's consensus.
- **+2 bonus points** to the player who wins a tie-breaker. This rewards winning the experiment itself.
- The person who receives a role does not automatically get points just for receiving it; they score through their own predictions and tie-breaker wins.

Example: The group decides that Alex is **The Planner**. Every player who assigned Alex to The Planner receives 1 point. If Alex had to beat Jamie in a tie-breaker, Alex also receives the 2-point tie-breaker bonus.

Show a brief score animation after each role, but keep the full leaderboard for the end of each round so the reveal does not become too slow.

### Step 7 — Build the round's personality result

At the end of the round, display the roles each player earned. Each player may receive zero, one, or several roles depending on the group vote results.

Show a short recap such as:

- Alex — The Planner
- Sam — The Instigator
- Jamie — The Overthinker
- Taylor — The Wild Card

Then display updated scores and move to the next round.

## 4. Game structure and pacing

Use three rounds for a 15–20 minute session.

| Phase | Suggested time |
|---|---:|
| Join room and explain rules | 1–2 min |
| Theme vote and role assignment | 2–3 min per round |
| Result reveal and tie-breakers | 1–2 min per round |
| Final title reveal and winner | 2 min |

Keep the pace moving. Use short timers as a fallback, but never submit a player's ballot automatically without clearly warning them. If someone disconnects, preserve their last saved choices and let them reconnect.

## 5. Final master title

After the last round, create a funny title for every player using the roles they earned throughout the game.

The title should combine role descriptors from different rounds into a phrase that sounds like a personality diagnosis or fantasy character class.

Examples:

- **The Chaotic Snack-Summoning Strategist**
- **The Sleepy Professional Instigator**
- **The Overthinking Adventure Goblin**
- **The Legendary Human GPS Disaster**

### Suggested title-generation system

Do not rely on an AI call for the basic game to function. Give each role metadata that can be combined deterministically:

```json
{
  "id": "snack_dealer",
  "name": "The Snack Dealer",
  "description": "Always has food for everyone.",
  "titleWords": {
    "adjective": "Snack-Summoning",
    "noun": "Provider",
    "vibe": "Chaotic"
  }
}
```

At the end:

1. Collect the player's earned roles from all rounds.
2. Select one adjective-like word and one noun-like word from different roles.
3. Optionally add a third descriptor based on the player's most frequent role type.
4. Combine the words using a title template.
5. Avoid duplicate words and awkward combinations.

Provide a curated fallback title for players who earned very few roles. AI-generated titles can be an optional enhancement, but validate their length and filter inappropriate output.

## 6. Lobby and player experience

### Host screen

The host screen should display:

- Game logo and short instructions.
- A room code and join URL.
- A QR code for joining on mobile.
- Joined player names and avatars.
- A start button enabled when the minimum player count is reached.
- Current phase, timer, and reveal animations during gameplay.

### Player device

Each player joins using a room code and enters a display name. Their phone acts as a private controller for:

- Choosing a theme.
- Assigning people to roles.
- Locking in a ballot.
- Participating in tie-breakers.
- Viewing their own score and final title.

Players must never see private ballots before the reveal. The host screen should not expose any unsubmitted or hidden selections.

### Player count handling

The original Role Models is designed for 3–6 players. Friendprint's proposed range is 3–12.

For 3–6 players, use the full one-to-one ballot described above. For 7–12 players, retain the same rule but make the assignment interface compact: role cards in a vertical list, player avatars in a horizontal selector, and clear confirmation of each assignment. If testing shows that ballots take too long at 12 players, add an optional **Quick Vote** mode in which each player is assigned a smaller set of other players to judge. Keep this as a separate mode because it changes the voting math.

## 7. Content format

Store themes and roles as data rather than hard-coding them into the game logic.

Example theme data:

```json
{
  "id": "group_trip",
  "name": "Group Trip",
  "description": "Who would everyone become on a chaotic group vacation?",
  "roles": [
    {
      "id": "navigator",
      "name": "The Navigator",
      "description": "Somehow knows where everyone is going.",
      "titleWords": {
        "adjective": "All-Knowing",
        "noun": "Navigator",
        "vibe": "Prepared"
      },
      "tieBreakerTypes": ["quick_choice", "one_word_defence"]
    },
    {
      "id": "snack_dealer",
      "name": "The Snack Dealer",
      "description": "Packed enough food for a week-long expedition.",
      "titleWords": {
        "adjective": "Snack-Summoning",
        "noun": "Provider",
        "vibe": "Chaotic"
      },
      "tieBreakerTypes": ["quick_choice", "fastest_finger"]
    }
  ]
}
```

The example only shows two roles for readability. Production themes should contain enough roles for the supported lobby size or use a role-selection function to pick the required number.

### Content design guidelines

- Write original roles, descriptions, themes, and tie-breaker prompts.
- Prefer playful archetypes over insults or personal attacks.
- Avoid themes that require specialized fandom knowledge.
- Give every role a distinct personality so players can make meaningful choices.
- Add a family-friendly content filter and an option to hide mature themes.
- Let players report or skip a theme that makes the group uncomfortable.

## 8. Suggested technical architecture

This is a browser-based party game with one authoritative room state and multiple connected clients.

### Recommended stack

A straightforward implementation could use:

- **Frontend:** React with TypeScript (Next.js is also suitable).
- **Realtime communication:** Socket.IO or WebSockets.
- **Backend:** Node.js with TypeScript.
- **Storage:** In-memory room state for the first local prototype; Redis or a database only if persistent rooms or larger scale are needed.
- **Content:** JSON files containing themes, roles, and tie-breaker prompts.

The same design can be implemented with another stack. The key requirement is that the server, not an individual browser, controls the authoritative game state and scoring.

### Main server responsibilities

- Create rooms and generate unique room codes.
- Accept player joins and reconnects.
- Validate player count and unique display names.
- Move the room through game phases.
- Send each player only the information they are allowed to see.
- Accept and lock private ballots.
- Calculate role vote totals and ties.
- Run tie-breakers and validate submissions.
- Calculate scores and publish reveals.
- Generate final player titles and declare the winner.

### Suggested game phases

```text
LOBBY
  -> THEME_VOTE
  -> ROLE_ASSIGNMENT
  -> ROLE_REVEAL
  -> TIEBREAKER (only when needed)
  -> ROUND_SCORE
  -> next round: THEME_VOTE
  -> FINAL_REVEAL
  -> GAME_OVER
```

Use a server-side state machine. Reject actions that do not match the current phase—for example, do not accept role assignments after the reveal has started.

### Suggested data model

```ts
type Player = {
  id: string;
  name: string;
  avatar?: string;
  connected: boolean;
  score: number;
};

type Role = {
  id: string;
  name: string;
  description: string;
  titleWords?: {
    adjective?: string;
    noun?: string;
    vibe?: string;
  };
};

type Ballot = {
  playerId: string;
  // roleId -> selected playerId
  assignments: Record<string, string>;
  submittedAt: number;
};

type RoleResult = {
  roleId: string;
  voteCounts: Record<string, number>;
  tiedPlayerIds: string[];
  winnerPlayerId?: string;
  tiebreakerId?: string;
};

type GameRoom = {
  code: string;
  phase: "LOBBY" | "THEME_VOTE" | "ROLE_ASSIGNMENT" | "ROLE_REVEAL" |
         "TIEBREAKER" | "ROUND_SCORE" | "FINAL_REVEAL" | "GAME_OVER";
  players: Player[];
  currentRound: number;
  totalRounds: number;
  currentThemeId?: string;
  ballots: Ballot[];
  results: RoleResult[];
  earnedRoles: Record<string, string[]>; // playerId -> roleIds
};
```

### Ballot validation

When a ballot is submitted, validate on the server that:

1. The sender is a joined player in that room.
2. The room is in `ROLE_ASSIGNMENT`.
3. The player has not already locked a ballot.
4. Every required role has exactly one selected player.
5. Every selected player belongs to the same room.
6. No player is assigned to more than one role on that ballot.

Do not trust client-submitted score totals or vote counts. Recalculate all results on the server from the stored ballots.

## 9. Important edge cases

- **A player disconnects before submitting:** Keep their connection slot reserved and allow reconnecting with the same player token.
- **A player disconnects after submitting:** Keep their ballot; they do not need to reconnect for the round to count.
- **A player leaves permanently:** For the MVP, pause and let the host remove them before the next round. Do not silently change the number of roles mid-ballot.
- **A category vote ties:** Randomly select among the tied themes.
- **A role vote ties:** Run a tie-breaker among only the tied candidates.
- **A tie-breaker submission ties:** Use sudden death, then random selection as the final fallback.
- **A player receives no roles:** Give them a humorous fallback title based on a neutral role or a playful "mysterious" template; do not fabricate earned roles.
- **Not enough content for a large room:** Select or generate a role set that contains exactly one role per player.
- **Repeated themes:** Avoid repeating a theme within the same game unless the content pool is exhausted.

## 10. Build order (MVP first)

Implement in this order so the game becomes playable early:

1. **Room and lobby:** Create room, join with code, show players, start game.
2. **Theme and role data:** Load a few original themes from JSON.
3. **Private role assignment:** Each player maps all roles to unique players and locks their ballot.
4. **Server-side tally:** Calculate vote totals and identify ties.
5. **Reveal screen:** Animate each role winner and show vote counts.
6. **Basic tie-breaker:** Build one simple tie-breaker type and sudden-death fallback.
7. **Scoring:** Award consensus points and tie-breaker bonuses.
8. **Three-round loop:** Move between rounds and preserve scores.
9. **Final titles:** Combine role metadata into each player's custom title.
10. **Polish:** Add sounds, animations, avatars, timers, reconnects, and content moderation.

### MVP acceptance checklist

- [ ] 3 or more players can join one room.
- [ ] The host can start a game with a valid player count.
- [ ] Each player can privately assign every role to a different player.
- [ ] The server rejects incomplete or invalid ballots.
- [ ] No player can see another player's ballot before the reveal.
- [ ] The game correctly calculates the most-voted player for each role.
- [ ] Ties trigger a tie-breaker and always resolve.
- [ ] Correct consensus predictions and tie-breaker wins award points exactly once.
- [ ] Scores persist across all three rounds.
- [ ] Final titles are generated from roles actually earned.
- [ ] The game ends with a combined leaderboard and winner announcement.

## 11. Design principles

- **Keep it social:** The game should create funny conversations, not feel like a spreadsheet or quiz.
- **Make reveals the highlight:** Use suspense, pacing, and clear vote results.
- **Keep private choices private:** Secret ballots are essential to honest answers.
- **Make ties entertaining:** A tie should create a memorable moment, not a frustrating delay.
- **Keep rules explainable:** A new player should understand the assignment mechanic after one short example.
- **Make it original:** Use your own title, themes, role names, prompts, visual identity, sounds, and code. Treat this document as a design brief for a new game, not a request to copy Jackbox's assets or text.

## 12. Reference and fidelity notes

The public Jackbox description confirms the central loop: players choose a category, match each player (including themselves) to a role in that category, resolve split votes with role-specific tie-breaker experiments, earn points for matching the majority and winning tie-breakers, and receive a final combined "master role." It lists the original game as 3–6 players and approximately 15 minutes.

The public description does **not** specify every detail of the original's ballot interface, exact point values, complete tie-breaker catalogue, or all timing rules. Therefore, the one-to-one ballot, exact scoring values, three-round structure, and technical architecture above are **recommended design decisions for Friendprint**, not claims about hidden or exact Role Models implementation details.

Sources:

- Jackbox Games — Role Models: https://www.jackboxgames.com/games/the-jackbox-party-pack-6/role-models
- Jackbox Games — Announcing Role Models (August 27, 2019): https://www.jackboxgames.com/blog/announcing-the-final-game-in-the-jackbox-party-pack-6-role-models
- Jackbox Games Support — Player counts: https://support.jackboxgames.com/hc/en-us/articles/15794756085015-How-many-players-can-join-each-game
