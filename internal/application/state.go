// Package application is what InkFour does, apart from any screen: the games being played and kept, the players,
// the computer's part and what is remembered between runs. A page asks for a view and answers a tap with Do.
package application

import (
	"errors"
	"slices"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// What the app is called and says of itself.
const (
	Name  = "InkFour"
	Motto = "Four in a row. A world of possibilities."
)

// Set is what a game of four in a row asks before it begins, kept with it. Solver is the version of the
// search the computer's moves came from.
type Set struct {
	Size   four.Size
	Solver int
}

// Game is a game as it is kept.
type Game = played.Game[Set]

// Kind is what a game counts for.
type Kind int

const (
	Casual Kind = iota
	Rated
	Match // two rated games, each player first once
	Kinds // the number of them
)

// Who starts a game besides one of the seats.
const byChance = 2

// Setup is what is chosen on the page of a new game. A seat keeps its player while someone else sits there.
type Setup struct {
	Seats  [2]played.Seat
	Size   four.Size
	Starts int
	Clock  gameclock.Setting
	Kind   Kind
}

// Look is what the board and the counters look like, by its number in what is remembered.
type Look int

const (
	Walnut Look = iota
	Plain
	HighContrast
	Looks // the number of them
)

// State is what is remembered between runs beside the games and the players.
type State struct {
	gamedesk.State
	Setup Setup
	// Straight drops a counter at the first tap.
	Straight bool
	// A player's figures are those on boards of Size with a clock or without.
	Size  four.Size
	Timed bool
}

// The times to choose from: for a move, for a whole game and what a move adds.
var (
	perMove = []time.Duration{10 * time.Second, 15 * time.Second, 20 * time.Second, 30 * time.Second, 45 * time.Second, time.Minute, 2 * time.Minute, 5 * time.Minute}
	inAll   = []time.Duration{time.Minute, 2 * time.Minute, 3 * time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute, 20 * time.Minute, 30 * time.Minute, 45 * time.Minute, time.Hour}
	extras  = []time.Duration{2 * time.Second, 3 * time.Second, 5 * time.Second, 10 * time.Second, 15 * time.Second, 20 * time.Second, 30 * time.Second, time.Minute}
)

// The times first offered.
const (
	firstPerMove = 30 * time.Second
	firstInAll   = 10 * time.Minute
	firstExtra   = 5 * time.Second
)

// clocked is a clock of a kind as it is first offered.
func clocked(k gameclock.Kind) (c gameclock.Setting) {
	switch c.Kind = k; k {
	case gameclock.None:
	case gameclock.Move:
		c.Base = firstPerMove
	default:
		if c.Base = firstInAll; c.Adds() {
			c.Extra = firstExtra
		}
	}
	return c
}

// ladder are the times a clock's base is chosen from.
func ladder(k gameclock.Kind) []time.Duration {
	if k == gameclock.Move {
		return perMove
	}
	return inAll
}

// firstSetup is what a new install offers.
func firstSetup() Setup {
	return Setup{Seats: [2]played.Seat{{Player: 1}, {Player: 2}}, Size: four.Standard, Starts: 0}
}

// sound puts right what was read from a file and this app could not have written.
func (t *Desk) sound() {
	if !t.s.Size.Offered() {
		t.s.Size = four.Standard
	}
	if s := t.s.Setup; !s.sound() || !t.SoundSeats(s.Seats[:], len(s.Seats)) {
		t.s.Setup = firstSetup()
	}
}

func (s Setup) sound() bool {
	good := s.Size.Offered() && s.Starts >= 0 && s.Starts <= byChance && s.Kind >= 0 && s.Kind < Kinds && s.Clock.Kind >= 0 && s.Clock.Kind <= gameclock.Delay
	if good && s.Clock.Timed() {
		good = slices.Contains(ladder(s.Clock.Kind), s.Clock.Base) && (!s.Clock.Adds() || slices.Contains(extras, s.Clock.Extra))
	}
	return good
}

// What a game that was kept is refused for.
var (
	errSet   = errors.New("not a game of four in a row this app has")
	errEnded = errors.New("it did not end as its moves did")
)

// Check refuses a game that the rules could not have come to.
func Check(g Game) error {
	machines := 0
	for _, s := range g.Seats {
		if s.Who == played.Machine {
			machines++
		}
		if s.Level < 0 || s.Level >= int(search.Levels) {
			return errSet
		}
	}
	if !g.Set.Size.Offered() || len(g.Seats) != 2 || machines > 1 {
		return errSet
	}
	b := four.New(g.Set.Size)
	for _, m := range g.Moves {
		moves, err := four.Read(m.Text)
		if err != nil || len(moves) != 1 {
			return errors.Join(errSet, err)
		}
		if b, err = b.Drop(moves[0]); err != nil {
			return err
		}
	}
	if want := ended(g, b); want != nil {
		if g.End == nil || *g.End != *want {
			return errEnded
		}
	} else if g.End != nil && (g.End.Reason == played.Ruled || g.End.Winner == played.Nobody) {
		return errEnded
	}
	return nil
}

// seat is who plays a side: the first side is that of the seat that starts.
func seat(g Game, s four.Side) int { return (g.Starter + int(s)) % len(g.Seats) }

// turn is the seat whose move it is.
func turn(g Game) int { return (g.Starter + len(g.Moves)) % len(g.Seats) }

// ended is how the rules end a game that came to b; nil while it goes on.
func ended(g Game, b four.Board) *played.End {
	switch {
	case !b.Over():
		return nil
	case b.Drawn():
		return &played.End{Winner: played.Nobody}
	}
	return &played.End{Winner: seat(g, b.Winner())}
}

// board is what the first so many moves of a sound game come to.
func board(g Game, moves int) four.Board {
	b := four.New(g.Set.Size)
	for _, m := range g.Moves[:moves] {
		at, _ := four.Read(m.Text)
		b, _ = b.Drop(at[0])
	}
	return b
}
