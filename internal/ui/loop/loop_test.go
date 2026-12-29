package loop

import (
	"errors"
	"image"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/gamepage"

	"inkfour/internal/application"
	"inkfour/internal/application/sample"
)

func rows(size image.Point, n int) []image.Rectangle { return gamepage.MenuRows(size, n) }

var tap = sample.Tap

const (
	plain = 4 // rows of the menu with nothing of a game's own
	about = 1
)

func begins(t *testing.T, taps ...[2]int) *rig {
	r := newRig(t)
	r.kit.Chooses(taps...)
	return r
}

// FR-046: what a drop changes is shown again, the rest of the page is left alone.
func TestADropShowsOnlyWhatChanged(t *testing.T) {
	t.Parallel()
	r := begins(t).starts()
	r.drops(3)
	s := r.sees("parts", func(s seen) bool { return s.moves == 1 && len(s.parts) > 0 })
	if s.whole != 1 {
		t.Errorf("%d whole frames for one drop", s.whole)
	}
	for _, p := range s.parts {
		if p.Dx()*p.Dy() > s.size.X*s.size.Y*2/3 {
			t.Errorf("a drop shows %v again", p)
		}
	}
	r.panel.Tap(image.Pt(1, 1)) // nothing is there
	r.panel.Turn(t, surface.Portrait)
	r.sees("the page upright", func(s seen) bool { return s.whole == 2 && s.size.X < s.size.Y })
	r.drops(3)
}

func TestTheMenu(t *testing.T) {
	t.Parallel()
	r := begins(t, tap(application.SetClock, int(gameclock.Total))).starts()
	r.sees("the clock", func(seen) bool { return r.holds.Held() == 1 })
	n := r.panel.now().whole
	r.taps(application.Menu, 0)
	s := r.sees("the menu", func(s seen) bool { return s.whole > n })
	testkit.Eventually(t, "the clock standing", func() bool { return r.holds.Held() == 0 })
	r.panel.Tap(middle(rows(s.size, plain+1)[0])) // Back
	testkit.Eventually(t, "the clock going on", func() bool { return r.holds.Held() == 1 })
	r.menu(1, plain+1) // Delete this game, which the menu of a game that goes on has
	r.sees("the question", func(s seen) bool { return s.said == "Delete this game?" })
	r.taps(application.Yes, 0)
	r.sees("the front page", func(s seen) bool { return s.page == application.Front })
	r.menu(plain-1, plain)
	testkit.Stopped(t, r.done)
	if !r.log.Says("closed from the menu") {
		t.Error("closing was not logged")
	}
}

func TestAboutAndTheEndOfTheRun(t *testing.T) {
	t.Parallel()
	r := newRig(t).starts()
	n := r.panel.now().whole
	r.menu(about, plain)
	r.sees("About", func(s seen) bool { return s.whole == n+2 })
	r.panel.Tap(middle(r.panel.of.painters.For(surface.Landscape).Menu(nil, nil).Shared().AboutBack))
	s := r.sees("the menu again", func(s seen) bool { return s.whole == n+3 })
	r.panel.Tap(middle(rows(s.size, plain)[about+1]))
	r.sees("the licence", func(s seen) bool { return s.whole == n+4 })
	r.panel.Close()
	testkit.Stopped(t, r.done)
}

// FR-047: a page turned to the second player, whose taps and menu are turned with it.
func TestThePageTurnedToTheMover(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.kit.Do(application.SetTurning, 1)
	r.kit.Chooses()
	r.starts()
	r.drops(0)
	r.sees("the page turned", func(s seen) bool { return s.turned })
	r.menu(0, plain+1)
	r.menu(about+1, plain+1)
	s := r.sees("About", func(s seen) bool { return s.whole >= 5 })
	g := r.panel.of.painters.For(surface.Landscape).Menu(nil, nil).Shared()
	r.panel.Tap(opposite(middle(g.AboutBack), s.size))
	r.sees("the menu again", func(s seen) bool { return s.whole >= 6 })
	r.panel.Tap(r.at(s, middle(rows(s.size, plain+1)[about+2])))
	r.sees("the licence", func(s seen) bool { return s.whole >= 7 })
	r.panel.Tap(opposite(middle(g.StoryBack), s.size))
	r.sees("the menu once more", func(s seen) bool { return s.whole >= 8 })
	r.panel.Tap(r.at(s, middle(rows(s.size, plain+1)[0])))
	r.drops(0)
	if s := r.sees("the second move", func(s seen) bool { return s.moves == 2 }); s.turned {
		t.Error("the page stayed turned for the first player")
	}
}

