package application

import (
	"errors"
	"fmt"

	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/played"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// plays answers a tap on a game's page.
func (t *Desk) plays(a Act, at int) {
	if t.sit == nil {
		return
	}
	switch a {
	case Column:
		t.column(at)
	case TakeBack:
		t.takesBack()
	case TryMove:
		t.s.Page, t.tried = Trying, nil
	case Pause:
		t.saves(t.sit.Pause)
	case Resume:
		t.why = ""
		t.saves(t.sit.Resume)
	case Resign:
		t.asks(AskResign)
	case MakeCasual:
		t.asks(AskCasual)
	case Delete:
		t.asks(AskDelete)
	case Yes:
		t.agreed()
	case No:
		t.asks(Nothing)
	case PlayTried:
		t.playsTried()
	case LeaveTrying:
		t.shows()
	case TryAgain:
		t.failed = false
		t.tries++
	case Rematch:
		t.again()
	case Step:
		t.s.Step = min(max(0, at), len(t.sit.Game().Moves))
	}
}

// asks puts a question, during which the clocks stand.
func (t *Desk) asks(a Ask) {
	t.ask = a
	t.sit.Stands(a != Nothing)
}

// saves does something to the game and shows it; what cannot be saved changes nothing.
func (t *Desk) saves(do func() error) bool {
	if err := do(); err != nil {
		t.note = notMade
		t.asks(Nothing)
		return false
	}
	t.shows()
	return true
}

// column answers a tap on a column: a counter shows over it first, unless it drops straight away.
func (t *Desk) column(at int) {
	on := t.board
	if t.s.Page == Trying {
		on = t.branch()
	}
	if err := on.Refuses(at); err != nil {
		t.ghost = none
		if errors.Is(err, four.ErrFull) {
			t.note = fmt.Sprintf("Column %d is full. Choose another.", at+1)
		}
		return
	}
	switch {
	case t.s.Page == Trying:
		t.tried = append(t.tried, at)
	case !t.Live():
	case t.s.Straight || t.ghost == at:
		t.drop(at)
	default:
		t.ghost = at
	}
}

// drop makes a move in the game itself.
func (t *Desk) drop(at int) {
	b, err := t.board.Drop(at)
	if err != nil {
		t.note = notMade
		return
	}
	g := t.sit.Game()
	switch err := t.sit.Play(four.Text(at), ended(g, b)); {
	case errors.Is(err, sitting.ErrTime) && t.sit.Game().Over(), err == nil:
		t.shows()
	default:
		t.note, t.ghost = notMade, none
	}
}

// branch is the position the moves tried come to.
func (t *Desk) branch() four.Board {
	b := t.board
	for _, c := range t.tried {
		b, _ = b.Drop(c)
	}
	return b
}

// playsTried plays the first of the moves tried in the game itself. The game cannot have gone on meanwhile:
// whatever moves or ends it shows it, which lets go of the branch.
func (t *Desk) playsTried() {
	if len(t.tried) == 0 {
		return
	}
	first := t.tried[0]
	t.shows()
	t.drop(first)
}

// takesBack takes a move back: at once from a branch or from the computer, else once the other player agrees.
func (t *Desk) takesBack() {
	switch g := t.sit.Game(); {
	case t.s.Page == Trying:
		t.tried = t.tried[:max(0, len(t.tried)-1)]
	case !t.canTakeBack():
	case machine(g) != none:
		t.saves(func() error { return t.sit.Back(t.back()) })
	default:
		t.asks(AskBack)
	}
}

// back is how many moves are left once the last one a person made is taken back; none where there is none.
func (t *Desk) back() int {
	g := t.sit.Game()
	for i := len(g.Moves) - 1; i >= 0; i-- {
		if (g.Starter+i)%len(g.Seats) != machine(g) {
			return i
		}
	}
	return none
}

func (t *Desk) canTakeBack() bool {
	g := t.sit.Game()
	return !g.Over() && !g.Rated && t.back() != none
}

// agreed does what was asked about.
func (t *Desk) agreed() {
	g := t.sit.Game()
	switch t.ask {
	case AskBack:
		t.saves(func() error { return t.sit.Back(t.back()) })
	case AskResign:
		t.saves(func() error { return t.sit.Resign(t.resigns()) })
	case AskCasual:
		t.saves(t.sit.Casual)
	case AskDelete:
		if err := t.book.Drop(g.ID); err != nil {
			t.note = notMade
			t.asks(Nothing)
			return
		}
		if err := t.d.Books.Remove(g.ID); err != nil {
			t.d.Log.Printf("the notes of game %d: %v", g.ID, err)
		}
		t.sit, t.ask = nil, Nothing
		t.s.Page = Front
	}
}

// resigns is the seat that gives up: whoever is to move, never the computer.
func (t *Desk) resigns() int {
	if m := machine(t.sit.Game()); m != none {
		return 1 - m
	}
	return t.sit.Turn()
}

// begin starts a game and shows it.
func (t *Desk) begin(g Game) {
	g.Seed, g.Set.Solver = t.d.Seed(), search.Version
	sit, err := sitting.Start(t.book, t.d.Now, turn, g)
	if err != nil {
		t.note = notMade
		return
	}
	t.Leave()
	t.sit, t.why = sit, ""
	t.shows()
}

// follows reports whether the second game of the match that is open has still to be played.
func (t *Desk) follows() bool {
	g := t.sit.Game()
	return g.Match && g.Second == 0 && len(t.book.Games(func(o Game) bool { return o.Second == g.ID })) == 0
}

// again starts another game with the same choices and the other seat first.
func (t *Desk) again() {
	g := t.sit.Game()
	next := Game{Start: g.Start}
	if next.Starter = 1 - g.Starter; t.follows() {
		next.Second = g.ID
	}
	t.begin(next)
}

// Live reports whether a tap on a column does something in the game itself.
func (t *Desk) Live() bool {
	if t.s.Page != Play || t.sit == nil {
		return false
	}
	g := t.sit.Game()
	return !g.Over() && !g.Paused && t.ask == Nothing && g.Seats[t.sit.Turn()].Who != played.Machine
}

// Turned reports whether the page is to be shown the other way up, for the second of two people.
func (t *Desk) Turned() bool {
	if !t.s.Turning || t.s.Page != Play || t.sit == nil {
		return false
	}
	g := t.sit.Game()
	return !g.Over() && !g.Paused && machine(g) == none && t.sit.Turn() == 1
}
