package application

import (
	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// Keeper is where the state is kept.
type Keeper interface {
	Read() (State, error)
	Write(State) error
}

// What a tap asks for besides what it asks for in every game's app.
const (
	Column gamedesk.Act = gamedesk.Own + iota
	SetSize
	SetStarts
	SetClock
	SetBase  // 1 up, 0 down
	SetExtra // the same
	SetKind
	LookFirst
	OtherSize
	OtherClock
)

// Desk is the app as it runs. Only the run loop uses it.
type Desk struct {
	*gamedesk.Desk[Set]
	state Keeper
	s     State
	board four.Board
	ghost int // the column a counter shows over before it is dropped
	// tried are the moves of a branch, which began where the game stands.
	tried []int
}

// Open is the app as it was left.
func Open(d gamedesk.Deps[Set], state Keeper) *Desk {
	t := &Desk{state: state, ghost: gamedesk.None}
	s, err := state.Read()
	t.s = s
	t.Desk = gamedesk.Open(made(), d, t, &t.s.State)
	t.sound()
	t.Settle(err)
	return t
}

// made is how the app is made up of what is shared.
func made() gamedesk.Set[Set] {
	var levels []gamedesk.Level
	for l := range search.Levels {
		levels = append(levels, gamedesk.Level{Name: l.Name(), Does: does(l)})
	}
	sizes := gamedesk.Narrowing[Set]{Under: "by board", Choices: []gamedesk.Wanted[Set]{{Button: "Every size"}}}
	for _, s := range four.Sizes {
		sizes.Choices = append(sizes.Choices, gamedesk.Wanted[Set]{
			Button: s.Name(), After: " on " + s.Name(), Wants: func(g Game, _ int) bool { return g.Set.Size == s },
		})
	}
	return gamedesk.Set[Set]{
		Name: Name, Noun: "game", Pages: int(gamedesk.OwnPage), Looks: int(Looks), Lessons: len(told),
		Rules: sitting.Rules[Set]{Turn: turn}, Levels: levels,
		Narrowings: []gamedesk.Narrowing[Set]{{Under: "by player", Player: true}, sizes, gamedesk.ByResult[Set](), gamedesk.ByKind[Set]()},
		Kin:        func(one, other Game) bool { return kin(one.Set.Size, one.Clock.Timed())(other) },
		Pool:       kin(four.Standard, false), PoolName: "Rating on " + four.Standard.Name() + " without a clock",
	}
}

// Seats, Remember, Opened, Side and About are what the shared desk asks of this app.
func (t *Desk) Seats() []played.Seat { return t.s.Setup.Seats[:] }
func (t *Desk) Remember() error      { return t.state.Write(t.s) }
func (t *Desk) Side(at int) string   { return sides[t.Look()][at] }

func (t *Desk) Opened() {
	g := t.Sit.Game()
	t.board, t.ghost, t.tried = board(g, len(g.Moves)), gamedesk.None, nil
}

// Look is the look in use.
func (t *Desk) Look() Look { return Look(t.S.Look) }

// Do does what a tap asks and remembers it.
func (t *Desk) Do(a gamedesk.Act, at int) {
	if t.Touched(); a != Column {
		t.ghost = gamedesk.None
	}
	switch a {
	case gamedesk.TakeBack, gamedesk.PlayTried, gamedesk.Rematch, gamedesk.Yes, Column:
		if t.Sit != nil {
			t.plays(a, at)
		}
	case OtherSize:
		for i, s := range four.Sizes {
			if s == t.s.Size {
				t.s.Size = four.Sizes[(i+1)%len(four.Sizes)]
				break
			}
		}
	case OtherClock:
		t.s.Timed = !t.s.Timed
	case gamedesk.Start, SetSize, SetStarts, SetClock, SetBase, SetExtra, SetKind, LookFirst:
		t.sets(a, at)
	default:
		t.Does(a, at)
	}
	t.Keep()
}

// clockKinds are how the kinds of clock are called, in their order.
var clockKinds = []string{gameclock.None: "None", gameclock.Move: "Per move", gameclock.Total: "Total", gameclock.Increment: "Added", gameclock.Delay: "Delay"}
