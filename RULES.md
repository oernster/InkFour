# InkFour: the rules it relies on and where each was read

Every page named here was read. The words are paraphrased. "House rule" marks a choice of InkFour's own: no body
governs this game, so no edition is official.

Some titles and addresses hold a trade name. The addresses stand here as they are, so that a reader can check them. The
app never shows such a title or address: it names the author, the year, the university and the report number (FR-011).

## 1. The game on an upright board

| ID | Rule | Read on |
|---|---|---|
| R-1 | The standard board has 7 columns and 6 rows; each side has 21 counters | S-1, section 1.1, page 7 |
| R-2 | The sides move in turn; each move puts one counter into a column, where it takes the lowest empty cell | S-1, section 1.1, page 7 |
| R-3 | A full column takes no counter | S-1, section 1.1, page 7; S-3 |
| R-4 | The first side with four joined counters in a row, a column or a diagonal wins | S-1, section 1.1, page 7; S-3 |
| R-5 | All 42 cells filled with no such line is a draw | S-1, section 1.1, page 7; S-3 |
| R-6 | No rule says which colour starts | S-1, section 1.1, page 7 |
| R-7 | More than four in a line holds four, so it wins | S-9, its questions and answers |
| R-8 | Columns are a to g from the left, rows 1 to 6 from the bottom | S-1, section 1.2, page 8 |
| R-9 | House rule: a move that both fills the board and makes a line wins | Follows from R-4 and R-5; the product plan, section 3 |

## 2. What is proved and what is not

| ID | Result | Read on |
|---|---|---|
| P-1 | On 7 x 6 the first side can force a win if and only if it starts in the middle column | S-1, chapter 13, page 74 |
| P-2 | On 7 x 6 a start in columns a, b or c (or their mirror images) gives the second side at least a draw, by an explicit strategy | S-1, appendix B, pages 88 and 89 |
| P-3 | The value of each first move on 7 x 6, columns a to g: loss, loss, draw, win, draw, loss, loss | S-4, table "First Move Results" |
| P-4 | With best play from the middle column the win comes with move 41 | S-6 |
| P-5 | On a board of at most 6 columns with an even number of rows the second side has at least a draw | S-1, section 2.2, pages 12 and 13 |
| P-6 | Allen announced his solution on 1 October 1988. Allis announced his 15 days later | S-2 |
| P-7 | Values of other sizes for the first side: 5 x 4 draw, 6 x 5 draw, 8 x 7 win, 6 x 6 loss, 8 x 8 loss, 9 x 6 loss, 7 x 7 draw | S-2, table of sizes |
| P-8 | No value of 9 x 8 is in that table; none was found elsewhere | S-2 |
| P-9 | 4,531,985,219,092 positions can be reached on 7 x 6, the empty board among them | S-5; S-2; S-6 |
| P-10 | Positions after 0 to 8 moves on 7 x 6: 1, 7, 49, 238, 1120, 4263, 16,422, 54,859, 184,275 | S-5 |
| P-11 | Positions that can be reached: 4 x 4 has 161,029; 5 x 4 has 3,945,711; 6 x 5 has 2,818,972,642 | S-2, table of positions |
| P-12 | A full table of won, drawn and lost for 7 x 6 takes 89.6 GB; making it took 47 hours on one core with 128 GB of memory | S-6 |
| P-13 | Weakly solved: a way to reach the best result from the start. Strongly solved: the same from every legal position | S-7, introduction; S-8 |

P-2 and P-3 say different things and do not contradict each other: the thesis proves "at least a draw" for the second side
after columns a and b, Allen's table says that it wins there. One encyclopaedia gives the loss after an outer start as move
40 or move 42 according to the side of the board. Mirror images have one value, so InkFour does not use those two figures.

## 3. Methods of search

| ID | Method | Read on |
|---|---|---|
| M-1 | One word for each side, 7 bits a column with a spare bit on top; a line is found with shifts and ands | S-2; S-10, part 6 |
| M-2 | The two sides' cells and a bit above each column's top give a key of 49 bits that no two positions share | S-2; S-10, part 6 |
| M-3 | Alpha-beta gives an exact value only inside its window; outside it the answer is a bound | S-10, part 4 |
| M-4 | A window of -1 to 1 settles won, drawn or lost for less work than the distance | S-10, part 4 |
| M-5 | Trying the middle columns first cut the positions searched more than tenfold in that author's tests | S-10, part 5 |
| M-6 | A table of positions met before keeps bounds; lower and upper bounds have to be told apart | S-10, parts 7 and 12 |
| M-7 | Odd and even threats: with the board otherwise full the first side comes to the odd rows, the second to the even ones | S-1, section 3.3, page 19 |
| M-8 | How much work hard early positions are: 38,120,000 positions on average to settle won, drawn or lost for the author's "Begin-Hard" set; 12.1 million positions a second on that author's computer | S-10, part 12 |

