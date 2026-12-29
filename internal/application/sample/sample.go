// Package sample is the app on stores in memory with a clock moved by hand, for its pictures and its tests.
package sample

import (
	"io"
	"log"
	"sync/atomic"
	"time"

	memory "remarkablepro-common/application/gamebook/sample"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkfour/internal/application"
)

// Books are notebooks in memory; they fail with Err while it is set.
type Books struct {
	Of  map[int]ink.Book
	Err error
}

func (b *Books) Read(n int) (ink.Book, error) { return b.Of[n], b.Err }

func (b *Books) Write(n int, of ink.Book) error {
	if b.Err == nil {
		b.Of[n] = of
	}
	return b.Err
}

func (b *Books) Remove(n int) error {
	if b.Err == nil {
		delete(b.Of, n)
	}
	return b.Err
}

// Kit is a desk with all it stands on.
type Kit struct {
	*application.Desk
	Games *memory.Games[application.Set]
	State *memory.Kept[application.State]
	Books *Books
	Clock *memory.Clock
	seeds uint64
}

// New is a kit of an app started for the first time.
func New() *Kit {
	k := &Kit{Games: &memory.Games[application.Set]{}, State: &memory.Kept[application.State]{}, Books: &Books{Of: map[int]ink.Book{}}, Clock: memory.NewClock()}
	k.Restart()
	return k
}

// Restart is the app killed and started again.
func (k *Kit) Restart() {
	k.Desk = application.Open(application.Deps{
		Games: k.Games, State: k.State, Books: k.Books, Now: k.Clock.Now, Log: log.New(io.Discard, "", 0),
		Seed: func() uint64 { k.seeds++; return k.seeds/2 + 1 }, // odd and even in turn for each second one
	})
}

// Drops makes moves given as text, a tap to look and a tap to drop each.
func (k *Kit) Drops(text string) {
	for _, c := range text {
		for range 2 {
			if k.Page() != application.Trying || k.Table().Ghost < 0 {
				k.Do(application.Column, int(c-'1'))
			}
			if k.Page() == application.Trying {
				break
			}
		}
	}
}

// Last is the game saved last.
func (k *Kit) Last() application.Game { return k.Games.Kept[len(k.Games.Kept)-1] }

// Text is the moves of the last game.
func (k *Kit) Text() (s string) {
	for _, m := range k.Last().Moves {
		s += m.Text
	}
	return s
}

// Chooses taps through the page of a new game and starts it.
func (k *Kit) Chooses(taps ...[2]int) {
	k.Do(application.GoNew, 0)
	for _, t := range taps {
		k.Do(application.Act(t[0]), t[1])
	}
	k.Do(application.Start, 0)
}

// Tap is one tap for Chooses.
func Tap(a application.Act, at int) [2]int { return [2]int{int(a), at} }

// Thinks has the computer make the move it has to make.
func (k *Kit) Thinks() error {
	j, _ := k.Job()
	column, err := application.NewThinker(k.Clock.Now).Think(j, new(atomic.Bool).Load)
	k.Took(j, column, err)
	return err
}

// Passes moves the clock on, the app looking at it as often as it asks to.
func (k *Kit) Passes(d time.Duration) {
	for d > 0 {
		wait := k.Clocked()
		if wait == 0 || wait > d {
			k.Clock.Pass(d)
			return
		}
		k.Clock.Pass(wait)
		k.Tick()
		d -= wait
	}
}

// Ends are how the last game ended.
func (k *Kit) Ends() played.End {
	if g := k.Last(); g.Over() {
		return *g.End
	}
	return played.End{Winner: -9}
}
