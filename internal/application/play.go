package application

import (
	"errors"
	"fmt"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/sitting"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// plays answers a tap on a game's page that another app would answer in another way.
func (t *Desk) plays(a gamedesk.Act, at int) {
	switch a {
	case Column:
		t.column(at)
	case gamedesk.TakeBack:
		t.takesBack()
	case gamedesk.PlayTried:
		t.playsTried()
	case gamedesk.Rematch:
		t.again()
	case gamedesk.Yes:
		if t.Ask == gamedesk.AskBack {
			t.Saves(func() error { return t.Sit.Back(t.back()) })
			return
		}
		t.Does(a, at)
	}
}

// column answers a tap on a column: a counter shows over it first, unless it drops straight away.
func (t *Desk) column(at int) {
	on := t.board
	if t.S.Page == gamedesk.Trying {
		on = t.branch()
	}
	if err := on.Refuses(at); err != nil {
		t.ghost = gamedesk.None
		if errors.Is(err, four.ErrFull) {
			t.Says = fmt.Sprintf("Column %d is full. Choose another.", at+1)
		}
		return
	}
	switch {
	case t.S.Page == gamedesk.Trying:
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
		t.Says = gamedesk.NotMade
		return
	}
	g := t.Sit.Game()
	switch err := t.Sit.Play(four.Text(at), ended(g, b)); {
	case errors.Is(err, sitting.ErrTime) && t.Sit.Game().Over(), err == nil:
		t.Shows()
	default:
		t.Says, t.ghost = gamedesk.NotMade, gamedesk.None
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
	t.Shows()
	t.drop(first)
}

// takesBack takes a move back: at once from a branch or from the computer, else once the other player agrees.
func (t *Desk) takesBack() {
	switch g := t.Sit.Game(); {
	case t.S.Page == gamedesk.Trying:
		t.tried = t.tried[:max(0, len(t.tried)-1)]
	case !t.canTakeBack():
	case gamedesk.Machine(g) != gamedesk.None:
		t.Saves(func() error { return t.Sit.Back(t.back()) })
	default:
		t.Asks(gamedesk.AskBack)
	}
}

// back is how many moves are left once the last one a person made is taken back; gamedesk.None where there is gamedesk.None.
func (t *Desk) back() int {
	g := t.Sit.Game()
	for i := len(g.Moves) - 1; i >= 0; i-- {
		if (g.Starter+i)%len(g.Seats) != gamedesk.Machine(g) {
			return i
		}
	}
	return gamedesk.None
}

func (t *Desk) canTakeBack() bool {
	g := t.Sit.Game()
	return !g.Over() && !g.Rated && t.back() != gamedesk.None
}

// follows reports whether the second game of the match that is open has still to be played.
func (t *Desk) follows() bool {
	g := t.Sit.Game()
	return g.Match && g.Second == 0 && len(t.Book.Games(func(o Game) bool { return o.Second == g.ID })) == 0
}

// again starts another game with the same choices and the other seat first.
func (t *Desk) again() {
	g := t.Sit.Game()
	next := Game{Start: g.Start}
	if next.Starter = 1 - g.Starter; t.follows() {
		next.Second = g.ID
	}
	next.Set.Solver = search.Version
	t.Begins(next)
}
