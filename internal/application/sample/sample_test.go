package sample

import (
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/gameclock"

	"inkfour/internal/application"
)

func TestTheKitPlaysAGame(t *testing.T) {
	t.Parallel()
	k := New()
	k.Chooses(tap.On(application.SetClock, int(gameclock.Total)))
	k.Drops("44")
	k.Passes(time.Second)
	k.Passes(time.Minute)
	if k.Text() != "44" || k.Ends().Winner >= 0 || k.Table().Board.Over() {
		t.Errorf("%q, %v", k.Text(), k.Ends())
	}
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0)
	if k.Ends().Winner < 0 {
		t.Error("nobody won a game given up")
	}
}

func TestTheKitTriesMovesAndThinks(t *testing.T) {
	t.Parallel()
	k := New()
	k.Chooses(tap.On(gamedesk.SeatMachine, 1), tap.On(application.SetKind, 0))
	k.Drops("4")
	if err := k.Thinks(); err != nil || len(k.Text()) != 2 {
		t.Errorf("%q, %v", k.Text(), err)
	}
	k.Do(gamedesk.TryMove, 0)
	k.Drops("12")
	if n := len(k.Table().Board.Moves); n != 4 {
		t.Errorf("%d moves in the branch", n)
	}
	k.Restart()
	if k.Page() != gamedesk.Play {
		t.Errorf("opened again at page %v", k.Page())
	}
}
