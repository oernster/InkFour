package application_test

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"

	. "inkfour/internal/application"
	"inkfour/internal/application/sample"
	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

func on(of []gamedesk.Choice) string {
	for _, c := range of {
		if c.On {
			return c.Name.Typed
		}
	}
	return ""
}

// FR-055.
func TestWhatANewInstallOffers(t *testing.T) {
	t.Parallel()
	k := sample.New()
	if v := k.Front(); v.Open != nil || v.Games != "" || v.Players != "2 names, local ratings" {
		t.Errorf("the front page: %+v", v)
	}
	k.Do(gamedesk.GoNew, 0)
	v := k.Setup()
	if on(v.Seats[0].Who) != "Player 1" || on(v.Seats[1].Who) != "Player 2" || on(v.Sizes) != "7 x 6" || on(v.Starts) != "Player 1" ||
		on(v.Clocks) != "None" || on(v.Kinds) != "Casual" || v.Stands != "" || v.Straight || v.Base.Value != "" || v.Seats[0].Side != "Teal, with a ring" {
		t.Errorf("a new game offers %+v", v)
	}
	if v.Sizes[0].Under != "draw" || v.Sizes[3].Under != "first wins" {
		t.Error("what is known of the sizes is wrong")
	}
	k.Do(gamedesk.SeatMachine, 1)
	if l := k.Setup().Seats[1].Levels; len(l) != int(search.Levels) || on(l) != "Beginner" {
		t.Errorf("the levels are %+v", l)
	}
}

// FR-056.
func TestChanceStarts(t *testing.T) {
	t.Parallel()
	k, seen := sample.New(), map[int]bool{}
	for range 4 {
		k.Chooses(tap(SetStarts, 2))
		seen[k.Last().Starter] = true
	}
	if len(seen) != 2 {
		t.Errorf("by chance gave only %v", seen)
	}
}

// FR-057.
func TestGamesThatCannotStart(t *testing.T) {
	t.Parallel()
	for want, taps := range map[string][]kit.Tap{
		"computer plays one side": {tap(gamedesk.SeatMachine, 0), tap(gamedesk.SeatMachine, 1)},
		"guest cannot":            {tap(gamedesk.SeatGuest, 1), tap(SetKind, int(Rated))},
		"plays no rated":          {tap(gamedesk.SeatMachine, 0), tap(SetKind, int(Match))},
		"both sides":              {tap(gamedesk.SeatAnother, 1), tap(gamedesk.OpenPlayer, 1), tap(SetKind, int(Rated))},
	} {
		k := sample.New()
		k.Chooses(taps...)
		if s := k.Setup().Stands; !strings.Contains(s, want) || len(k.Games.Kept) != 0 || k.Page() != gamedesk.New {
			t.Errorf("%s: %q with %d games", want, s, len(k.Games.Kept))
		}
	}
}

// FR-085 with its choices.
func TestChoosingAClock(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(SetClock, int(gameclock.Delay))
	if v := k.Setup(); v.Base.Value != "10 min" || v.Extra.Value != "5 s" || !v.Base.Up || !v.Extra.Down {
		t.Errorf("a clock begins as %+v", v)
	}
	k.Do(SetExtra, 1)
	was := k.Setup()
	if k.Do(SetClock, int(gameclock.Move)); k.Setup().Each != "Each move" {
		t.Errorf("the figure is called %q", k.Setup().Each)
	}
	k.Do(SetClock, int(gameclock.Delay))
	k.Do(SetExtra, 1)
	if v := k.Setup(); v.Extra != was.Extra {
		t.Errorf("%+v", v)
	}
	for range 9 {
		k.Do(SetBase, 0)
	}
	if v := k.Setup(); v.Base.Value != "1 min" || v.Extra.Value != "10 s" || v.Base.Down || !v.Base.Up || v.BaseNote == "" {
		t.Errorf("then %+v", v)
	}
	if v := k.Setup(); v.Each != "Each player" {
		t.Errorf("the figure is called %q", v.Each)
	}
	k.Do(SetSize, 3)
	k.Do(gamedesk.Start, 0)
	if g := k.Last(); g.Clock != (gameclock.Setting{Kind: gameclock.Delay, Base: time.Minute, Extra: 10 * time.Second}) || g.Set.Size != four.Sizes[3] {
		t.Errorf("the game has %+v", g.Start)
	}
}

// The columns of a table of how games ended.
const (
	games = 0
	won   = 1
	lost  = 3
)

