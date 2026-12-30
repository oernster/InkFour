# InkFour

Align 4 counters in the well known game on your eInk reMarkable Paper Pro device

![A finished game in landscape: a walnut board with teal and cream counters; two winning lines are marked in yellow](docs/inkfour-won-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/inkfour-trying-portrait.png).*

Four in a row for two people at one tablet or for one against the computer. The board fills the screen and looks like an
object. A game waits for as long as you like: put the tablet down in the middle of one and go on another day.

> **Commercial licences available.** InkFour is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes a quiet game with no sound, no advert and no timer they did not ask for.

![The front page in landscape: a game to go on with beside New game, Games, Players, Equipment and How to play](docs/inkfour-front-landscape.png)

## Who it is not for

- An unmodified tablet.
- Anyone who wants to play somebody on another tablet: both players sit at this one.
- Anyone who wants another line length: a line is always four.
- Anyone who wants to be told which move was best. This release does not analyse a game.
- Anyone who wants a counter to be seen falling. The panel is slow, so a counter simply appears in its place.

## What it does

- **Four sizes of board:** 5 x 4, 6 x 5, 7 x 6 and 8 x 7. Under each stands what is proved of it: who wins when both sides play
  perfectly.
- **Two people** at one tablet. If you sit facing each other, the page can turn to whoever moves.
- **The computer** at four levels. Beginner makes slips. Intermediate looks four moves ahead. Advanced thinks for up to 2
  seconds, Expert for up to 12. Their strength is approximate.
- **Show the counter first:** the first tap shows where the counter would go, the second drops it. It can be turned off.
- **Taking back:** against the computer at once, between two people only when the other agrees.
- **Try a move:** play on from the game in a branch of its own. The game itself stays as it is.
- **Clocks:** a time for each move, a total, time added after each move or a delay. They start at none.
- **Casual, rated or a match** of two games in which each player starts once. A rated game allows no help.
- **Players** with names written by hand or typed, their results as first and as second, a local rating.
- **Games** all kept, found by player, size, result and kind, played through move by move. An unfinished one can be deleted; a finished
  one stays.
- **Three looks:** walnut with teal and cream counters, a plain one, one of high contrast. In each the sides are told apart by
  their marks as well as their colours.
- **Notes by hand** on a game.
- **How to play** in four short pages.
- **Turns with the tablet** between a landscape and a portrait layout.

Every move is saved before it is shown. A clock is drawn again every few seconds, so the figure on the page may be up to 10 seconds
old; the clock itself is not. When nobody has touched the tablet for five minutes a timed game pauses.

A rating is worked out on this tablet from its own games. It says nothing beyond them. Games against the computer
change no rating.

It asks for no account, has no active AI in the software and never opens a network connection.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| The computer's play | a search written for InkFour |
| How perfect play ends | the published results of Victor Allis and John Tromp; [RULES.md](RULES.md) names each source |
| Boards and counters | drawn for InkFour; [SOURCES.md](SOURCES.md) lists every picture |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkFour/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkFour and press Install.
4. Open AppLoad on the tablet and start InkFour.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkFour.git
Set-Location InkFour
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkFour.git
cd InkFour
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [RULES.md](RULES.md): the rules of the game and what is proved of it, each with its source
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkFour takes about 10 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Your games and notes are kept as well and grow slowly: less than 0.1 MB when measured. It does not watch the room left, so about 50 MB free is a sensible amount.

## Supporting the project

InkFour is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkFour" width="120"></a>

## Licence

© Oliver Ernster. InkFour is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts keep their own terms.
[NOTICE.md](NOTICE.md) says what each licence covers. InkFour is not connected with any maker of the game.
