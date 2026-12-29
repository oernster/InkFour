# InkFour: Requirements

What InkFour does, rule by rule. Phase 1 is built: Appendix C names the test behind each of its rules. Phases 2 and 3 are
written down but not built, so nothing in the app does what they say.

## 1. Introduction

### 1.1 Purpose

Four in a row for the reMarkable Paper Pro: two people at one tablet or one person against the computer. The board fills
the screen and looks like an object. Later releases let the reader look into a finished game, solve positions exactly where
the tablet can and learn why the game comes out as it does. InkFour always says whether it has proved a thing or only
estimates it.

### 1.2 Intended audience

Whoever plays on the tablet and whoever builds and maintains the app.

### 1.3 Scope

Three phases. **All are in scope.** Each phase ends in a release; work on the next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | The whole upright game on four sizes of board, for two people and against the computer at four levels; players, clocks, taking back, trying a move, saving, results and local ratings; three looks; how to play |
| 2 | 1.1.0 | Analysis with the exact solver, review of a finished game, positions set up by hand, import and export, further looks |
| 3 | 1.2.0 | Puzzles, lessons, reference, the laboratory, boards from 4 to 12 a side, four variants |

Won't this time:

- Two variants played at once, such as the reversed game on a round board.
- A complete table of the standard board: the published one is 89.6 GB (RULES.md, P-12).
- Play between two tablets.
- Recognising a drawn board or moves written by hand.

Out of scope (decided, not deferred):

- **Any line length but four.** No rule, setting, file or hidden key changes it. A line of exactly four and no more is not
  offered either: a longer line holds four.
- Boards with counters already in them at the start, counters with powers of their own.
- A search engine from outside, on the tablet or on a server.
- Ratings of any body, percentages of accuracy, chances of winning.
- Sound, falling counters, any other animation.
- Accounts, telemetry, adverts.
- The trade name, colours, board or artwork of any maker of the game.
- Choosing the layout by hand: it follows the way the tablet is held (FR-003).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Line | Four or more joined cells of one side in a row, a column or a diagonal |
| Window | Four joined cells of the board in one direction, whatever is in them |
| First side, second side | The side that makes move 1 and the other one. Neither is a colour |
| Counter | One piece of one side |
| Drop | A move that puts a counter into a column, where it takes the lowest empty cell |
| Move number | How many moves have been made, both sides counted. The standard board has at most 42 |
| Move text | A game as the numbers of its columns from the left: `2131475` is column 2, then 1, then 3 and so on. The first side makes the odd moves |
| Cell name | Column letter from the left with the row from the bottom: a1 is the lowest left cell |
| Position | The counters on the board, whose turn it is, the size and the variant; where counters can be taken out, how often each earlier position came as well |
| Proven | Settled by a complete search of every reply that matters or by the rules themselves |
| Bound | Proven to be at least or at most a value, with the value itself not settled |
| Estimate | A figure of a search that was cut off. It proves nothing |
| Unknown | No proof, no bound and no estimate worth showing |
| Threat | An empty cell that would complete a line for one side |
| Playable threat | A threat whose cell can be filled with the next move |
| Budget | The most time, positions and memory one search may use |
| Casual game, rated game | A game in which help is allowed; one that counts towards local ratings and allows none |
| Trying a move | Playing on from the live game in a branch that leaves the game as it is |
| Look | A frame with its slots and two sorts of counter |

### 1.5 References

- RULES.md beside this file: every rule and every published result with the page it was read on
- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- InkBoard: REQUIREMENTS.md, section 2.3 (facts of the tablet)
- reMarkablePro-common: ARCHITECTURE.md, section 2 (what is shared)
- The product plan (Appendix A follows its numbers)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through the `reMarkablePro-common` module. It is the
first of five board games. These parts of it come from the shared module and are only named here: players, game clocks,
taking back by agreement, trying a move, saved games and their list, results and ratings, the new game page.

### 2.2 User classes

| Class | Needs | May not |
|---|---|---|
| Player | To play, to be shown whose turn it is, to stop and go on another day | Change a finished game |
| Two players at one tablet | To agree on taking back; to see the board the right way up from both ends | Take back a move of a rated game |
| Reader | To study positions and to know what is proved | Take an estimate for a proof without being told |

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one 1620 x 2160 surface in RGB565, taps in
surface pixels, a rotation code on connecting and on every turn. It has four Cortex-A53 cores at 1.8 GHz and 2 GB of memory
with about 1.4 GB free. A full redraw takes about half a second. The tablet falls asleep within seconds of the last touch and
every program on it stands still until it wakes; the shared `awake` package holds it awake while a program asks.

The search looks at about 778,000 positions a second on it (measured with one thread and a table of 64 MB). The tablet runs up
to five times slower for two or three seconds now and then, whatever is asked of it (measured); why is not known.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkFour"; its folder is
  `/home/root/xovi/exthome/appload/inkfour`.
- C-2: All application files live under `/home`.
- C-3: **The line is four.** It is one constant of the domain, `Line = 4`. No type, parameter, setting, message or file field
  carries a line length.
- C-4: Go only, on the tablet and in the commands. The solver is the app's own code; no engine, table or code of others is
  used without the user's word.
- C-5: The rules are pure domain code. No search is ever the authority on what is legal or on who has won.
- C-6: Clean architecture as in the other apps: ui → application → domain ← infrastructure, held by structural tests;
  domain and application at 100% coverage.
- C-7: Code the other apps share comes from `reMarkablePro-common` through a `replace` directive to the sibling folder.
- C-8: No user-specific data in source code, documentation or tests. Example names are Player 1 and Player 2.
- C-9: No picture, puzzle or text is released until its source's terms allow it to be passed on, commercially as well.
- C-10: The app's icon is the supplied one: `2131475` on the standard board, which is a legal win for the first side.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Cream counters, teal counters and empty slots can be told apart on the panel in the walnut look (measurement T-6) | The user, on the tablet | The first build shown on the tablet |
| A-2 | A board redrawn alone changes without a flash of the whole panel (measurement T-5) | The user, on the tablet | The first build shown on the tablet |

### 2.6 Budgets and the measurements that fix them

The figures of phase 1 are named constants of the app. Those of phase 2 and 3 are starting points for a measurement, not results.

| ID | Budget | Figure | Measurement on the tablet |
|---|---|---|---|
| B-1 | Longest search for a move of the computer: Beginner, Intermediate | 1 s | T-1 |
| B-2 | The same: Advanced | 2 s | T-1 |
| B-3 | The same: Expert | 12 s | T-1 |
| B-4 | Table of positions met before | 64 MB | T-3 |
| B-5 | Search threads | 1, so that three cores stay free for taps and drawing | T-2 before phase 2 |
| B-6 | Quick look in analysis, for all columns together | 10 s | T-4 |
| B-7 | Deep look in analysis | 5 min | T-4 |
| B-8 | Review of a game, for each position | 5 s | T-4 |
| B-9 | Longest one counting run in the laboratory | 60 s | T-7 |

| ID | Named measurement | How |
|---|---|---|
| T-1 `speed/moves` | Positions a second; time to a proven result | A command solves 6 sets of 100 stored positions (after 8, 12, 16, 20, 24 and 28 moves) with 1 thread; it writes the median, the 95th percentile and the longest time, with how many of each set were settled within B-1, B-2 and B-3 |
| T-2 `speed/threads` | Gain of 2, 3 and 4 threads; time from a tap on Stop to the frame handed to AppLoad | The set of 12 moves again, with a tap sent every 2 s |
| T-3 `speed/table` | Positions searched with a table of 16, 32, 64, 128 and 256 MB; resident memory read from `/proc` | The set of 12 moves again |
| T-4 `speed/analysis` | Columns settled in B-6 and in B-7, by move number | Every position of 20 stored games |
| T-5 `panel/drop` | Time from a tap to the frame handed over, for the board alone and for the whole page | 50 drops; the panel's own part by eye with a stopwatch |
| T-6 `panel/looks` | Whether each look reads at arm's length in daylight and under a lamp | The user, one page for each look with every state of a cell |
| T-7 `speed/counting` | Positions counted within B-9, by size of board | The laboratory's own command |
| T-8 `battery/search` | Battery used and warmth of the back after 30 min of searching with B-5 threads | The battery's own percentage at start and end; a thermometer |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could. "Won't" is in section 1.3. A Must is what no correct game, true statement or safe
file can do without. A Should belongs to the same release and is the first to be talked about if something has to give. Each
requirement names its phase by its section or beside its priority.