// FR-088, FR-089 and FR-086: the clock is looked at as often as it asks to be and the tablet stays awake.
func TestThePaceOfAClock(t *testing.T) {
	t.Parallel()
	r := begins(t, tap(application.SetClock, int(gameclock.Total))).starts()
	testkit.Eventually(t, "a hold", func() bool { return r.holds.Held() == 1 })
	if d := time.Duration(r.waits.Load()); d != 10*time.Second {
		t.Errorf("looks again after %v", d)
	}
	r.kit.Clock.Pass(10 * time.Second)
	r.due <- time.Time{}
	s := r.sees("the clock's figure", func(s seen) bool { return len(s.parts) > 0 })
	if len(s.parts) != 1 || s.parts[0].Dx() > 200 || s.whole != 1 {
		t.Errorf("a tick shows %v again, with %d whole frames", s.parts, s.whole)
	}
	r.kit.Clock.Pass(6 * time.Minute)
	r.due <- time.Time{}
	r.box(application.Resume, 0)
	testkit.Eventually(t, "the tablet let go", func() bool { return r.holds.Held() == 0 })
}

var machine = [][2]int{tap(application.SeatMachine, 1), tap(application.SetKind, 0)}

func TestTheComputerAnswers(t *testing.T) {
	t.Parallel()
	r := begins(t, machine...).starts()
	r.taps(application.Column, 3)
	r.sees("where it goes", func(s seen) bool { return strings.HasPrefix(s.said, "Tap column 4") })
	r.taps(application.Column, 3)
	r.sees("both moves", func(s seen) bool { return s.moves == 2 })
	testkit.Eventually(t, "the tablet let go", func() bool { return r.holds.Held() == 0 })
}

// slow thinks until it is halted and counts those that think at once.
type slow struct{ now, most, began atomic.Int32 }

func (s *slow) think(_ application.Job, halted func() bool) (int, error) {
	s.began.Add(1)
	s.most.Store(max(s.most.Load(), s.now.Add(1)))
	defer s.now.Add(-1)
	for !halted() {
		time.Sleep(time.Millisecond)
	}
	return 5, nil
}

// FR-066 and FR-067: Move now has the best so far; a search no one waits for ends before another begins.
func TestASearchIsHalted(t *testing.T) {
	t.Parallel()
	r, s := begins(t, append(machine, tap(application.SetStarts, 1))...), &slow{}
	r.think = s.think
	r.starts()
	r.taps(application.MoveNow, 0)
	r.sees("its move", func(s seen) bool { return s.moves == 1 })
	r.drops(0)
	r.sees("the computer thinking", func(s seen) bool { return s.said == "The computer is thinking." })
	r.taps(application.GoHome, 0)
	r.sees("the front page", func(s seen) bool { return s.page == application.Front })
	r.taps(application.GoOn, 0)
	r.sees("the game", func(s seen) bool { return s.page == application.Play && s.moves == 2 })
	testkit.Eventually(t, "a third search", func() bool { return s.began.Load() == 3 })
	r.ends()
	if s.now.Load() != 0 || s.most.Load() != 1 {
		t.Errorf("%d searches go on, %d went at once", s.now.Load(), s.most.Load())
	}
}

func TestASearchThatFailed(t *testing.T) {
	t.Parallel()
	r := begins(t, append(machine, tap(application.SetStarts, 1))...)
	r.think = func(application.Job, func() bool) (int, error) { return 0, errors.New("lost") }
	r.starts()
	r.sees("words that say so", func(s seen) bool { return strings.Contains(s.said, "could not find a move") })
	r.taps(application.TryAgain, 0)
}

