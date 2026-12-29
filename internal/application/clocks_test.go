package application_test

import (
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"

	. "inkfour/internal/application"
	"inkfour/internal/application/sample"
)

func TestClocks(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap(SetClock, int(gameclock.Total)))
	k.Do(Column, 3)
	k.Clock.Pass(20 * time.Second)
	k.Do(Column, 3)
	if c := k.Table().Plates; c[0].Clock != "9:40" || c[1].Clock != "10:00" {
		t.Errorf("the clocks show %s and %s", c[0].Clock, c[1].Clock)
	}
	k.Clock.Pass(10 * time.Second)
	if k.Tick() {
		t.Error("more than the clock changed")
	}
	k.Do(gamedesk.Pause, 0)
	k.Clock.Pass(time.Hour)
	k.Do(Column, 1)
	if v := k.Table(); !v.Covered || v.Plates[1].Clock != "9:50" || v.Said != "The clocks are stopped. The board is covered." {
		t.Errorf("paused: %+v", v)
	}
	k.Do(gamedesk.Resume, 0)
	k.Do(gamedesk.GoHome, 0)
	k.Clock.Pass(time.Hour)
	k.Do(gamedesk.GoOn, 0)
	if c := k.Table().Plates[1].Clock; c != "9:50" {
		t.Errorf("left for a while it shows %s", c)
	}
	k.Do(gamedesk.Resume, 0)
	k.Clock.Pass(time.Hour) // asleep
	if !k.Tick() || k.Table().Beside == "" || k.Table().Plates[1].Clock != "9:50" {
		t.Errorf("after a sleep: %+v", k.Table())
	}
	k.Do(gamedesk.Resume, 0)
	k.Restart()
	if v := k.Table(); !v.Covered || v.Beside == "" {
		t.Errorf("killed with a clock running: %+v", v)
	}
	k.Do(gamedesk.Resume, 0)
	k.Clock.Pass(10 * time.Second)
	k.Games.Err = errDisk
	k.Clock.Pass(time.Hour)
	if !k.Tick() || k.Note() == "" {
		t.Error("a pause that is not saved goes unsaid")
	}
	k.Do(gamedesk.GoHome, 0)
	if k.Note() == "" {
		t.Error("a game left that is not saved goes unsaid")
	}
}

func TestTimeRunsOut(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap(SetClock, int(gameclock.Move)))
	k.Do(Column, 3)
	k.Clock.Pass(30 * time.Second)
	k.Do(Column, 3)
	says(t, k, "Player 2 wins: Player 1 ran out of time.")
	k.Do(gamedesk.Rematch, 0)
	k.Do(gamedesk.TryMove, 0)
	k.Drops("4")
	k.Passes(time.Minute)
	says(t, k, "The game ended while you tried moves")
	k.Chooses(tap(SetClock, 0))
	k.Do(gamedesk.Pause, 0)
	if v := k.Table(); v.Said != "The board is covered." || k.Clocked() != 0 {
		t.Errorf("paused with no clock: %q", v.Said)
	}
	k.Do(gamedesk.GoHome, 0)
	if k.Clocked() != 0 {
		t.Error("a clock runs on the front page")
	}
	k.Do(Column, 3) // on no game
}

func TestThePageTurnsToWhoeverMoves(t *testing.T) {
	t.Parallel()
	k := sample.New()
	if k.Turned() {
		t.Error("the front page is turned")
	}
	k.Chooses()
	k.Do(gamedesk.SetTurning, 1)
	if k.Turned() {
		t.Error("turned for the first")
	}
	k.Drops("4")
	if !k.Turned() {
		t.Error("not turned for the second")
	}
	k.Do(gamedesk.Pause, 0)
	if k.Turned() {
		t.Error("turned while paused")
	}
}

// The corner menu shows over a game without costing whoever moves any time; a question that waits stays waiting.
func TestAnotherScreenOverAGame(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Stands(true) // with no game open there is nothing to stand
	k.Chooses(tap(SetClock, int(gameclock.Total)))
	k.Stands(true)
	if k.Clocked() != 0 {
		t.Error("the clock runs under the menu")
	}
	if k.Stands(false); k.Clocked() == 0 {
		t.Error("the clock did not go on")
	}
	k.Do(gamedesk.Resign, 0)
	if k.Stands(false); k.Clocked() != 0 {
		t.Error("the clock runs while a question waits")
	}
}