### 3.1 Every page

**FR-001 Front page** (Must, phase 1)
InkFour shall show a front page with one tile for each part that release has.
Acceptance: 1.0.0 with one unfinished game shows six tiles: Continue, New game, Games, Players, Equipment, How to play.
1.1.0 adds Analyse. 1.2.0 adds Puzzles, Lessons, Laboratory and Reference.

**FR-002 Open where it was** (Must, phase 1)
When InkFour starts, it shall show the page that was showing when it ended.
Acceptance: the process is killed after move 9 of a game; the next start shows that game after move 9.

**FR-003 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkFour shall draw whatever is showing again in the landscape layout for codes 1 and 2 and
in the portrait layout for codes 0 and 3.
Acceptance: a test per page turns a fake screen, then taps a control of the new layout; a shown preview is still shown.

**FR-004 Corner menu** (Must, phase 1)
InkFour shall offer in the shared corner menu, which opens over the page showing: Back, About, Licence and Close
InkFour.
Acceptance: Close returns to the tablet's interface; the game is in the list of games.

**FR-005 Every action saved at once** (Must, phase 1)
When an action is accepted, InkFour shall save it before it draws the result.
Acceptance: a test kills the app between the save and the drawing for each kind of action (drop, taking back, resigning, a
change of player); the next start holds that action once.

**FR-006 Action that cannot be saved** (Must, phase 1; the failure path of FR-005)
If an action cannot be saved, then InkFour shall leave the game as it was before that action and say so in words on the page.
Acceptance: with the folder read-only, a drop shows the words; the board shows no new counter.

**FR-007 File that cannot be read** (Must, phase 1; the failure path of FR-002)
If the saved state cannot be read, then InkFour shall set the file aside under another name and open the front page with words
that say so.
Acceptance: a file cut off after 100 bytes is still in the folder afterwards.

**FR-008 No way to nowhere** (Should, phase 1)
Where a button would lead to nothing, InkFour shall leave the button out; an arrow at its end is drawn grey instead.
Acceptance: with no unfinished game there is no Continue; a rated game shows no Take back.

**FR-009 Drop that is not possible** (Must, phase 1)
If a player taps a full column, then InkFour shall say "Column 4 is full" with that column's number and leave the turn with
the same player.
Acceptance: after `444444` a tap on column 4 shows the words; the move number stays 6.

**FR-010 Key beside every mark** (Should, phase 1)
Where a page shows a mark, a number or a letter on a board, InkFour shall show its key on the same page.
Acceptance: a test finds a key line for each kind of mark drawn, on every page in both layouts.

**FR-011 No trade name** (Must, phase 1)
InkFour shall name the game "four in a row" in every text, file and picture of its own; a work whose title holds a trade name
is named by its author, year and publisher alone.
Acceptance: a test searches every string, asset name and document of the repository for a list of trade names; only RULES.md
may hold one, inside an address.

**FR-012 Notes by hand** (Should, phase 1)
When the reader taps Notes on the page of one game, InkFour shall open the shared notebook of that game.
Acceptance: a note on a finished game is there after a restart; the list of games has no Notes.

**FR-013 Ink that cannot be saved** (Should, phase 1; the failure path of FR-012)
If a note cannot be saved, then InkFour shall say so on the notebook's page and keep the ink on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

### 3.2 Phase 1: the rules

Positions are given as move text on 7 x 6 unless a size is named. Each was played through by a small array program apart
from the app as well.

**FR-020 A drop** (Must)
When a side drops a counter into a column that is not full, the rules shall put it into the lowest empty cell of that column.
Acceptance: `444` fills d1, d2 and d3; the first side holds d1 and d3.

**FR-021 A drop that is not legal** (Must; the failure path of FR-020)
If a drop names a full column, a column outside the board or a game that is over, then the rules shall refuse it with the
reason and return the position unchanged.
Acceptance: a seventh 4 after `444444`, column 0, column 8 and any column after `2131475` are each refused.

**FR-022 Turns** (Must)
The rules shall give the odd moves to the first side and the even moves to the second.
Acceptance: after `2131475` the first side has 4 counters and the second has 3.

**FR-023 A win** (Must)
When a drop leaves four or more joined counters of the side that moved in a row, a column or a diagonal, the rules shall end
the game as a win for that side.
Acceptance:

| Move text | Winner | Line |
|---|---|---|
| `2131475` | first | b1 c1 d1 e1, the icon's position |
| `1212121` | first | a1 a2 a3 a4 |
| `665655444613` | second | c1 d2 e3 f4, rising |
| `34633431455` | first | c4 d3 e2 f1, falling |

**FR-024 Three is not enough** (Must)
The rules shall not end a game for a line shorter than four.
Acceptance: `213147` has first side counters on b1, c1 and d1 and goes on.

**FR-025 No line round an edge** (Must)
On an ordinary board the rules shall count no line that leaves the board at one edge and comes back at another.
Acceptance: `161676251521121` gives the first side a5, a6, b1 and b2 and goes on; `6611227` gives it f1, g1, a1 and b1 and
goes on.

**FR-026 Longer lines and several at once** (Should)
When one drop completes more than one window, the rules shall report every one of them with one single win.
Acceptance: `1122335566774` is a win for the first side with seven joined counters, a1 to g1, in four windows.
`34211432145364` is a win for the second side with a1 b2 c3 d4 and d1 d2 d3 d4, which share d4.

**FR-027 A draw** (Must)
When the last empty cell is filled and no line is complete, the rules shall end the game as a draw.
Acceptance: `174166227341672362665415453424277135575133` is a draw after 42 moves.

**FR-028 A win with the last counter** (Must)
When the drop that fills the board completes a line, the rules shall end the game as a win.
Acceptance: `533551172714257375353237116174664466224426` is a win for the second side at move 42 with c3 d4 e5 f6.

**FR-029 Four sizes of board** (Must)
InkFour shall offer boards of 5 x 4, 6 x 5, 7 x 6 and 8 x 7, columns first, with 7 x 6 chosen at the first start.
Acceptance: the boards have 17, 39, 69 and 107 windows, counted by a test and by
R(C - 3) + C(R - 3) + 2(C - 3)(R - 3) for C columns and R rows.
Rationale: each of the four fits the solver's one word of 64 bits, C x (R + 1) being 25, 36, 49 and 64.

**FR-030 The line stays four** (Must)
The rules shall use a line of four on every board and in every variant.
Acceptance: a structural test finds no parameter, field or setting for it; a saved file with a field `line`, `connect`,
`target` or any other field it does not know is refused; `213147` goes on at every size that can hold it.

**FR-031 What is known of a size** (Should)
InkFour shall show beside each size what is proved of it: for 7 x 6 and 8 x 7 "the first side can always win", for 5 x 4 and
6 x 5 "a draw with best play by both".
Acceptance: the four texts equal RULES.md, P-1 and P-7.

**FR-032 Two makings of the rules agree** (Must)
The board of bits shall give the same legal moves, winner and lines as the plain array board.
Acceptance: a test compares both over all 161,029 positions of 4 x 4 and over 1,000,000 chance games at each size of FR-029.
The positions of 7 x 6 after 0 to 6 moves number 1, 7, 49, 238, 1120, 4263 and 16,422.

### 3.3 Phase 1: the board on the page

Pitch is the distance between the middles of two neighbouring columns. The frame is 30 px wide on each side of the cells. An
arrow stands over each column that is not full and its number under it. Players, clocks, words and buttons are above and below
the board in portrait, to the right of it in landscape.

| Size | Pitch in both layouts |
|---|---|
| 5 x 4 | 294 |
| 6 x 5 | 245 |
| 7 x 6 | 210 |
| 8 x 7 | 180 |
| 9 x 8 (phase 3) | 157 or 150 |
| 12 x 12 (phase 3) | 105 or 100 |

**FR-040 Board as large as the page allows** (Must)
InkFour shall draw each board at the pitch of the table above, square in its cells and in the middle of its place.
Acceptance: at every size in both layouts the board is whole on the page; no column is under 90 px wide.