// FR-095, FR-098 to FR-102.
func TestPlayersAndTheirFigures(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap(SetKind, int(Rated)))
	k.Drops("2131475")
	if p := k.Table().Plates; p[0].Under != "rating 1216" || p[1].Under != "rating 1184" || !strings.Contains(k.Table().Key, "Both ratings changed") {
		t.Errorf("after a rated game: %+v", p)
	}
	k.Chooses(tap(SetKind, int(Casual)), tap(gamedesk.SeatMachine, 1))
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0)
	k.Chooses(tap(gamedesk.SeatGuest, 1))
	k.Drops("2131475")
	k.Do(gamedesk.GoPlayers, 0)
	if e := k.Everyone(4); len(e.Of) != 2 || e.Of[0].Rating != "1216" || e.Of[0].Rated != "1 rated" || e.Of[0].Played != "3 games: 2 won, 0 drawn, 1 lost" ||
		!strings.HasPrefix(e.Of[1].Played, "1 game:") || e.Pages != 1 {
		t.Errorf("the players are %+v", e)
	}
	k.Do(gamedesk.OpenPlayer, 1)
	v := k.Player()
	if v.Tables[0].Rows[0].Of[won] != 2 || v.Tables[0].Rows[2].Of[games] != 2 || v.Tables[1].Rows[0].Of[lost] != 1 || len(v.Ratings) != 2 || len(v.Buttons) != 4 || !strings.Contains(v.Says, "first player has the advantage") {
		t.Errorf("the first is %+v", v)
	}
	k.Do(OtherSize, 0)
	k.Do(OtherClock, 0)
	if v := k.Player(); v.Title != "Local rating, 8 x 7 with a clock" || v.Tables[0].Rows[2].Of[games] != 0 || len(v.Ratings) != 1 {
		t.Errorf("elsewhere the first is %+v", v)
	}
	k.Do(OtherSize, 0)
	if v := k.Player(); v.Buttons[1].Label != "Board: 5 x 4" || strings.Contains(v.Says, "advantage") {
		t.Errorf("on the smallest: %+v", v)
	}
	k.Do(gamedesk.TheirGames, 0)
	if g := k.Table; g == nil || k.Page() != gamedesk.Games || k.Desk.Games(8).Of != 3 {
		t.Error("their games are not listed")
	}
}

func TestNames(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoPlayers, 0)
	k.Do(gamedesk.AddPlayer, 0)
	k.Do(gamedesk.KeepName, 0)
	if k.Note() == "" || k.Page() != gamedesk.Naming {
		t.Error("a name of nothing is kept")
	}
	written := []ink.Stroke{ink.Drawn(ink.Fineliner, 0, []ink.Point{{X: 1, Y: 1, W: 2}, {X: 9, Y: 9, W: 2}})}
	k.Named(ink.Words{Strokes: written})
	if len(k.Jot().Strokes()) != 1 || k.Naming().Title != "Add a player" {
		t.Error("the pen does not go on in the name")
	}
	k.Games.Err = errDisk
	k.Do(gamedesk.KeepName, 0)
	if k.Note() == "" || k.Page() != gamedesk.Naming {
		t.Error("a name that is not saved goes unsaid")
	}
	k.Games.Err = nil
	k.Do(gamedesk.KeepName, 0)
	if of := k.Everyone(4).Of; len(of) != 3 || of[2].Played != "no games yet" || k.Page() != gamedesk.Players {
		t.Errorf("there are %+v", of)
	}
	// One written by hand is called by the colour of its counters in a sentence.
	k.Do(gamedesk.GoNew, 0)
	k.Do(gamedesk.SeatAnother, 1)
	if title := k.Everyone(4).Title; title != "Who plays cream?" {
		t.Errorf("a player is asked for as %q", title)
	}
	k.Do(gamedesk.OpenPlayer, 3)
	k.Do(gamedesk.Start, 0)
	k.Do(gamedesk.Resign, 0)
	says(t, k, "Resign? Cream then wins.")
	k.Do(gamedesk.No, 0)
	k.Do(gamedesk.GoGames, 0)
	k.Do(gamedesk.OpenGame, 1)
	k.Do(gamedesk.Delete, 0)
	k.Do(gamedesk.No, 0)
	k.Do(gamedesk.GoPlayers, 0)
	k.Do(gamedesk.OpenPlayer, 3)
	k.Do(gamedesk.Rename, 0)
	k.Do(gamedesk.TypeName, 0)
	for _, c := range "Ann" {
		k.Types(string(c), false)
	}
	k.Types("", true)
	if v := k.Naming(); v.Name.Typed != "An" || !v.Types || v.Title != "Change a name" {
		t.Errorf("typed: %+v", v)
	}
	k.Games.Err = errDisk
	k.Do(gamedesk.KeepName, 0)
	if k.Note() == "" {
		t.Error("a new name that is not saved goes unsaid")
	}
	k.Games.Err = nil
	k.Do(gamedesk.KeepName, 0)
	if k.Page() != gamedesk.Player || k.Player().Name.Typed != "An" {
		t.Errorf("the name is %+v", k.Player().Name)
	}
	k.Do(gamedesk.Rename, 0)
	k.Restart()
	if k.Page() != gamedesk.Players {
		t.Error("a name half written is open after a restart")
	}
}

func TestANameIsRubbedOut(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.AddPlayer, 0)
	k.Do(gamedesk.TypeName, 0)
	k.Types("A", false)
	if k.Do(gamedesk.ClearName, 0); !k.Naming().Name.Empty() || !k.Naming().Types {
		t.Errorf("%+v", k.Naming())
	}
}

