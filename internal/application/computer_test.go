package application_test

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/gameclock"

	. "inkfour/internal/application"
	"inkfour/internal/application/sample"
	"inkfour/internal/domain/search"
)

func against(level search.Level, taps ...kit.Tap) *sample.Kit {
	k := sample.New()
	k.Chooses(append([]kit.Tap{tap(gamedesk.SeatMachine, 1), tap(gamedesk.SeatLevel, int(search.Levels)+int(level))}, taps...)...)
	return k
}

// FR-066 to FR-068.
func TestAnswersThatComeLateOrFail(t *testing.T) {
	t.Parallel()
	k := against(search.Beginner)
	if _, ok := k.Job(); ok {
		t.Fatal("the computer moves in the other's turn")
	}
	k.Drops("4")
	says(t, k, "The computer is thinking.")
	has(t, k, true, gamedesk.MoveNow, gamedesk.TakeBack)
	has(t, k, false, gamedesk.TryMove)
	k.Do(Column, 3)
	old, _ := k.Job()
	k.Do(gamedesk.TakeBack, 0)
	k.Took(old, 2, nil)
	text(t, k, "")
	k.Drops("5")
	k.Took(old, 2, nil)
	text(t, k, "5")
	now, _ := k.Job()
	k.Took(now, 0, errDisk)
	says(t, k, "could not find a move")
	if _, ok := k.Job(); ok {
		t.Error("it goes on after a fault")
	}
	k.Do(gamedesk.TryAgain, 0)
	k.Took(now, 2, nil)
	text(t, k, "5")
	next, ok := k.Job()
	if !ok {
		t.Fatal("it does not try again")
	}
	k.Took(next, 99, nil)
	says(t, k, "could not be saved")
	k.Took(next, 2, nil)
	text(t, k, "53")
	k.Do(gamedesk.Resign, 0)
	says(t, k, "Computer then wins")
	k.Do(gamedesk.Yes, 0)
	if key := k.Table().Key; k.Ends().Winner != 1 || !strings.Contains(key, "change no rating") {
		t.Errorf("resigned: %+v, %q", k.Ends(), key)
	}
	k.Drops("4")
	k.Do(gamedesk.Rematch, 0)
	if k.Table().Plates[1].Under != "Beginner" {
		t.Error("the plate does not say how well it plays")
	}
	k.Do(gamedesk.Resign, 0)
	if _, ok := k.Job(); ok {
		t.Error("it thinks while something is asked")
	}
}

// FR-069 and FR-061: the same seed gives the same game, all of it legal.
func TestTheSameGameAgain(t *testing.T) {
	t.Parallel()
	plays := func() string {
		k := against(search.Beginner)
		for range 30 {
			if k.Last().Over() {
				break
			}
			for c := range 7 {
				if k.Table().Board.Refuses((c*3+1)%7) == nil {
					k.Drops(string(rune('1' + (c*3+1)%7)))
					break
				}
			}
			if _, ok := k.Job(); ok {
				if err := k.Thinks(); err != nil {
					t.Fatal(err)
				}
			}
		}
		if g := k.Last(); !g.Over() || Check(g) != nil || g.Set.Solver != search.Version || g.Seed == 0 {
			t.Errorf("the game is %+v", g)
		}
		return k.Text()
	}
	if one, two := plays(), plays(); one != two {
		t.Errorf("%s, then %s", one, two)
	}
}

// The time for a move is that of its level and never most of what its clock has left.
func TestTheTimeAMoveHas(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		taps []kit.Tap
		want time.Duration
	}{
		{nil, 12 * time.Second},
		{[]kit.Tap{tap(SetClock, int(gameclock.Move)), tap(SetBase, 0), tap(SetBase, 0), tap(SetBase, 0)}, 5 * time.Second},
		{[]kit.Tap{tap(SetClock, int(gameclock.Total)), tap(SetBase, 0), tap(SetBase, 0), tap(SetBase, 0), tap(SetBase, 0)}, time.Minute / 8},
	} {
		k := against(search.Expert, c.taps...)
		k.Drops("4")
		j, _ := k.Job()
		if j.Within != c.want {
			t.Errorf("%v has %v, want %v", c.taps, j.Within, c.want)
		}
		began := k.Clock.Now()
		at, err := NewThinker(func() time.Time { k.Clock.Pass(50 * time.Millisecond); return k.Clock.Now() }).Think(j, func() bool { return false })
		if took := k.Clock.Now().Sub(began); err != nil || at < 0 || took > j.Within+time.Second {
			t.Errorf("column %d after %v, %v", at, took, err)
		}
	}
}

func TestAThoughtIsHaltedAndFaultsAreAnswered(t *testing.T) {
	t.Parallel()
	k := against(search.Expert)
	k.Drops("4")
	j, _ := k.Job()
	thinker := NewThinker(k.Clock.Now)
	if at, err := thinker.Think(j, func() bool { return true }); err != nil || at != 3 {
		t.Errorf("halted at once: column %d, %v", at, err)
	}
	if _, err := thinker.Think(j, func() bool { panic("a fault") }); err == nil {
		t.Error("a fault is not answered")
	}
	for _, bad := range []string{"x", "4444444"} {
		if _, err := thinker.Think(j.After(bad), nil); err == nil {
			t.Errorf("%s is searched", bad)
		}
	}
}