// FR-015: a name by hand, which the plate shows once the pen is away.
func TestANameIsWritten(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.kit.Do(application.AddPlayer, 0)
	r.starts()
	r.panel.Stroke(surface.Nib{Pressure: 1}, image.Pt(500, 400), image.Pt(700, 450), image.Pt(900, 400))
	r.sees("the stroke", func(s seen) bool { return len(s.parts) > 0 && s.name })
	n := len(r.panel.now().parts)
	r.due <- time.Time{}
	r.sees("the name on the plate", func(s seen) bool { return len(s.parts) > n })
	r.box(application.ClearName, 0)
	at := middle(r.box(application.KeepName, 0))
	r.panel.Stroke(surface.Nib{Pressure: 1}, at, at) // the pen taps outside the box
	r.sees("the players", func(s seen) bool { return s.page == application.Players })
	if r.ends(); len(r.kit.Games.People) != 3 || r.kit.Games.People[2].Name.Empty() {
		t.Errorf("%d players are kept", len(r.kit.Games.People))
	}
}

func TestANameIsTyped(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.kit.Do(application.AddPlayer, 0)
	r.starts()
	r.taps(application.TypeName, 0)
	r.taps(application.Key, 0)
	r.sees("a letter", func(s seen) bool { return s.name })
}

func TestNotesOnAGame(t *testing.T) {
	t.Parallel()
	r := begins(t)
	r.kit.Drops("1122334")
	r.starts()
	n := r.panel.now().whole
	r.taps(application.Notes, 0)
	r.sees("the notes", func(s seen) bool { return s.whole > n })
	r.panel.Stroke(surface.Nib{Pressure: 1}, image.Pt(500, 700), image.Pt(700, 750))
	r.sees("the stroke", func(s seen) bool { return len(s.parts) > 0 })
	r.ends()
	if len(r.kit.Books.Of) != 1 {
		t.Error("the notes were not kept")
	}
}

// A fault is told on a page whose corner still opens the menu; nothing draws over it.
func TestAFaultIsTold(t *testing.T) {
	t.Parallel()
	r := begins(t, tap(application.SetTurning, 0)).starts()
	r.panel.boom.Store(true)
	r.taps(application.Column, 3)
	s := r.sees("the fault", func(s seen) bool { return s.fault && s.whole == 2 })
	if !r.log.Says("panic: a bug") || len(s.spots) != 1 {
		t.Errorf("%d places answer on a page that says so", len(s.spots))
	}
	r.menu(0, plain+1)
	r.sees("the game again", func(s seen) bool { return !s.fault && s.whole == 4 })
	r.panel.fails.Store(true)
	r.taps(application.Column, 4)
	testkit.Eventually(t, "a line of the log", func() bool { return r.log.Says("showing a part") })
}

// NFR-AWAKE-001: closed from the notes' own menu too, while the notes are kept.
func TestClosedFromTheNotes(t *testing.T) {
	t.Parallel()
	r := begins(t)
	r.kit.Drops("1122334")
	r.starts()
	r.taps(application.Notes, 0)
	s := r.sees("the notes", func(s seen) bool { return s.whole == 2 })
	g := r.panel.of.painters.For(surface.Landscape).Notes().Geometry()
	r.panel.Tap(middle(g.Menu))
	r.sees("the menu", func(s seen) bool { return s.whole == 3 })
	r.panel.Tap(middle(rows(s.size, plain)[plain-1]))
	testkit.Stopped(t, r.done)
}

func TestWhereFramesDiffer(t *testing.T) {
	t.Parallel()
	was, is := image.NewRGBA(image.Rect(0, 0, 200, 200)), image.NewRGBA(image.Rect(0, 0, 200, 200))
	if got := changed(was, is); got != nil {
		t.Errorf("two that are the same differ at %v", got)
	}
	for _, p := range []image.Point{{0, 0}, {5, 3}, {199, 100}, {30, 101}} {
		is.Pix[is.PixOffset(p.X, p.Y)+2] = 1
	}
	got := changed(was, is)
	if len(got) != 2 || got[0] != image.Rect(0, 0, 6, 4) || got[1] != image.Rect(30, 100, 200, 102) {
		t.Errorf("they differ at %v", got)
	}
	turn(is)
	if is.Pix[is.PixOffset(199, 199)+2] != 1 || opposite(image.Pt(0, 0), is.Rect.Max) != image.Pt(199, 199) {
		t.Error("a frame was not turned")
	}
}