**FR-041 The whole column answers** (Must)
When a player taps the arrow over a column, a cell of it or the number under it, InkFour shall take the tap as that column.
Acceptance: a test taps the four corners of each column's strip, 5 px inside its edges, at each size in both layouts.

**FR-042 Look before the drop** (Must)
While "Show the counter first" is on, when a player taps a column, InkFour shall show a ghost counter in the cell it would
fill and drop it only on a second tap on that column.
Acceptance: a tap on 4 then on 5 shows a ghost at e1 alone; nothing is saved until the second tap on 5.
Rationale: a move cannot be taken back alone; the panel answers half a second after a wrong tap. It is on at
the first start.

**FR-043 Straight away** (Should)
While "Show the counter first" is off, when a player taps a column, InkFour shall drop the counter at once.
Acceptance: one tap on column 4 of an empty board saves move 1.

**FR-044 What the game page shows** (Must)
InkFour shall show on the game page both players with their counters, the words "to move" beside the one whose turn it is, the
move number, the last counter dropped by a ring round it and the clocks where the game has them.
Acceptance: inspection of the golden images; the plate of the side to move has a thicker edge as well.

**FR-045 The winning line** (Must)
When a game is won, InkFour shall mark every cell of every winning window with a thick ring and draw a bar through each line.
Acceptance: `34211432145364` shows two bars and seven ringed cells; with the colours taken out they are still told apart.

**FR-046 No animation** (Should)
InkFour shall draw a drop as one change from the board before to the board after, showing again only the parts that changed.
Acceptance: the fake screen receives no whole frame for a drop and no picture of a counter on its way.

**FR-047 Board turned for the second player** (Should)
While "Turn the page to whoever moves" is on, when the turn passes between two people, InkFour shall draw the whole page
turned by half a circle.
Acceptance: after move 1 the row numbered 1 is nearest to the second player; a tap where column 1 is drawn drops into
column 1. Counters fall towards row 1 as before.

**FR-048 Resign** (Should)
When a player confirms Resign, InkFour shall end the game as a win for the other player.
Acceptance: Resign asks once and says who then wins; the result says that a player resigned.

**FR-049 Resigning not confirmed** (Should; the failure path of FR-048)
If a player answers No to Resign, then InkFour shall show the game unchanged.
Acceptance: turn, clocks and move number are as before.

**FR-050 Pause** (Should)
When a player taps Pause, InkFour shall stop the clocks and cover the board until Go on is tapped.
Acceptance: the clocks read the same before and after; the columns do not answer in between.

### 3.4 Phase 1: a new game

**FR-055 The new game page** (Must)
InkFour shall let the reader set on one page: who has which counters, the level of a computer side, the size, who starts, the
clock and whether the game is casual, rated or a match.
Acceptance: a new install shows Player 1 against Player 2, 7 x 6, teal against cream, no clock, casual.

**FR-056 Who starts** (Should)
InkFour shall let the reader choose Player 1, Player 2 or by chance as the first side, apart from the counters each has.
Acceptance: cream can start; with a fixed seed "by chance" gives the same side in the test every time.

**FR-057 A game that cannot be started** (Must; the failure path of FR-055)
If the choices do not go together, then InkFour shall say which one stands in the way and show no Start.
Acceptance: the computer on both sides, one player on both sides, a rated game with a guest and a rated game against the computer
each show their reason.

**FR-058 Again** (Should)
When a finished game's reader taps Rematch, InkFour shall start a game with the same choices and the other side first.
Acceptance: two rematches give the first game's order again.

### 3.5 Phase 1: the computer

**FR-060 What is asked of an opponent** (Must)
The application shall ask an opponent through one interface: a position, a level, a budget and a way to cancel; the answer is a
legal move with what is known of it (proven, bound, estimate or unknown).
Acceptance: a hand-written stand-in and the solver both pass the same set of tests.

**FR-061 Always a legal move** (Must)
When the computer is to move, InkFour shall play one of the columns the rules call legal.
Acceptance: in 10,000 games of each level against chance moves, the rules refuse none.

**FR-062 Budget used up** (Must; the failure path of FR-061)
If a search ends without a settled answer, then the solver shall return the best move of the last depth it finished; with none
finished, the legal column nearest the middle.
Acceptance: a budget of 0 positions on an empty 7 x 6 gives column 4.

**FR-063 Four levels** (Must)
InkFour shall offer four levels:

| Level | Takes a line it can complete | Blocks a line of the other side | Then |
|---|---|---|---|
| Beginner | always | in 1 of 2 cases, by the game's seed | a chance column, the middle ones more often |
| Intermediate | always | always | the best of a search 4 moves deep |
| Advanced | always | always | the best of a search deepened until B-2 |
| Expert | always | always | an exact search first, else deepened until B-3 |

Acceptance: with `223344` every level plays column 1 or 5. With `21314` Intermediate, Advanced and Expert play column 5.

**FR-064 Each level stronger than the one below** (Should)
Each level shall score at least 60% against the level below it over 200 games, the start changing sides, a draw being half.
Acceptance: a command plays them on a computer with budgets counted in positions, taken from the speed measured on the tablet,
so that it repeats. Measured: Intermediate scored 100% against Beginner, Advanced 95% against Intermediate, Expert 66% against
Advanced.

**FR-065 Strength said honestly** (Must)
InkFour shall say beside the levels that their strength is approximate, with no level called perfect or unbeatable.
Acceptance: a test over the words of the page.

**FR-066 The computer is thinking** (Should)
While a search for a move runs, InkFour shall show "The computer is thinking" with a button Move now.
Acceptance: Move now gives a legal move; the words change no more than once in 5 s.

**FR-067 Answer that comes too late** (Must; the failure path of FR-066)
If an answer belongs to another game, an earlier position or a cancelled search, then InkFour shall drop it.
Acceptance: with the answer held back until after a taking back, the board stays as taken back.

**FR-068 Search that fails** (Must; the failure path of FR-060)
If a search ends in a fault, then InkFour shall say so on the page, offer Try again and log the reason.
Acceptance: a stand-in that fails leaves the game open with the computer to move.

**FR-069 Same game again** (Could)
InkFour shall keep with a game the seed and the solver's version its computer moves came from.
Acceptance: a test plays a Beginner game twice from its seed; the move texts are equal.

**FR-070 Exact search** (Must)
When a search is complete, the solver shall return won, drawn or lost for the side to move with the number of the move the
game ends on under best play: the sooner win, the later loss.
Acceptance:

| Size | Position | To move | Proven result |
|---|---|---|---|
| 7 x 6 | `4455` | first | won with move 7, by column 3 or 6 |
| 7 x 6 | `44553` | second | lost with move 7 |
| 7 x 6 | `44455554221` | second | lost with move 13 |
| 7 x 6 | `223344` | first | won with move 7, by column 1 or 5; columns 2, 3, 4, 6 and 7 win with move 9 |
| 4 x 4 | empty | first | drawn |

**FR-071 Solver held to plain search** (Must)
The solver shall give the value a plain search with no pruning gives.
Acceptance: equal over every position of 4 x 4 and of 5 x 3 (161,029 and 158,911, both empty boards drawn), mirror images
included; the mirror's best move is mapped back to its own side.

**FR-072 Known values reached** (Should)
The solver shall give the published value of every size of FR-029.
Acceptance: a run by hand on a computer: 5 x 4 and 6 x 5 come out drawn, as published, within a minute.
7 x 6 and 8 x 7 are not settled in nine minutes either.

### 3.6 Phase 1: taking back and trying

**FR-075 Taking back against the computer** (Must)
While a game against the computer is casual, when the player taps Take back, InkFour shall restore the position before that
player's last move.
Acceptance: after `4454` with the player first, the board shows `44` with the player to move; board, clocks and result equal
those saved at that point.

**FR-076 Taking back between people** (Must)
While a casual game between two people is on, when a player asks to take back, InkFour shall show the other player which moves
would go and wait for Agree or Decline.
Acceptance: the clocks stand while it waits; Agree restores the saved position and clocks. The page says that the tablet
cannot tell who tapped.

**FR-077 Taking back declined** (Must; the failure path of FR-076)
If the other player taps Decline, then InkFour shall go on from the position that was showing.
Acceptance: the move text is unchanged; the clock of the side to move goes on from where it stood.

