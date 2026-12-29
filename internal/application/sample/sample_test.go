package sample

import (
	"errors"
	"testing"
	"time"

	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"

	"inkfour/internal/application"
)

func TestTheKitPlaysAGame(t *testing.T) {
	t.Parallel()
	k := New()
	k.Chooses(Tap(application.SetClock, int(gameclock.Total)))
	k.Drops("44")
	k.Passes(time.Second)
	k.Passes(time.Minute)
	if k.Text() != "44" || k.Ends().Winner >= 0 || k.Table().Board.Over() {
		t.Errorf("%q, %v", k.Text(), k.Ends())
	}
	k.Do(application.Resign, 0)
	k.Do(application.Yes, 0)
	if k.Ends().Winner < 0 {
		t.Error("nobody won a game given up")
	}
}

func TestTheKitTriesMovesAndThinks(t *testing.T) {
	t.Parallel()
	k := New()
	k.Chooses(Tap(application.SeatMachine, 1), Tap(application.SetKind, 0))
	k.Drops("4")
	if err := k.Thinks(); err != nil || len(k.Text()) != 2 {
		t.Errorf("%q, %v", k.Text(), err)
	}
	k.Do(application.TryMove, 0)
	k.Drops("12")
	if n := len(k.Table().Board.Moves); n != 4 {
		t.Errorf("%d moves in the branch", n)
	}
	k.Restart()
	if k.Page() != application.Play {
		t.Errorf("opened again at page %v", k.Page())
	}
}

func TestTheBooksOfTheKit(t *testing.T) {
	t.Parallel()
	b := &Books{Of: map[int]ink.Book{}}
	if err := b.Write(1, ink.Book{}); err != nil || len(b.Of) != 1 {
		t.Error(err, len(b.Of))
	}
	b.Err = errors.New("no room")
	if _, err := b.Read(1); err == nil || b.Write(2, ink.Book{}) == nil || b.Remove(1) == nil || len(b.Of) != 1 {
		t.Error("a store that fails did not")
	}
	b.Err = nil
	if err := b.Remove(1); err != nil || len(b.Of) != 0 {
		t.Error(err, len(b.Of))
	}
}
