# Decisions and trade-offs

The deliberate choices InkFour rests on: what was chosen, over what and what it costs. The detail is in
[ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares is recorded once, in
reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md).

## What it is and is not

**A line is four, always.** No setting, file or hidden switch changes it. Players who like five in a row need another app.

**Two people sit at one tablet.** Playing somebody elsewhere would need a network, accounts and a server. The app stays private
and simple; a friend in another town cannot join.

**No sound and no falling counter.** The panel takes half a second to change, so a counter in flight would be a smear. A drop shows as
the board before and the board after, with a ring round what is new.

**The game is called by what it is.** The trade name, colours and board of its makers are left out. Some readers will look for the
name they know and not find it.

## Playing

**The counter is shown before it is dropped.** A wrong tap could cost a game and the panel answers late. It asks for two taps a move,
so it can be turned off.

**One page sets up a game.** Every choice is in sight and the last ones are remembered. The page is fuller than a row of simple steps
would be.

**Between two people a move is taken back only by agreement.** The tablet cannot tell who tapped, which the page says. It rests on
the good faith of both.

**A rated game allows no help.** Taking back and trying a move are gone from it. A player who wants them has to make the game casual,
which cannot be undone.

**A clock is shown at the panel's pace.** Drawing every second would wear on the eye and the battery. The figure on the page lags; the
time that counts does not.

**A timed game pauses when nobody is there.** Holding the tablet awake for an absent player would empty the battery. Someone who thinks
for more than five minutes without a touch finds the game paused.

## The computer

**Its own search, not an engine from outside.** The app stays one binary with nothing to license or to fetch. It plays well and not
perfectly.

**Levels differ in how far they look, not in how often they are made to fail.** Only the lowest one overlooks things on purpose. The
steps between levels are uneven.

**No level is called perfect.** The larger boards cannot be settled from the first move within a few seconds. A reader is told that
strength is approximate and gets no figure for it.

**Strength is measured between the levels alone.** Each was held against the one below it. How any of them does against people is not
known, so its games change no rating.

**One core looks for a move; the others stay free.** Taps and drawing never wait for the search. It sees less than it could.

**What is proved and what is estimated are never mixed.** The results under the board sizes come from published proofs. The app
says nothing about who is ahead in a game that is not over.

## Players and results

**Everything is worked out from the games kept.** A rating cannot disagree with the games behind it. A finished
game therefore stays: the app offers no way to delete one.

**The rating is local and says so.** It uses a well known formula on the games of one tablet. It cannot be compared with a rating
from anywhere else.

**Names are written by hand first.** The pen is why people own this tablet. A name in handwriting cannot be put in a sentence,
so such a player is called by the colour of their counters there.

## Looks

**A board that looks like an object, beside two that are plain.** Wood and ceramic please the eye. The panel shows deep shades less
clearly than pure ones, so there is a look of pure colours and one with none.

**The sides differ by a mark and by grey as well as by colour.** Nobody has to tell teal from cream. The marks take away a little
of the plain beauty of a counter.

**The walnut look is made beforehand.** The tablet would take too long to work out the grain of wood. A new size of board needs its
own picture.

## Left for later

**Analysis, puzzles, lessons, larger boards and variants of the game are not in it.** Each is written down in the requirements. The
app was wanted whole for the plain game first; a player who wants to study a game has to wait.