**FR-078 Trying a move** (Should)
When a player taps Try a move in a casual game, InkFour shall open a branch in which both sides may be moved and the game
itself stays as it is.
Acceptance: five moves tried and then dropped leave the saved game equal byte for byte; the page has a frame of its own and
the word Trying.

**FR-079 Playing the move that was tried** (Should)
When the player taps Play this move, InkFour shall play the first move of the branch alone in the live game.
Acceptance: a branch 3, 4, 5 plays column 3; the computer then searches afresh.

**FR-080 Branch out of date** (Should; the failure path of FR-079)
If the live game is no longer at the position the branch began from, then InkFour shall play nothing and say why.
Acceptance: a clock that ran out meanwhile shows the words.

**FR-081 No help in a rated game** (Should)
While a game is rated, InkFour shall show neither Take back nor Try a move.
Acceptance: "Make this game casual" is in the game's menu, asks once and cannot be undone; both are shown afterwards.

### 3.7 Phase 1: clocks

**FR-085 Kinds of clock** (Should)
InkFour shall offer through the shared clocks: none, a limit for each move, a total for each player, a total with an
increment and a total with Bronstein delay.
Acceptance: 5:00 with an increment of 5 s reads 4:57 after a move of 8 s. 5:00 with a delay of 10 s reads 5:00 after a move of
5 s and 4:55 after one of 15 s.

**FR-086 When the clock changes hands** (Should)
When a drop is accepted, InkFour shall stop the clock of the side that moved and start the other; a ghost counter changes
nothing.
Acceptance: a test with a clock of its own shows a ghost for 20 s; those 20 s are the mover's.

**FR-087 Time runs out** (Should)
When a side's time reaches zero before its drop is accepted, InkFour shall end the game as a win for the other side.
Acceptance: a drop at 0.0 s is refused; one at 0.1 s counts.

**FR-088 Shown at the pace of the panel** (Should)
While a clock runs, InkFour shall redraw it alone, at most once in 10 s above one minute and at most once in 5 s below.
Acceptance: frames counted by the fake screen; the page says that the figure shown may be up to 10 s old. A total under
3 minutes shows on the new game page "The panel takes about half a second for each move".

**FR-089 Awake while a clock runs** (Should)
While a clock runs and the last touch was less than 5 minutes ago, InkFour shall hold the tablet awake.
Acceptance: the shared `Holds` count is 1 during a timed turn and 0 when paused, over or without a clock.

**FR-090 Nobody there** (Should; the failure path of FR-089)
If 5 minutes pass without a touch or the app finds that the tablet slept, then InkFour shall pause the game with the time last
saved.
Acceptance: a clock saved at 3:20 before a killed start opens at 3:20, paused, with words that say why.

### 3.8 Phase 1: players, results and ratings

**FR-095 Players** (Must)
InkFour shall use the shared players, each with a local name that can be changed and results that stay with the player.
Acceptance: a renamed player keeps every result; two guests leave no player behind.

**FR-096 A finished game stays** (Must)
When a game ends, InkFour shall save it once as finished, with its result, reason, size, starter, counters, clock and moves;
nothing changes it afterwards but its name, its notes and its marks.
Acceptance: the app killed at any point of saving the result leaves exactly one game and one result.

**FR-097 A game given up** (Should; the failure path of FR-096)
If the reader deletes an unfinished game after being asked, then InkFour shall keep no result of it.
Acceptance: neither player's figures change.

**FR-098 Figures of a player** (Should)
InkFour shall show for a player the games, wins, draws and losses, apart for first side and second side, for each size and
for each level of the computer.
Acceptance: the page says that on 7 x 6 the first side has the advantage.

**FR-099 Local rating** (Should)
When a rated game between two named players ends, InkFour shall change both ratings once by 32 times the difference between
score and expected score, from 1200 at the start, rounded to whole points.
Acceptance: 1200 beats 1200: 1216 and 1184. 1200 beats 1400: 1224 and 1376. A rating is worked out from the finished games each
time it is shown, so no restart can count a game twice. The three constants are named ones.

**FR-100 What counts** (Should)
InkFour shall count no rating for a game with a guest or the computer, a game made casual, a game brought in or a game given up.
Acceptance: one test for each.

**FR-101 A rating for each kind of game** (Should)
InkFour shall keep ratings apart by size, by variant and by timed or not.
Acceptance: a win on 7 x 6 leaves the rating on 8 x 7 as it was.

**FR-102 The rating says what it is** (Should)
InkFour shall write under a player's rating "Worked out on this tablet from its own games", with how many games it rests on.
Acceptance: inspection of the golden images.

**FR-103 A match of two games** (Should)
Where a rated match is chosen, InkFour shall play two games with each player first once and count both results.
Acceptance: the second game's first side is the other player whatever the first result.

**FR-104 The games** (Must)
InkFour shall list saved games, the latest first, to be narrowed by player, size, result and finished or not; a tap opens one.
Acceptance: 500 stored games are listed page by page; the page of a list shows within 2 s (NFR-SPEED-001).

**FR-105 Playing a game through** (Should)
InkFour shall step through a finished game with arrows to the start, back, on and to the end.
Acceptance: `2131475` at its end shows the winning line; one step back shows none.

**FR-106 No games found** (Should; the failure path of FR-104)
If no game fits the choices, then InkFour shall say so and name the choices.
Acceptance: "No drawn games on 8 x 7".

### 3.9 Phase 1: looks and how to play

**FR-110 Three looks** (Must)
InkFour shall offer three looks, each for every size:

| Look | Frame and slots | First counter | Second counter |
|---|---|---|---|
| Walnut | walnut with a brass inlay, dark slots | teal ceramic with a ring cut into it | cream wood with a dot cut into it |
| Plain | white, slots outlined in black | cyan 00ffff with a ring | purple 8000ff with a bar |
| High contrast | white, slots filled with mid grey 808080 | solid black | white with a thick black edge and a dot |

Acceptance: T-6 for each; the choice is kept over a restart.

**FR-111 Told apart without colour** (Must)
In every look the two counters and the empty slot shall differ from each other by at least 50 of 255 in grey value over the
middle half of the cell, as drawn.
Acceptance: a test measures all three pairs in every look, with the symbols left out.
Rationale: the icon's empty holes are see-through; on a white page they would come close to cream. The slots are therefore
drawn dark in the walnut look.

**FR-112 One drawing for all sizes** (Should)
InkFour shall draw every size of a look from the same measures of a cell and the same two pictures of its counters, scaled once
for each size and kept.
Acceptance: a test draws each size of FR-029 in each look.

**FR-113 A look that cannot be drawn** (Must; the failure path of FR-110)
If a picture of a look is missing or damaged, then InkFour shall draw the high contrast look, which needs no picture.
Acceptance: with the walnut's file taken away the game goes on; the log names the file.

**FR-114 How to play** (Must)
InkFour shall explain the game on at most four pages: dropping, the four directions of a line, a draw, taking turns to start.
Acceptance: each page shows a board from this document's positions; a test plays each one.

**FR-115 Original looks** (Must)
InkFour shall name for each picture of a look its maker, its source, its licence and its checksum in SOURCES.md.
Acceptance: a test finds each file there with its checksum.

**FR-116 A board of one's own** (Could, not built)
InkFour shall let the reader choose the counters of each side apart from the frame, among pairs that meet FR-111.
Acceptance: pairs that do not are not shown.

### 3.10 Phase 2: analysis

**FR-120 A place apart** (Must, phase 2)
When the reader taps Analyse on a finished game, a casual game or a position set up by hand, InkFour shall open a study that is
a copy of it.
Acceptance: after any work in the study the game is equal byte for byte.

**FR-121 Every column with its result** (Must, phase 2)
InkFour shall show above each column that is not full what is known of a drop there, for the side to move:

| State | Shown in the column's box | In the key |
|---|---|---|
| Proven win, draw, loss | filled box, W, D or L above the number of the last move | "Proven" |
| Bound | half filled box, "at least D" as D+ or "at most D" as D- | "Proven to be no worse" or "no better" |
| Estimate | outlined box, a signed whole number | "Estimate, search stopped at depth 14" |
| Unknown | outlined box, a question mark | "Not settled" |

Acceptance: `223344` shows W 7 over columns 1 and 5 and W 9 over the other five. The letter is 40 px, the figure at least
34 px; both fit the narrowest box, 100 px wide.

