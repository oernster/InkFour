// Package application is what InkFour does, apart from any screen: the games being played and kept, the players,
// the computer's part and what is remembered between runs. A page asks for a view and answers a tap with Do.
package application

import (
	"errors"
	"slices"
	"time"

	"remarkablepro-common/application/notebook"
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

// Page is one of the app's pages.
type Page int

const (
	Front Page = iota
	New
	Play
	Trying // moves tried apart from the game
	Games
	Replay
	Players
	Player
	Naming
	Equipment
	How
	Pages // the number of them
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

// Look is what the board and the counters look like.
type Look int

const (
	Walnut Look = iota
	Plain
	HighContrast
	Looks // the number of them
)

// State is what is remembered between runs beside the games and the players.
type State struct {
	Page Page
	// Game is the one open, Step how many of its moves show while it is played through.
	Game, Step int
	Setup      Setup
	Look       Look
	// Straight drops a counter at the first tap; Turning turns the page to whoever moves.
	Straight, Turning bool
	// Player is the one looked at, whose figures are those on boards of Size with a clock or without.
	Player int
	Size   four.Size
	Timed  bool
	Filter Filter
	// List is the page of the list showing and Told the page of how to play.
	List, Told int
	Tools      *notebook.Tools `json:",omitempty"`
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

// sound is a state read from a file with whatever this app could not have written put right.
func (s State) sound() State {
	within := func(v *int, of int) {
		if *v < 0 || *v >= of {
			*v = 0
		}
	}
	within((*int)(&s.Page), int(Pages))
	within((*int)(&s.Look), int(Looks))
	within(&s.Told, len(told))
	within(&s.Filter.Result, len(results))
	within(&s.Filter.Kind, len(sorts))
	within(&s.Filter.Size, len(four.Sizes)+1)
	s.List = max(0, s.List)
	if !s.Size.Offered() {
		s.Size = four.Standard
	}
	if !s.Setup.sound() {
		s.Setup = firstSetup()
	}
	return s
}

func (s Setup) sound() bool {
	good := s.Size.Offered() && s.Starts >= 0 && s.Starts <= byChance && s.Kind >= 0 && s.Kind < Kinds && s.Clock.Kind >= 0 && s.Clock.Kind < gameclock.Kinds
	for _, t := range s.Seats {
		good = good && t.Who >= 0 && t.Who < played.Sitters && t.Level >= 0 && t.Level < int(search.Levels)
	}
	if good && s.Clock.Timed() {
		good = slices.Contains(ladder(s.Clock.Kind), s.Clock.Base) && (!s.Clock.Adds() || slices.Contains(extras, s.Clock.Extra))
	}
	return good
}

// Stands is why no game can start from what is chosen; empty where one can.
func (s Setup) Stands() string {
	one, two := s.Seats[0], s.Seats[1]
	switch {
	case one.Who == played.Machine && two.Who == played.Machine:
		return "The computer plays one side only. Choose who plays the other."
	case s.Kind == Casual:
	case one.Who == played.Guest || two.Who == played.Guest:
		return "A guest cannot play a rated game. Choose Casual or a name."
	case one.Who == played.Machine || two.Who == played.Machine:
		return "The computer plays no rated games. Choose Casual or a name."
	case one.Player == two.Player:
		return "Nobody can play both sides of a rated game. Choose Casual or another name."
	}
	return ""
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
