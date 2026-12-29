package application_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	. "inkfour/internal/application"
	"inkfour/internal/application/sample"
)

var (
	tap     = kit.On
	errDisk = errors.New("no room")
)

func says(t *testing.T, k *sample.Kit, want string) {
	t.Helper()
	if got := k.Table().Said; !strings.Contains(got, want) {
		t.Errorf("the page says %q, not %q", got, want)
	}
}

func text(t *testing.T, k *sample.Kit, want string) {
	t.Helper()
	if k.Text() != want {
		t.Errorf("the game is %q, not %q", k.Text(), want)
	}
}

func has(t *testing.T, k *sample.Kit, want bool, acts ...gamedesk.Act) {
	t.Helper()
	v := k.Table()
	for _, a := range acts {
		found := false
		for _, o := range v.Tools {
			found = found || o == a
		}
		for _, b := range v.Buttons {
			found = found || b.Act == a
		}
		if found != want {
			t.Errorf("act %d is on the page: %v", a, found)
		}
	}
}

// FR-042, FR-043, FR-005 and FR-002.
func TestLookingAndDropping(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	writes := k.Games.Writes
	k.Do(Column, 3)
	k.Do(Column, 4)
	if v := k.Table(); v.Ghost != 4 || k.Games.Writes != writes || len(v.Board.Moves) != 0 {
		t.Fatalf("after two looks: ghost %d, %d moves", v.Ghost, len(v.Board.Moves))
	}
	says(t, k, "Tap column 5 again")
	k.Do(Column, 4)
	text(t, k, "5")
	k.Restart()
	if k.Page() != gamedesk.Play || len(k.Table().Board.Moves) != 1 {
		t.Error("the game is not back after a restart")
	}
	k.Do(gamedesk.GoNew, 0)
	k.Do(LookFirst, 0)
	k.Do(gamedesk.Start, 0)
	says(t, k, "Tap a column to drop")
	k.Do(Column, 3)
	text(t, k, "4")
}

// FR-006 and FR-009.
func TestDropsThatDoNotHappen(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Drops("444444")
	k.Do(Column, 3)
	says(t, k, "Column 4 is full")
	k.Do(Column, 9)
	k.Games.Err = errDisk
	k.Drops("5")
	says(t, k, "could not be saved")
	if v := k.Table(); len(v.Board.Moves) != 6 || v.Ghost >= 0 {
		t.Errorf("%d counters after a failed save", len(v.Board.Moves))
	}
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0)
	says(t, k, "could not be saved")
	k.Do(gamedesk.Delete, 0)
	k.Do(gamedesk.Yes, 0)
	says(t, k, "could not be saved")
	k.Chooses()
	if k.Page() != gamedesk.New || k.Note() == "" {
		t.Error("a game that cannot be saved starts")
	}
	k.Games.Err = nil
	k.State.Err = errDisk
	k.Do(gamedesk.GoHome, 0)
	if k.Note() == "" {
		t.Error("nothing says that choices are not kept")
	}
}

// FR-045, FR-048, FR-049, FR-058 and FR-027.
func TestHowGamesEnd(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Drops("34211432145364")
	says(t, k, "Player 2 wins with two lines")
	k.Do(Column, 0)
	if v := k.Table(); v.Live || len(v.Board.Won()) != 2 || v.Plates[1].Tag != "won" || v.Plates[0].Tag != "" {
		t.Errorf("the end shows %+v", v.Plates)
	}
	for i := range 2 {
		k.Do(gamedesk.Rematch, 0)
		if g := k.Last(); g.Starter != 1-i || len(g.Moves) != 0 {
			t.Errorf("game %d has seat %d first", i+2, g.Starter)
		}
	}
	k.Drops("12123")
	k.Do(gamedesk.Resign, 0)
	says(t, k, "Player 1 then wins")
	k.Do(gamedesk.No, 0)
	text(t, k, "12123")
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0)
	says(t, k, "Player 1 wins: Player 2 resigned.")
	k.Do(gamedesk.Rematch, 0)
	k.Drops("174166227341672362665415453424277135575133")
	says(t, k, "A draw")
	k.Do(gamedesk.Rematch, 0)
	k.Drops("2131475")
	if s := k.Table().Said; s != "Player 1 wins." {
		t.Errorf("a win with one line: %q", s)
	}
}

// FR-075 to FR-077 and FR-081.
func TestTakingBack(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap(SetClock, int(gameclock.Total)))
	has(t, k, false, gamedesk.TakeBack)
	k.Do(gamedesk.TakeBack, 0)
	k.Drops("4")
	k.Clock.Pass(20 * time.Second)
	k.Drops("4")
	k.Do(gamedesk.TakeBack, 0)
	says(t, k, "Player 2 asks to take back")
	k.Clock.Pass(time.Hour)
	if k.Clocked() != 0 {
		t.Error("the clock runs while it is asked")
	}
	k.Do(gamedesk.No, 0)
	text(t, k, "44")
	k.Do(gamedesk.TakeBack, 0)
	k.Do(gamedesk.Yes, 0)
	text(t, k, "4")
	if c := k.Table().Plates[1].Clock; c != "10:00" {
		t.Errorf("the clock is back at %s", c)
	}

	k.Chooses(tap(SetClock, 0), tap(gamedesk.SeatMachine, 1))
	for range 2 {
		k.Drops("4")
		if err := k.Thinks(); err != nil {
			t.Fatal(err)
		}
	}
	before := k.Text()
	k.Do(gamedesk.TakeBack, 0)
	text(t, k, before[:2])
	k.Chooses(tap(SetStarts, 1)) // the computer first
	k.Do(gamedesk.TakeBack, 0)
	has(t, k, false, gamedesk.TakeBack)

	k.Chooses(tap(gamedesk.SeatNamed, 1), tap(SetKind, int(Rated)))
	k.Drops("4")
	has(t, k, false, gamedesk.TakeBack, gamedesk.TryMove)
	if acts, labels := k.Extras(); len(acts) != 2 || labels[0] != "Make this game casual" {
		t.Errorf("the menu offers %q", labels)
	}
	k.Do(gamedesk.MakeCasual, 0)
	says(t, k, "Make this game casual?")
	k.Do(gamedesk.Yes, 0)
	has(t, k, true, gamedesk.TakeBack, gamedesk.TryMove)
}