**FR-122 Proof and estimate never mixed** (Must, phase 2)
InkFour shall write "proven" only of a result whose search was complete, with no percentage and no chance of winning anywhere.
Acceptance: a stand-in that stops early never leads to the word; a test over every string finds no percent sign in analysis.

**FR-123 Running out of time is no draw** (Must, phase 2; the failure path of FR-121)
If a budget ends before a column is settled, then InkFour shall keep its bound, its estimate or the question mark.
Acceptance: an empty 7 x 6 with a budget of 1000 positions shows no D.

**FR-124 Quick, deep, stop** (Must, phase 2)
InkFour shall offer a quick look within B-6, a deep look within B-7 and Stop, with depth, positions searched and time taken
under the board, redrawn at most once in 5 s.
Acceptance: Stop keeps what was found; the next deep look starts from it.

**FR-125 The line of best play** (Should, phase 2)
InkFour shall show the moves that follow from a chosen column as numbers on the board, called "one best line" where proven and
"expected" where not.
Acceptance: every line is replayed by the rules; for `4455` with column 3 it ends with move 7.

**FR-126 All the best moves** (Must, phase 2)
Where several columns share the best proven result, InkFour shall mark every one of them.
Acceptance: `4455` marks columns 3 and 6.

**FR-127 Threats on the board** (Should, phase 2)
When the reader chooses Threats, InkFour shall mark each threat of both sides, playable ones apart from those with no counter
under them yet.
Acceptance: `3112273` marks d2 for the first side as not playable and names a2, b2, c2 as its counters. After `31122734` it is
playable and the first side wins with move 9.

**FR-128 Must be answered** (Should, phase 2)
When the reader chooses Forced replies, InkFour shall mark the only column that does not lose at once.
Acceptance: `21314` marks column 5; `22334` marks none and says "Two threats: a1 and e1".

**FR-129 Odd and even** (Should, phase 2)
When the reader chooses Odd and even rows, InkFour shall mark which threats lie on odd and which on even rows and say whom each
helps when all other columns are full, with the word "usually".
Acceptance: the text agrees with RULES.md, M-7; it gives no verdict on the game.

**FR-130 One layer at a time** (Should, phase 2)
InkFour shall show one layer of marks at a time, with its key.
Acceptance: choosing Threats takes the numbers of a line away.

**FR-131 Branches** (Must, phase 2)
InkFour shall keep the branches of a study, let the reader name one, delete one and put one first.
Acceptance: a study of 200 moves in 20 branches opens as it was left.

**FR-132 Awake while it searches** (Must, phase 2)
While an analysis or a review runs, InkFour shall hold the tablet awake and let go when it ends or is stopped.
Acceptance: the shared `Holds` count is 0 one second after Stop.

**FR-133 Openings worked out beforehand** (Should, phase 2; waits on Q-4)
Where a 7 x 6 position has at most 8 counters, InkFour shall answer with a proven result out of a table that its own solver made
on a computer, with the solver's version and a checksum.
Acceptance: the table holds 184,275 positions after move 8 or their mirror halves; 1000 of them picked by chance are solved
again and agree. A table that fails its checksum is not used, which the page says.

**FR-134 Results kept** (Could, phase 2)
InkFour shall keep proven results under size, variant, position and the solver's version.
Acceptance: a new version of the solver uses none of the old ones.

### 3.11 Phase 2: review, positions, files, looks

**FR-140 Review of a game** (Must, phase 2)
When the reader taps Review, InkFour shall look at every position of a finished game within B-8 each, from the last to the
first, with progress, Pause and Stop.
Acceptance: a review stopped at position 20 of 30 goes on from there after a restart.
Rationale: late positions are settled soonest, so a proof reaches back as far as it can.

**FR-141 Words for a move** (Must, phase 2)
InkFour shall call a move "threw away the win", "threw away the draw" or "kept the result" only where both the position before
and the position after are proven; elsewhere it writes "not settled".
Acceptance: `223344` then column 3 reads "kept the win, later by 2 moves". `21314` then column 7 reads "loses with move 7;
column 5 was the only reply that did not lose at once"; whether the game was lost before it reads "not settled" unless proven.

**FR-142 The course of the game** (Should, phase 2)
InkFour shall draw the course of a game as three rows, won, drawn and lost for the first side, with a gap where nothing is
proven; estimates go on a strip of their own.
Acceptance: a tap on a move opens its position; no line joins points across a gap.

**FR-143 Review that cannot finish** (Must, phase 2; the failure path of FR-140)
If a position cannot be settled within B-8, then InkFour shall mark it "not settled" and go on.
Acceptance: the result page says how many of the positions are proven.

**FR-144 Position by hand** (Must, phase 2)
InkFour shall let the reader set a position by dropping counters of either side, taking the top one out and choosing who moves.
Acceptance: no counter can be set above an empty cell.

**FR-145 Position that cannot be** (Must, phase 2; the failure path of FR-144)
If a position has wrong numbers of counters or a line already complete, then InkFour shall say which and offer no search.
Acceptance: three counters of one side with one of the other shows the words and no Quick look.

**FR-152 Position that no game leads to** (Should, phase 2)
If the numbers are right but no order of moves leads to the position, then InkFour shall say "cannot arise in play" beside the
search it still offers.
Acceptance: d1 of the second side with d2 of the first, alone on the board, shows the words.

**FR-146 A game out** (Must, phase 2)
When the reader taps Copy out, InkFour shall write the game to its folder for copies as versioned JSON with size, variant,
starter, players' names, moves, clocks, result, notes in words and studies.
Acceptance: written, read and written again, the file is the same byte for byte. The page says that names are in it.

**FR-147 A game in** (Must, phase 2)
When the reader picks a file from that folder, InkFour shall replay it by the rules and add it as a game brought in.
Acceptance: `2131475` comes in with the result the rules give, whatever result the file claims.

**FR-148 File that is refused** (Must, phase 2; the failure path of FR-147)
If a file is over 1 MB, not whole, of a newer version, with an unknown field, more than 10,000 study moves or a move that is not
legal, then InkFour shall refuse all of it, say where the fault is and keep what it had.
Acceptance: one test file for each reason; a game with moves after its win is refused with the move's number.

**FR-149 Moves as text** (Should, phase 2)
InkFour shall write and read a game on up to 9 columns as move text.
Acceptance: `2131475` both ways; the page calls it "InkFour's own short form".

**FR-150 Figures as a table** (Could, phase 2)
InkFour shall write a player's figures as a CSV file.
Acceptance: its sums equal those of FR-098.

**FR-151 Further looks** (Should, phase 2)
InkFour shall add looks in other woods, stone, metal, glass and a dark ground, each held to FR-111.
Acceptance: at least four more; T-6 for each.

### 3.12 Phase 3: sizes and variants

**FR-160 Any size from 4 to 12** (Must, phase 3)
InkFour shall offer 9 x 8 and any board of 4 to 12 columns by 4 to 12 rows.
Acceptance: 12 x 12 has 378 windows and a pitch of 105 px in portrait and 100 px in landscape.

**FR-161 Size that cannot be** (Must, phase 3; the failure path of FR-160)
If a file names a size outside these limits, then InkFour shall refuse it with the limits.
Acceptance: 3 x 6 and 13 x 6 are refused.

**FR-162 What the solver can do there** (Must, phase 3)
Where the columns times one more than the rows is over 64, InkFour shall use a board of more words; the page of the size says
whether exact results are to be had.
Acceptance: 9 x 8 (81 bits) passes the comparison of FR-032. Beside 9 x 8 stands "not known who wins with best play".

**FR-163 The reversed game** (Should, phase 3)
Where the reversed game is chosen, the rules shall end the game as a loss for the side that completes a line.
Acceptance: `2131475` is a win for the second side. The value of 4 x 4 is a win for the second side, of 5 x 3 for the first.

**FR-164 The round board** (Should, phase 3)
Where the round board is chosen, the rules shall let rows and diagonals run on from the last column to the first, over four
different cells; it has at least 5 columns.
Acceptance: `6611227` is a win for the first side with f1 g1 a1 b1. A round 7 x 6 has 105 windows. The page repeats column 1
in outline beyond the last one and the last one before the first.

**FR-165 Free placing** (Should, phase 3)
Where free placing is chosen, the rules shall let a side fill any empty cell.
Acceptance: d4 is legal as move 1. A tap on a cell is that cell; at 12 x 12 a cell is 100 px or more.