No figure in M-8 is one of this tablet. The code on those pages is not copied: S-10 publishes its source under terms of its
own, which were not read.

## 4. Variants

| ID | Rule | Read on |
|---|---|---|
| V-1 | Reversed game: the first side to join four loses | S-7, section II |
| V-2 | Reversed game on 7 x 6: the second side can always win, by answering on top of the first side's counter | S-7, section III.1 |
| V-3 | Reversed game on boards at least 4 wide: an even number of rows is a win for the second side; an odd number from 3 is a win for the first side on an odd width, for the second side on an even width | S-7, table 1 |
| V-4 | Taking out: in place of a drop, a side may take one of its own counters from the bottom row; the counters above fall one row | S-11; S-12; S-13 |
| V-5 | Taking out: when one move leaves both sides with four, the side that moved wins | S-12; S-13 |
| V-6 | Taking out: when a move leaves only the other side with four, the other side wins | S-13; S-14 |
| V-7 | Taking out: the same position with the same side to move for the third time is a draw | S-13 |
| V-8 | Taking out: a side with neither a drop nor a counter to take out: the game is a draw. It cannot happen: the whole bottom row would be the other side's, which is a line already | S-13; the second sentence is InkFour's own reasoning |
| V-9 | Taking out: no published solution was found; one page says it knows of none | S-14 |
| V-10 | Round board: the left and the right edges are joined, so a row and a diagonal run on across them | S-11 ("Torus") |
| V-11 | Free placing: a counter goes into any empty cell; the first with four in a line wins | S-15 |
| V-12 | Free placing: a draw with best play up to 5 x 5; a win for the first side on 6 x 5 and on every larger board, 7 x 6 among them | S-15 |

House rules, for the product's owner to confirm (Q-1): V-4 to V-7 as they stand; the reversed game's full board with no
line is a draw; the round board needs four different cells and is at least 5 columns wide. S-13 also ends a game after 300
moves. InkFour has no such limit: V-7 ends every game in the end, since a board has a finite number of positions.

## 5. Clocks and ratings

| ID | Rule | Read on |
|---|---|---|
| C-1 | Increment: a fixed time is added after every move, however long it took | S-16 |
| C-2 | Bronstein delay: after a move the time it took is given back, up to a fixed limit | S-16 |
| C-3 | Rating: expected score 1 / (1 + 10^((other - own) / 400)); a draw counts one half | S-17 |

## 6. Sources

| ID | Source | Address |
|---|---|---|
| S-1 | V. Allis, master's thesis, October 1988, Vrije Universiteit Amsterdam, report IR-163 (91 pages) | <https://rmarcus.info/blog/assets/conn4/thesis.pdf> |
| S-2 | J. Tromp, page on the game | <https://tromp.github.io/c4/c4.html> |
| S-3 | E. Weisstein, MathWorld | <https://mathworld.wolfram.com/Connect-Four.html> |
| S-4 | J. D. Allen, article on expert play, 1990 | <https://tromp.github.io/c4.html> |
| S-5 | On-Line Encyclopedia of Integer Sequences, A212693 | <https://oeis.org/A212693> |
| S-6 | M. Böck, 2025, arXiv 2507.05267 | <https://arxiv.org/abs/2507.05267> |
| S-7 | R. Steele and D. Larremore, 2025, arXiv 2410.05551, version 2 | <https://arxiv.org/html/2410.05551v2> |
| S-8 | Wikipedia, Solved game | <https://en.wikipedia.org/wiki/Solved_game> |
| S-9 | The Rule Book, page on the game | <https://therulebook.com/kids-games/connect-four/> |
| S-10 | P. Pons, a course on writing a solver, parts 2 to 12 | <http://blog.gamesolver.org/solving-connect-four/06-bitboard/> |
| S-11 | Jocly, rules of its four in a row games | <https://cdn.jsdelivr.net/npm/jocly@0.9.13/dist/browser/games/fourinarow/rules.html> |
| S-12 | UltraBoardGames, page of variations | <https://www.ultraboardgames.com/connect4/variations.php> |
| S-13 | A page of rules for taking counters out | <https://connect4.game/variants/pop-out/> |
| S-14 | Rarepike, page of variants | <https://rarepike.com/four/variants/> |
| S-15 | Wikipedia, m,n,k-game | <https://en.wikipedia.org/wiki/M,n,k-game> |
| S-16 | Wikipedia, Time control | <https://en.wikipedia.org/wiki/Time_control> |
| S-17 | Wikipedia, Elo rating system | <https://en.wikipedia.org/wiki/Elo_rating_system> |

S-11 to S-14 are pages of enthusiasts, not of the maker: the maker's own page says only that a line may be made by taking a
counter out. S-12 to S-14 agree wherever two of them speak of the same case.