// FR-078 to FR-080.
func TestTryingMoves(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap(SetClock, int(gameclock.Total)))
	k.Drops("4")
	saved, writes := k.Last(), k.Games.Writes
	k.Do(gamedesk.TryMove, 0)
	has(t, k, false, gamedesk.PlayTried, gamedesk.TakeBack)
	k.Do(gamedesk.PlayTried, 0)
	k.Drops("345")
	k.Drops("111111111") // the column fills
	k.Do(gamedesk.TakeBack, 0)
	says(t, k, "stays at move 2")
	if v := k.Table(); !v.Trying || v.Board.Moves[1] != 2 {
		t.Errorf("trying shows %v", v.Board.Moves)
	}
	k.Do(gamedesk.LeaveTrying, 0)
	if k.Games.Writes != writes || len(k.Last().Moves) != len(saved.Moves) || k.Page() != gamedesk.Play {
		t.Error("trying moves changed the game")
	}
	k.Do(gamedesk.TryMove, 0)
	k.Drops("345")
	k.Do(gamedesk.PlayTried, 0)
	text(t, k, "43")
	k.Do(gamedesk.TryMove, 0)
	k.Drops("4")
	k.Restart()
	if k.Page() != gamedesk.Play || !k.Table().Covered {
		t.Error("a restart leaves the branch open")
	}
	k.Do(gamedesk.Resume, 0)
	k.Do(gamedesk.TryMove, 0)
	k.Drops("4")
	k.Do(gamedesk.TakeBack, 0)
	k.Drops("4")
	for range 300 { // touched now and then until its time is up
		k.Passes(4 * time.Minute)
		k.Do(Column, 4)
	}
	if k.Ends().Reason != played.TimeUp || k.Page() != gamedesk.Play || k.Clocked() != 0 {
		t.Errorf("the time ended it as %+v", k.Ends())
	}
	k.Do(gamedesk.PlayTried, 0)
	k.Chooses(tap(gamedesk.SeatGuest, 0), tap(gamedesk.SeatGuest, 1), tap(SetClock, 0))
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0)
	if v := k.Table(); v.Key != "Casual: no rating changed." || v.Plates[1].Name.Typed != "Guest" {
		t.Errorf("resigned before a move: %q", v.Key)
	}
}

// A branch won stops there; one whose game went on plays nothing (FR-080).
func TestABranchThatIsOver(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Drops("21314")
	k.Do(gamedesk.TryMove, 0)
	k.Drops("7")
	if v := k.Table(); !v.Live {
		t.Error("nothing is won yet")
	}
	k.Drops("5")
	if v := k.Table(); v.Live || len(v.Board.Won()) == 0 {
		t.Error("the branch goes on after a win")
	}
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0) // as though the game had ended meanwhile
	k.Do(gamedesk.PlayTried, 0)
	if k.Ends().Reason != played.Resigned || len(k.Last().Moves) != 5 {
		t.Error("a move is played after the end")
	}
}

// FR-086 to FR-090 and FR-050.
// FR-047.
// FR-103 and FR-097.
func TestMatchesAndGamesGivenUp(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap(SetKind, int(Match)))
	first := k.Last()
	if !strings.Contains(k.Table().Key, "Game 1 of the match") {
		k.Drops("2")
		if !strings.Contains(k.Table().Key, "Game 1 of the match") {
			t.Errorf("the key is %q", k.Table().Key)
		}
		k.Drops("131475")
	}
	if k.Again() != "Second game" {
		t.Errorf("then comes %q", k.Again())
	}
	k.Do(gamedesk.Rematch, 0)
	if g := k.Last(); g.Second != first.ID || g.Starter != 1-first.Starter {
		t.Errorf("the second game is %+v", g)
	}
	k.Drops("1")
	if !strings.Contains(k.Table().Key, "Game 2 of the match") {
		t.Errorf("the key is %q", k.Table().Key)
	}
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0)
	if k.Again() != "Rematch" {
		t.Errorf("then comes %q", k.Again())
	}
	kept := len(k.Games.Kept)
	k.Chooses(tap(SetKind, int(Casual)))
	k.Books.Err = errDisk
	k.Do(gamedesk.Delete, 0)
	says(t, k, "Delete this game?")
	k.Do(gamedesk.Yes, 0)
	if len(k.Games.Kept) != kept || k.Page() != gamedesk.Front {
		t.Error("a game given up is kept")
	}
	if acts, _ := k.Extras(); acts != nil {
		t.Error("the menu offers a game's acts on the front page")
	}
}