**FR-166 Taking out** (Should, phase 3; waits on Q-1)
Where taking out is chosen, the rules shall let a side, in place of a drop, take its own counter from the bottom of a column,
the counters above it falling one row.
Acceptance, `-2` being the taking out from column 2:

| Moves | Result |
|---|---|
| 5 4 5 2 4 3 6 6 6 2 3 4 -6 | first side wins with c2 d2 e2 f2 |
| 2 5 5 2 3 5 4 -5 | second side moves, first side wins with b1 c1 d1 e1 |
| 4 4 5 2 2 2 3 5 2 3 1 -2 | both have a line; the second side moved and wins |
| 1 2 -1 -2 1 2 -1 -2 | a draw: the empty board stands for the third time |
| a tap on taking out where the bottom counter is the other side's | refused |

**FR-167 Taking out has its own buttons** (Should, phase 3)
Where taking out is chosen, InkFour shall show under each column whose bottom counter is the mover's a button "Out" in the 100 px
strip, apart from the drop above the board.
Acceptance: with "Show the counter first" on, the ghost shows the column as it would be; no strip is under 100 x 100 px.

**FR-168 A full board goes on** (Should, phase 3)
While taking out is played, the rules shall not end the game because the board is full.
Acceptance: in 100,000 chance games the side to move always has a legal move until the game is over.
Rationale: with no drop and nothing to take out, the whole bottom row would be the other side's. That is a line on every board
of 4 columns or more, so the game would have ended before.

**FR-169 No proof claimed where there is none** (Must, phase 3)
While taking out is played, InkFour shall show estimates only and say that no solution of this variant is known to it.
Acceptance: the word "proven" appears only for a line completed within the search's own depth.

**FR-170 The computer against itself** (Could, phase 3)
Where both sides are the computer, InkFour shall make one move for each tap on Next.
Acceptance: with no tap no search runs.

### 3.13 Phase 3: puzzles, lessons, reference

**FR-175 Puzzles** (Must, phase 3)
InkFour shall offer at least 60 puzzles of six kinds: win now, defend now, win in two of your moves, win in three, the only move
that holds, what is this threat worth.
Acceptance: each has its move text, size, side, aim, every right answer and the solver's version.

**FR-176 Every puzzle proved** (Must, phase 3)
The command that builds the puzzles shall refuse one whose aim, whose every right answer or whose "only" is not proven.
Acceptance: `4455` "win in two" with column 3 alone as the answer is refused, since column 6 wins as well.

**FR-177 Another right answer** (Must, phase 3; the failure path of FR-175)
If the reader's move is not one of the answers, then InkFour shall show the reply that defeats it.
Acceptance: `21314` with column 6 shows the other side on column 5.

**FR-178 Puzzles out of one's own games** (Should, phase 3)
When the reader taps Keep as a puzzle on a move a review proved wrong, InkFour shall add its position to the reader's own puzzles.
Acceptance: a move "not settled" offers no such button.

**FR-179 Coming back to a puzzle** (Should, phase 3)
InkFour shall show an unsolved puzzle again after 1, 3, 7 and 21 days, with how often it was solved.
Acceptance: with the test's own clock it is due on those days; these figures never touch a rating.

**FR-180 Hint and answer** (Should, phase 3)
InkFour shall offer a hint that names the kind of threat, then the answer.
Acceptance: a puzzle solved after the answer does not count as solved.

**FR-181 Lessons** (Must, phase 3)
InkFour shall teach in short lessons with a board to tap: lines, defending, two threats at once, a threat with nothing under it,
odd and even rows, the middle column.
Acceptance: every board shown is replayed by the rules; every claim about a result is proven by the solver.

**FR-182 Reference** (Should, phase 3)
InkFour shall tell in its own sourced words who solved the game and how, what weakly and strongly solved mean and what is known
of other sizes and variants.
Acceptance: each statement names a line of RULES.md; no title or address with a trade name is shown.

**FR-183 Studies by name** (Could, phase 3)
InkFour shall let the reader gather studies under names, mark them and find them by letters.
Acceptance: "fork" lists a study named "Early fork".

### 3.14 Phase 3: the laboratory

**FR-190 Which experiments** (Must, phase 3)
InkFour shall offer seven experiments: a game tree, cutting the tree, order and memory, the board as bits, sizes, counting
positions, first move.
Acceptance: each has Reset; none can set the length of a line; each says Worked out, Published or Measured on this tablet.

**FR-191 A game tree** (Must, phase 3)
InkFour shall draw a tree of at most 40 nodes from an end position and carry won, drawn and lost up one level for each tap.
Acceptance: the value at the root equals the solver's.

**FR-192 Cutting the tree** (Must, phase 3)
InkFour shall search one position to one depth in one order of columns with and without cutting and show both counts.
Acceptance: both give the same value; the counts are those of the run and repeat.

**FR-193 Order and memory** (Should, phase 3)
InkFour shall show the counts for middle first against left to right, with and without the table and with and without mirror
images.
Acceptance: the value is the same in all eight runs.

**FR-194 The board as bits** (Must, phase 3)
InkFour shall show each cell's bit, the spare row on top and the shifts of 1, 6, 7 and 8 that find a line on 7 x 6.
Acceptance: a1 is bit 0, a6 bit 5, the spare cell bit 6, b1 bit 7, g6 bit 47. With the spare row taken away in the drawing,
`161676251521121` shows a line that is not one.

**FR-195 Sizes** (Should, phase 3)
InkFour shall show for a size its cells, its windows by direction and what is published of its value.
Acceptance: 7 x 6 has 42 cells and 24 + 21 + 24 = 69 windows; the page says that a window is neither a win nor a position.

**FR-196 Counting positions** (Should, phase 3)
When the reader starts the count, InkFour shall count the positions that can be reached after each move within B-9 and show the
published totals beside them.
Acceptance: 4 x 4 gives 161,029 where it ends within B-9; 7 x 6 gives 1, 7, 49, 238, 1120 for moves 0 to 4. The page tells
these from the 3^42 ways of colouring 42 cells.

**FR-197 A count cut short** (Should, phase 3; the failure path of FR-196)
If B-9 ends first, then InkFour shall show the moves counted in full and write "stopped" for the rest.
Acceptance: no total is shown for a count that did not end.

**FR-198 The first move** (Must, phase 3)
InkFour shall show the published value of each first move on 7 x 6 and say that the result holds for that size alone.
Acceptance: loss, loss, draw, win, draw, loss, loss, with Allen as the source and Allis for "only the middle column wins".

### 3.15 Non-functional requirements

| ID | Phase | Priority | Requirement | Measured by |
|---|---|---|---|---|
| NFR-SPEED-001 | 1 | Must | From a tap to the frame handed to AppLoad takes at most 2 s on every page, searches aside; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-SPEED-002 | 1 | Should | After a drop on the game page that time is at most 0.5 s | T-5 |
| NFR-SPEED-003 | 1 | Must | The computer's move is on its way to the panel within its budget and 1 s more | `tests/speed` on the tablet |
| NFR-START-001 | 1 | Should | A page shows within 5 s of launch | Stopwatch on the tablet |
| NFR-CANCEL-001 | 1 | Must | A cancelled search ends within 0.2 s and leaves no goroutine behind; the first search of a run may take 0.5 s, since its 64 MB are set aside then. A tap waits for neither | `tests/speed` on the tablet; the loop's tests |
| NFR-MEMORY-001 | 1 | Must | The app uses at most 300 MB with the largest board and B-4 in use | T-3, resident memory |
| NFR-AWAKE-001 | 1 | Must | The tablet is held awake only while a search or a game clock runs, for at most 30 s after it ends | The shared `awake` tests; `Holds` |
| NFR-HEAT-001 | 2 | Should | A deep look's use of the battery is measured and written into the documents before release | T-8 |
| NFR-TOUCH-001 | 1 | Must | Every target is at least 90 x 90 px | A test over every page, size and layout |
| NFR-LEGIBLE-001 | 1 | Must | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | The one size table of the shared pages |
| NFR-COLOUR-001 | 1 | Must | Every mark drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff, 8000ff, black, white or a grey; pictures of boards and counters keep their own | A test over the theme |
| NFR-COLOUR-002 | 1 | Must | Nothing is told by colour alone | Greyscale review of the golden images; FR-111 |
| NFR-DATA-001 | 1 | Must | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-DATA-002 | 1 | Should | A file of an older version opens in a newer one | A stored file of each release, opened by a test |
| NFR-NET-001 | 1 | Must | InkFour makes no network request | A structural test: no package that opens a connection |
| NFR-LOG-001 | 1 | Must | Failures go to a log under `/home`, capped as the other apps' is, without players' names | The shared runtime's test; a test of the lines |
| NFR-PROOF-001 | 1 | Must | No text claims a proof but FR-070's kind | A test: the word "proven" has one source in the code |

