package application

import (
	"fmt"

	"remarkablepro-common/application/gamedesk"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// Shown is the board a game of the list has come to.
func Shown(g Game) four.Board { return board(g, len(g.Moves)) }

// About is a game's size, kind and how far it is.
func (t *Desk) About(g Game) string {
	far := fmt.Sprintf("move %d", len(g.Moves)+1)
	if g.Over() {
		far = gamedesk.Many(len(g.Moves), "move")
	}
	return fmt.Sprintf("%s, %s, %s", g.Set.Size.Name(), gamedesk.Counts(g), far)
}

// Front is the front page.
func (t *Desk) Front() gamedesk.FrontView[Set] {
	return t.Desk.Front(func(g Game) []string {
		clock := "no clock"
		if g.Clock.Timed() {
			clock = "with a clock"
		}
		return []string{fmt.Sprintf("Move %d", len(g.Moves)+1), t.Spoken(g, turn(g)) + " to move", fmt.Sprintf("%s, %s, %s", g.Set.Size.Name(), gamedesk.Counts(g), clock)}
	})
}

// kin are the games whose ratings go together: of one size, with a clock or without.
func kin(s four.Size, timed bool) func(Game) bool {
	return func(g Game) bool { return g.Set.Size == s && g.Clock.Timed() == timed }
}

// Player is the page of the player looked at.
func (t *Desk) Player() gamedesk.PlayerView {
	p, like := t.Looked(), kin(t.s.Size, t.s.Timed)
	count := func(name string, wanted func(g Game, seat int) bool) gamedesk.Figure {
		return gamedesk.Counted(name, t.Book.Tally(p.ID, func(g Game, seat int) bool { return like(g) && wanted(g, seat) }))
	}
	person := func(g Game) bool { return gamedesk.Machine(g) == gamedesk.None }
	people := gamedesk.Figures{Title: "Against people", Heads: gamedesk.Ended, Rows: []gamedesk.Figure{
		count("As first", func(g Game, seat int) bool { return person(g) && seat == g.Starter }),
		count("As second", func(g Game, seat int) bool { return person(g) && seat != g.Starter }),
		count("Together", func(g Game, _ int) bool { return person(g) }),
	}}
	computer := gamedesk.Figures{Title: "Against the computer", Heads: gamedesk.Ended}
	for l := range search.Levels {
		computer.Rows = append(computer.Rows, count(l.Name(), func(g Game, seat int) bool { return !person(g) && g.Seats[1-seat].Level == int(l) }))
	}
	clock, size := "Without a clock", t.s.Size.Name()
	if t.s.Timed {
		clock = "With a clock"
	}
	v := t.PlayerView(like)
	v.Tables, v.Title = []gamedesk.Figures{people, computer}, "Local rating, "+size+" "+gamedesk.Lower(clock)
	v.Says = fmt.Sprintf("Worked out on this tablet from its own games: %d rated so far.", v.Rated)
	if Known(t.s.Size) != "draw" {
		v.Says += " On " + size + " the first player has the advantage."
	}
	own := []gamedesk.Button{{Label: "Board: " + size, Act: OtherSize}, {Label: clock, Act: OtherClock}}
	v.Buttons = append(append(v.Buttons[:1:1], own...), v.Buttons[1:]...)
	return v
}
