# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md), the rules of the game with their sources in [RULES.md](RULES.md). The
approved screens are the golden images in `tests/fit/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, the shared `ui/theme`; pure hues, black, white and greys only. Boards and counters are pictures and keep their own | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | A line is four: one constant of the domain, which nothing can set. A saved game that names another field is refused | `TestWorkedGames` in `internal/domain/four`; `TestADamagedFile` in `internal/infrastructure/kept` |
| I-7 | The rules say what is legal and who has won; the search is never asked | `TestTheTwoMakingsAgreeOnEveryPosition` in `internal/domain/four`; `TestAnswersThatComeLateOrFail` in `internal/application` |
| I-8 | The search gives what trying everything gives | `TestTheSearchIsHeldToTryingEverything` in `internal/domain/search` |
| I-9 | What is proved is told apart from what is estimated: one place in the code may say "proven" | `TestOneSourceOfProven` in `tests/structural` |
| I-10 | An action is saved before it is shown; one that cannot be saved did not happen | `TestEndedAfterEveryAction` in `internal/infrastructure/kept`; the shared `application/sitting` tests |
| I-11 | An answer of the computer that belongs to a position no longer there is dropped | `TestAnswersThatComeLateOrFail`; the shared `ui/gameloop`: `TestASearchIsHalted` |
| I-12 | Ratings and results are worked out from the games kept, never stored beside them | the shared `application/gamebook` tests |
| I-13 | Every page draws as its golden image; no word is cut; every place that answers a tap is large enough and lies on no other | `tests/fit` |
| I-14 | The two sides differ without their colours and without their marks, by grey alone | `TestToldApartWithoutColour` in `internal/ui/look` |
| I-15 | InkFour opens no network connection | `TestNoNetwork` in `tests/structural`, over everything the binary is built from |
| I-16 | No trade name of the game is in the source, an asset or a document, save within an address in RULES.md | `TestNoTradeName` in `tests/structural` |
| I-17 | The log names no player | `TestTheLogNamesNobody` in `internal/infrastructure/kept` |

## 2. Layers

```
internal/domain/
  four                      the rules, made twice: a plain board of places (Board) and one of bits (Bits)
  search                    looking ahead: the four levels, what is proved and what is estimated, the table of
                            positions met before
internal/application        what the app does: the Desk, which answers a tap and gives each page as a view
  sample                    the desk over stores in memory, for the tests and the pictures
  versus                    the levels against each other; the empty board of each size solved
internal/infrastructure/
  kept                      where games, players, notes and state are kept
internal/ui/
  look                      the three looks: boards and counters at any size, in colour or as a ghost
  paint                     the board and the pages that are this game's own, in both layouts, on the shared pages
  shot                      one of each kind of page, for the golden images and the pictures
cmd/inkfour                 the composition root
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the pages as pictures
cmd/strength                plays each level against the one below it; solves the empty boards
tools/looks.py              makes the pictures of the walnut look
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
tests/fit                   every page in both layouts, held to its golden image
tests/structural            the shared guards over this tree, with the trade names, the network and "proven"
tests/speed                 the pages and the computer's moves timed, run on the tablet
```

## 3. How it runs

### 3.1 The rules, made twice

`four.Board` holds a counter for each place and reads as the rules do. `four.Bits` holds the same position in two words of 64
bits, a column being its rows and one spare bit, so a line is found with shifts. The board decides every game; the bits are for
the search alone. A test compares the two over every position of a small board and over games of chance on every size.

### 3.2 The search

It deepens a move at a time, tries the middle columns first and remembers positions in a table of 64 MB, where a position and its
mirror image are one. A result that rests on a complete search is Proven; a search that ran out answers the best move of the last depth it
finished, marked as an estimate or a bound. The rules, the depth and the chance of each level are in `levels.go`. Chance comes from the
game's seed, so a game can be played again move for move.

The budget is asked for every so many positions. `application.Thinker` turns it into time. It keeps one table for the run: setting
the memory aside costs up to half a second once.

### 3.3 A tap

One goroutine, the shared `ui/gameloop`, owns the desk and the screen. A frame records the places on it that answer as it is drawn, so what is
drawn and what answers cannot differ. `Desk.Do` takes the act, the shared `sitting` saves what came of it, then the page is drawn from a
fresh view. After a drop only the parts of the page that changed are shown again.

### 3.4 The computer's move

When it is the computer's turn the loop asks the desk for a `Job` and has it looked for on a goroutine of its own. Its answer
comes back through a channel with the job it belongs to. Leaving the game, taking back or closing halts the search; an answer
that is no longer wanted is dropped. A fault in it becomes words on the page with a button Try again.

### 3.5 Clocks

A clock is worked out from the time a turn began; nothing counts down. The loop looks at it every few seconds and redraws the page
where the figure changed. The tablet is held awake only while a clock runs. After five minutes without a touch the game pauses.

### 3.6 What is kept

| File | Holds |
|---|---|
| `~/.config/inkfour/state.json` | the page showing, the choices for a new game, the look, the pens as they were last left |
| `~/.config/inkfour/players.json` | the players with their names, handwriting included |
| `~/.config/inkfour/games/` | a file for each game: who sat where, what was chosen, every move with the clocks after it, how it ended |
| `~/.config/inkfour/notes/` | one file for the notes on each game |

Every file is written whole or not at all. One that cannot be read or that holds what the rules do not know is moved aside and
kept, its name ending in `.unread`; the front page says so.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/played`, `infrastructure/gamefiles` | a game as it is kept, whatever its rules; the files of games and players |
| `application/gamebook`, `domain/rating` | the players with their figures and ratings, worked out from the games |
| `application/sitting`, `domain/gameclock` | a game being played: clocks, taking back, pausing, every action saved first |
| `application/gamedesk` | what every board game's app does the same: its pages, players, names, lists, questions and what it remembers |
| `ui/gameroom`, `ui/gamepage`, `ui/spots` | every page that is the same in such an app; the head and foot of a page, seats, buttons, signs, the menu; what is drawn is what answers |
| `ui/gameloop` | the run: turns, taps, the pen, the clock and the search beside them |
| `application/notebook`, `ui/writing`, `domain/ink`, `infrastructure/notebooks` | notes by hand; names written by hand |
| `ui/keys`, `domain/letters` | a name typed |
| `infrastructure/launch`, `statefile`, `awake`, `genicon`, `pngfile` | the start, the state kept, staying awake while a clock runs, the launcher icon, the pictures |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, About and the licence |
| `testkit`, `testkit/deskkit`, `archtest` | golden images, the fake screen with a whole app on it, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| The board of the rules | a plain board beside one of bits | bits alone | the plain one can be read against the rules; a slip in the shifts then shows |
| The sizes offered | those that fit one word of 64 bits | any size | the search stays quick; larger boards need another board of bits |
| Threads of a search | one | three of the four cores | taps and drawing keep the others |
| A move | looked at first, dropped on a second tap | dropped at once | a wrong tap costs a game and the panel answers half a second late; it can be turned off |
| The computer's games | change no rating | rated | its strength has not been measured against people |
| A rating | worked out from the games each time | a figure kept with the player | the two could come to disagree |
| The walnut look | pictures made by a script | drawn as the app runs | wood takes the tablet too long to work out |
| A look whose picture is missing | high contrast stands in | the app stops | a game can go on without wood |
| Empty places on the walnut board | dark | see-through as on the icon | on a white page they come close to the cream counters |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