Not claimed: that any level always wins; that exact results come at once on this tablet; that a rating means anything beyond it;
that agreeing to a taking back proves who tapped; that saved games are encrypted by the app.

### 3.16 External interfaces

- AppLoad's qtfb protocol and the marker's device through the shared module.
- Files a reader copies out or in (FR-146, FR-147). There are no others.

### 3.17 Data requirements

- **Game:** a stable identifier, format version, size, variant with its version, starter, players, counters, clock, every move with
  the clock after it, result with its reason, casual or rated, the computer's level, seed and solver version.
- **Position:** worked out from the moves, never saved as the truth.
- **Player:** a number never given again and a name, written by hand or typed. A rating is worked out from the games, never saved.
- **Study:** the game or position it began from, a tree of moves, names, notes, results each with their state and budget.
- **Look:** its pictures, each named in SOURCES.md.
- **Puzzle:** as FR-175.
- **Kept on the tablet:** all of it stays and no update removes it. The reader may delete an unfinished game.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Its looks are drawn for it. Results of others are facts with their source; the words are the app's
own. The paper on the reversed game is CC BY-NC-SA 4.0 and Allen's article is all rights reserved, so no sentence, table or figure
of either is copied. The code of the course on writing a solver is not copied. InkFour is not connected with any maker of the game.

### 4.2 Localisation

English only, in British spelling. The game is "four in a row"; a piece is a "counter".

### 4.3 Risk

FMEA is disproportionate. The main risk is an estimate shown as a proof: FR-071, FR-122 and NFR-PROOF-001 answer it. The next is a
solver too weak or too slow on this processor: T-1 comes before the levels are fixed and FR-133 takes the hardest part off the
tablet. The next is a wrong tap that costs a game: FR-042 answers that.

## Appendix A: where each part of the plan went

| Plan | Here | Phase and why |
|---|---|---|
| 1 Always four | C-3, FR-030, FR-161, FR-190 | 1 |
| 1 Offline, no accounts | NFR-NET-001, section 1.3 | 1 |
| 1 Own identity, supplied icon | C-10, FR-011, FR-115 | 1 |
| 2 Home | FR-001 | 1. No Settings tile: each choice stands on the page it is about |
| 2 New game in five steps | FR-055 to FR-058 | 1. One page rather than five: each page costs half a second to draw |
| 2 Computer against computer | FR-170 | 3, one move for a tap |
| 2 Presets 5 x 4 to 8 x 7 | FR-029 | 1 |
| 2 Preset 9 x 8, own sizes 4 to 12 | FR-160 to FR-162 | 3: they need a board of more than one word; nothing is published on who wins at 9 x 8 |
| 3 Classic gravity | FR-020 to FR-032 | 1 |
| 3 No gravity, reversed, taking out, round board | FR-163 to FR-169 | 3, as the plan's own milestone 6 |
| 3 No variants together | Section 1.3 | Won't this time |
| 3 Domain architecture | C-5, FR-032, section 3.17 | 1 |
| 4 Core algorithm | FR-060 to FR-072 | 1 |
| 4 Opening knowledge by own solver | FR-133 | 2: it serves analysis first; waits on Q-4 |
| 4 Difficulty | FR-063 to FR-065 | 1. No perfect mode is named |
| 4 Budgets, tags, cancelling | Section 2.6, FR-067, NFR-CANCEL-001 | 1 |
| 5 Local play and input | FR-040 to FR-050 | 1 |
| 5 Turned board | FR-047 | 1 |
| 5 States of a game | FR-042, FR-050, FR-066, FR-076, section 3.17 | 1 |
| 6 Taking back, trying a move | FR-075 to FR-081 | 1 |
| 6 The computer's replies and evaluations inside a branch | FR-120, FR-121 | 2: in 1.0.0 a branch has moves alone, since evaluation is analysis |
| 7 Clocks | FR-085 to FR-090 | 1. "Custom" is any figure of the four kinds |
| 8 Equipment | FR-110 to FR-116, FR-151 | Three looks in 1, more in 2 |
| 9 Analysis workspace | FR-120 to FR-134 | 2 |
| 9 Stylus arrows on the board | FR-012 | 1, as notes by hand; arrows on the board itself are not offered, since the pen would also be a tap on a column |
| 9 Centre and blocked window overlays | FR-129, FR-181 | Told in the lessons; a colour map would look like a verdict |
| 10 Review | FR-140 to FR-143 | 2 |
| 10 Mistakes as exercises | FR-178 | 3, with the puzzles |
| 10 Figures of reviewed moves | FR-143 | 2, for each game; sums over a player's games are left out, since most early positions may stay unsettled |
| 11 Laboratory | FR-190 to FR-198 | 3 |
| 11 Speed compared across sizes and variants | Section 2.6, T-1 and T-7 | A measurement for the documents, not a page |
| 12 Puzzles, study, reference | FR-175 to FR-183 | 3; how to play (FR-114) comes in 1 |
| 13 Players, ratings, library | FR-095 to FR-106 | 1 |
| 13 Streaks, tags | FR-098, FR-183 | Streaks are left out: they count luck in who starts; tags are names of studies |
| 13 Import, export | FR-146 to FR-150 | 2 |
| 14 Architecture | C-4 to C-7 | The house layers in place of the plan's folders, as the plan allows |
| 15 E-ink, accessibility | FR-040, FR-046, FR-088, FR-111, NFR-TOUCH-001 to NFR-COLOUR-002 | 1 |
| 15 Installer, site | Not a requirement of the app | Done with every release, as for the other apps |
| 16 Milestones | Section 1.3 | Three releases |
| 17 Acceptance tests | The acceptance line of each requirement, Appendix C | |
| 18 Sources | RULES.md | |

## Appendix B: open questions

| ID | Question | Recommendation | Who | By |
|---|---|---|---|---|
| Q-1 | Are the house rules for taking out right: a line for both sides wins for the side that moved, a line for the other side alone wins for the other side, a third repetition is a draw? | Yes: every page that speaks of a case agrees | The user | Before phase 3 is drawn |
| Q-4 | May the maintainer's computer work out the openings with the app's own solver, for some hours, once? A published run took 5 h 11 min on 16 cores | Yes, for 1.1.0 | The user | Before phase 2 is built |
| Q-6 | How does a file get into and out of the folder for copies? | One way for all five games | The lead | Before phase 2 is drawn |
| Q-7 | Does holding the tablet awake through a timed game cost too much battery? | Measure one timed game of 30 min beside T-8 | The lead, on the tablet | Before 1.1.0 |

## Appendix C: traceability