// FR-104 to FR-106.
func TestTheListOfGames(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.AddPlayer, 0)
	k.Named(ink.Words{Strokes: []ink.Stroke{{}}})
	k.Do(gamedesk.KeepName, 0)
	k.Chooses()
	k.Drops("2131475") // won by 1
	k.Chooses(tap(SetKind, int(Rated)))
	k.Drops("174166227341672362665415453424277135575133")
	k.Chooses(tap(SetKind, int(Casual)), tap(gamedesk.SeatMachine, 0), tap(SetSize, 0), tap(SetStarts, 1))
	count := func(want int, none string, taps ...int) {
		t.Helper()
		k.Do(gamedesk.GoGames, 0)
		for _, by := range taps {
			k.Do(gamedesk.Narrow, by)
		}
		if v := k.Desk.Games(2); v.Of != want || v.None != none {
			t.Errorf("%v lists %d games, %q", taps, v.Of, v.None)
		}
	}
	const player, size, result, kind = 0, 1, 2, 3
	count(3, "")
	count(2, "", player)
	count(3, "", player, player)
	count(0, "No games with that player", player, player, player)
	count(3, "", player, player, player, player)
	count(1, "", size)
	count(0, "No drawn games on 8 x 7", result, result, result, size, size, size, size)
	count(1, "", result)
	count(2, "", result, result)
	count(1, "", result, result, result)
	count(3, "", result, result, result, result)
	count(1, "", player, result, result, result, result)
	count(1, "", player, player, result, result, result, result, result)
	count(3, "", player, result, result, result, result, player, player, player)
	count(2, "", kind)
	count(1, "", kind, kind)
	count(1, "", kind, kind, kind)
	count(0, "No won games against the computer with Player 1", player, result, result, result, result, kind, kind, kind)
	k.Do(gamedesk.GoGames, 0)
	k.Do(gamedesk.Turn, 1)
	v := k.Desk.Games(2)
	if v.Page != 1 || v.From != 2 || v.To != 3 || len(v.Rows) != 1 || v.Rows[0].How[0].Typed != "Player 1" {
		t.Errorf("the second page is %+v", v)
	}
	if r := k.Desk.Games(9).Rows; r[0].Who[2].Typed != "Computer, Beginner" || r[1].How[0].Typed != "Draw" {
		t.Errorf("the rows are %+v", r)
	}

	if b := Shown(v.Rows[0].Game); len(b.Won()) != 1 {
		t.Error("the list shows no line of four")
	}
	k.Do(gamedesk.OpenGame, v.Rows[0].Game.ID)
	if k.Page() != gamedesk.Replay || len(k.Table().Board.Won()) != 1 {
		t.Error("the end shows no line")
	}
	k.Do(gamedesk.Step, 6)
	if v := k.Table(); len(v.Board.Won()) != 0 || v.Said != "After move 6 of 7." || v.Beside != "Player 1 wins." || v.Plates[0].Tag != "to move" {
		t.Errorf("a step back: %+v", v)
	}
	k.Restart()
	if k.Page() != gamedesk.Replay || k.Table().Step != 6 {
		t.Error("the step is lost at a restart")
	}
	k.Do(gamedesk.Step, -1)
	says(t, k, "Before the first move.")
	k.Do(gamedesk.OpenGame, 99)
	k.Do(gamedesk.GoGames, 0)
	k.Do(gamedesk.OpenGame, 2)
	says(t, k, "A draw")
}

func TestTheFrontPageGoesOn(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoOn, 0)
	for _, more := range []string{"", "1 more unfinished game is under Games.", "2 more unfinished games are under Games."} {
		k.Chooses()
		k.Drops("44")
		if v := k.Front(); v.Open == nil || v.More != more || v.Turn[0] != "Move 3" || v.Turn[2] != "7 x 6, casual, no clock" {
			t.Errorf("the front page: %+v", v)
		}
	}
	k.Chooses(tap(SetClock, 1))
	if v := k.Front(); v.Turn[2] != "7 x 6, casual, with a clock" || v.Games != "4 kept" {
		t.Errorf("with a clock: %+v", v)
	}
	k.Do(gamedesk.GoHome, 0)
	k.Do(gamedesk.GoOn, 0)
	if k.Page() != gamedesk.Play {
		t.Error("the game does not go on")
	}
}

// FR-110 and FR-114.
func TestLooksAndLessons(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoLooks, 0)
	k.Do(gamedesk.SetLook, int(HighContrast))
	k.Restart()
	if of, turning := k.Equipment(); k.Look() != HighContrast || !of[2].On || of[0].On || turning || k.Page() != gamedesk.Looks {
		t.Errorf("the looks are %+v", of)
	}
	k.Do(gamedesk.GoHow, 0)
	for page := range 4 {
		k.Do(gamedesk.Turn, page)
		l, at, pages := k.Lesson()
		if at != page || pages != 4 || len(l.Board.Moves) == 0 || strings.Contains(l.Under, "%") || (page == 1 || page == 2) != strings.Contains(l.Under, "Black") {
			t.Errorf("page %d is %+v", page, l)
		}
	}
}

// FR-007 and FR-012.
// FR-065 and FR-011: no level is called perfect.
