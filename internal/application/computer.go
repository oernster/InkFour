package application

import (
	"fmt"
	"time"

	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// Job is a move the computer is to make: in which game, after how many moves, for which time of asking and
// within how long. Two that are equal ask for the same.
type Job struct {
	Game, Moves, Try int
	Level            search.Level
	Seed             uint64
	Within           time.Duration
	text             string
	size             four.Size
}

// After is the same job in another position.
func (j Job) After(moves string) Job {
	j.text = moves
	return j
}

// Shares of a clock the computer gives a move: of what is left in all, else of the time for each move.
const (
	shareOfAll  = 8
	shareOfMove = 2
)

// Job is what the computer has to do now; false for nothing.
func (t *Desk) Job() (Job, bool) {
	if t.s.Page != Play || t.sit == nil || t.ask != Nothing || t.failed {
		return Job{}, false
	}
	g := t.sit.Game()
	if at := t.sit.Turn(); g.Over() || g.Paused || g.Seats[at].Who != played.Machine {
		return Job{}, false
	}
	s := g.Seats[t.sit.Turn()]
	j := Job{Game: g.ID, Moves: len(g.Moves), Try: t.tries, Level: search.Level(s.Level), Seed: g.Seed, text: four.Texts(t.board.Moves), size: g.Set.Size}
	b := j.Level.Budget()
	j.Within = b.Whole + b.Part
	if g.Clock.Timed() {
		share := time.Duration(shareOfAll)
		if g.Clock.Kind == gameclock.Move {
			share = shareOfMove
		}
		j.Within = min(j.Within, g.Left[t.sit.Turn()]/share)
	}
	return j, true
}

// Took plays the column an answer names. One to a job that is no longer the one to do is dropped; one that
// failed is said, with the computer still to move.
func (t *Desk) Took(j Job, column int, err error) {
	if now, ok := t.Job(); !ok || now != j {
		return
	}
	if t.note = ""; err != nil {
		t.d.Log.Printf("the computer's move %d of game %d: %v", j.Moves+1, j.Game, err)
		t.failed = true
		return
	}
	t.drop(column)
	t.keep()
}

// Thinker looks for the computer's moves. Its table takes 64 MB, so there is one, made when it is first needed.
type Thinker struct {
	now   func() time.Time
	table *search.Table
}

// NewThinker is a thinker with a clock.
func NewThinker(now func() time.Time) *Thinker { return &Thinker{now: now} }

// Think answers the column for a job once it is found, its time is up or halted says so. A fault in the search
// is answered as an error.
func (t *Thinker) Think(j Job, halted func() bool) (column int, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("the search failed: %v", p)
		}
	}()
	moves, err := four.Read(j.text)
	if err != nil {
		return none, err
	}
	b, err := four.Played(j.size, moves)
	if err != nil {
		return none, err
	}
	if t.table == nil {
		t.table = search.NewTable(search.Room)
	}
	began, budget := t.now(), j.Level.Budget()
	share := func(of time.Duration) time.Duration { return of * j.Within / (budget.Whole + budget.Part) }
	until := func(end time.Duration) search.Stop {
		return func(int) bool { return halted() || t.now().Sub(began) >= end }
	}
	whole := share(budget.Whole)
	return search.Choose(four.Packed(b), j.Level, j.Seed, t.table, until(whole), until(whole+share(budget.Part))).Column, nil
}