The packages are under `internal/`. Phases 2 and 3 have no tests yet: those names are of tests to be written.

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001, FR-008 | `application`: `TestWhatANewInstallOffers`, `TestTheFrontPageGoesOn`, `TestDropsThatDoNotHappen` |
| FR-002, FR-005 | `infrastructure/kept`: `TestEndedAfterEveryAction`; `application`: `TestWhatIsKept` |
| FR-006 | the shared `application/sitting`: `TestAMoveIsPaidForAndSaved`, `TestAGameThatCannotBeKeptDoesNotStart` |
| FR-007 | `infrastructure/kept`: `TestADamagedFile` |
| FR-003, FR-004 | the shared `ui/gameloop`: `TestThePageTurnedToTheMover`, `TestTheMenu`, `TestAboutAndTheEndOfTheRun` |
| FR-009 | `application`: `TestDropsThatDoNotHappen` |
| FR-010, FR-044, FR-045, FR-102 | `tests/fit`: `TestEveryPageFits`, by its golden images |
| FR-011 | `tests/structural`: `TestNoTradeName` |
| FR-012, FR-013 | the shared `ui/gameloop`: `TestNotesOnAGame`, `TestClosedFromTheNotes`; the shared `ui/writing` tests |
| FR-020 to FR-022 | `domain/four`: `TestDropsAndTheirRefusals`, `TestABoardIsNeverChanged` |
| FR-023 to FR-028 | `domain/four`: `TestWorkedGames` |
| FR-029, FR-031 | `domain/four`: `TestSizes`; `tests/fit`: `TestEveryPageFits` |
| FR-030 | `infrastructure/kept`: `TestADamagedFile`; `domain/four`: `TestWorkedGames` |
| FR-032 | `domain/four`: `TestTheTwoMakingsAgreeOnEveryPosition`, `TestTheTwoMakingsAgreeOnChanceGames`, `TestPositionsAfterEachMove` |
| FR-040, FR-041 | `tests/fit`: `TestTheWholeColumnAnswers` |
| FR-042, FR-043 | `application`: `TestLookingAndDropping` |
| FR-046 | the shared `ui/gameloop`: `TestAMoveShowsOnlyWhatChanged`, `TestWhereFramesDiffer` |
| FR-047 | `application`: `TestThePageTurnsToWhoeverMoves`; the shared `ui/gameloop`: `TestThePageTurnedToTheMover` |
| FR-048, FR-049 | `application`: `TestHowGamesEnd` |
| FR-050 | `application`: `TestClocks`; the shared `application/sitting`: `TestPausedAndOpenedAgain` |
| FR-055 to FR-058 | `application`: `TestWhatANewInstallOffers`, `TestChanceStarts`, `TestGamesThatCannotStart`, `TestMatchesAndGamesGivenUp` |
| FR-060, FR-067, FR-068 | `application`: `TestAnswersThatComeLateOrFail`, `TestAThoughtIsHaltedAndFaultsAreAnswered`; the shared `ui/gameloop`: `TestASearchThatFailed` |
| FR-061 | `domain/search`: `TestEveryMoveIsLegal` |
| FR-062 | `domain/search`: `TestABudgetUsedUp` |
| FR-063 | `domain/search`: `TestWhatEachLevelTakesAndHolds`, `TestNoLevelHasLessTimeThanTheOneBelow` |
| FR-064 | `application/versus`: `TestTheLadder`; `cmd/strength`, by hand |
| FR-065 | `application`: `TestNothingIsPromisedOfALevel` |
| FR-066 | the shared `ui/gameloop`: `TestTheComputerAnswers`, `TestASearchIsHalted` |
| FR-069 | `domain/search`: `TestTheSameGameAgain`; `application`: `TestTheSameGameAgain` |
| FR-070, FR-071 | `domain/search`: `TestKnownEnds`, `TestTheSearchIsHeldToTryingEverything`, `TestMirrors`, `TestATableTooSmall` |
| FR-072 | `application/versus`: `TestWhatIsKnownOfASize`; `cmd/strength -known`, by hand |
| FR-075 to FR-077, FR-081 | `application`: `TestTakingBack`; the shared `application/sitting`: `TestTakingBackAndGivingUp` |
| FR-078 to FR-080 | `application`: `TestTryingMoves`, `TestABranchThatIsOver` |
| FR-085 | the shared `domain/gameclock`: `TestWhatAMoveCosts`; `application`: `TestChoosingAClock` |
| FR-086, FR-087 | `application`: `TestClocks`, `TestTimeRunsOut` |
| FR-088 | the shared `ui/gameloop`: `TestThePaceOfAClock`; the shared `application/sitting`: `TestHowOftenAClockIsLookedAt` |
| FR-089, FR-090 | the shared `ui/gameloop`: `TestThePaceOfAClock`; the shared `application/sitting`: `TestNobodyThere` |
| FR-095, FR-098 | `application`: `TestPlayersAndTheirFigures`, `TestNames`, `TestANameIsRubbedOut`; the shared `ui/gameloop`: `TestANameIsWritten`, `TestANameIsTyped` |
| FR-096, FR-097, FR-103 | `application`: `TestHowGamesEnd`, `TestMatchesAndGamesGivenUp` |
| FR-099 to FR-101 | the shared `domain/rating`, `domain/played` and `application/gamebook` tests; `application`: `TestPlayersAndTheirFigures` |
| FR-104 to FR-106 | `application`: `TestTheListOfGames` |
| FR-110 | `application`: `TestLooksAndLessons` |
| FR-111, FR-112 | `ui/look`: `TestToldApartWithoutColour` |
| FR-113 | `ui/look`: `TestAPictureThatIsMissing` |
| FR-114 | `application`: `TestLooksAndLessons` |
| FR-115 | `ui/look`: `TestEveryPictureHasItsMaker` |
| FR-120 to FR-126 | `application`: `TestAStudyLeavesTheGame`, `TestEveryColumn`, `TestProvenOnlyWhenComplete`, `TestStoppedIsNoDraw`, `TestStopAndGoOn`, `TestTheLineOfPlay`, `TestAllTheBest` |
| FR-127 to FR-130 | `domain/threats`: `TestPlayableOrNot`, `TestTheOnlyReply`, `TestOddAndEven`; `ui/app`: `TestOneLayer` |
| FR-131, FR-132, FR-134 | `application`: `TestBranches`, `TestResultsOfAnOldSolver`; `ui/app`: `TestAwakeWhileItSearches` |
| FR-133 | `infrastructure/openings`: `TestTheTable`; `cmd/openings` |
| FR-140 to FR-143 | `application`: `TestAReview`, `TestTheWordsForAMove`, `TestTheCourse`, `TestNotSettled` |
| FR-144, FR-145, FR-152 | `domain/four`: `TestAPositionByHand`, `TestWhatCannotArise` |
| FR-146 to FR-150 | `infrastructure/files`: `TestOutAndIn`, `TestTheRulesDecideTheResult`, `TestEveryRefusal`, `TestMovesAsText`, `TestTheTableOfFigures` |
| FR-160 to FR-162 | `domain/four`: `TestEverySize`; `domain/bits`: `TestMoreThanOneWord` |
| FR-163 to FR-169 | `domain/variants`: `TestReversed`, `TestRound`, `TestFree`, `TestTakingOut`, `TestAFullBoardGoesOn`; `ui/app`: `TestTheButtonsBelow`; `application`: `TestNoProofForTakingOut` |
| FR-170 | `application`: `TestTheComputerAgainstItself` |
| FR-175 to FR-180 | `cmd/packpuzzles`: `TestAPuzzleIsProved`; `application`: `TestAWrongAnswer`, `TestAPuzzleOfOnesOwn`, `TestWhenItComesBack`, `TestAHint` |
| FR-181 to FR-183 | `application`: `TestEveryLesson`, `TestEverySource`, `TestFindingAStudy` |
| FR-190 to FR-198 | `domain/laboratory`: `TestATree`, `TestCutting`, `TestOrderAndMemory`, `TestTheBits`, `TestSizes`, `TestCounting`, `TestACountCutShort`, `TestTheFirstMove`; `application`: `TestTheExperiments` |
| NFR-SPEED-001 to NFR-SPEED-003, NFR-CANCEL-001 | `tests/speed`, run on the tablet; `domain/search`: `TestABudgetUsedUp`; the shared `ui/gameloop`: `TestASearchIsHalted` |
| NFR-START-001, NFR-MEMORY-001 | by hand on the tablet |
| NFR-TOUCH-001 | `tests/fit`: `TestEveryPageFits`, `TestTheWholeColumnAnswers` |
| NFR-LEGIBLE-001 | the shared `ui/gamepage` holds the sizes |
| NFR-COLOUR-001, NFR-COLOUR-002 | `tests/structural`: `TestTheTreeKeepsEveryInvariant`; `ui/look`: `TestToldApartWithoutColour` |
| NFR-DATA-001 | the shared `infrastructure/atomic` tests |
| NFR-DATA-002 | `infrastructure/kept`: `TestFilesOfEveryRelease` |
| NFR-AWAKE-001 | the shared `infrastructure/awake` tests; the shared `ui/gameloop`: `TestThePaceOfAClock` |
| NFR-LOG-001 | the shared `infrastructure/runtime` tests; `infrastructure/kept`: `TestTheLogNamesNobody` |
| NFR-NET-001, NFR-PROOF-001 | `tests/structural`: `TestNoNetwork`, `TestOneSourceOfProven`, `TestTheGuardsBite` |
