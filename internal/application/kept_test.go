package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	. "inkfour/internal/application"
	"inkfour/internal/application/sample"
	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

func TestWhatIsKept(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Drops("2131475")
	n := k.Write()
	_ = n.Saving()()
	if len(k.Books.Of) != 1 {
		t.Error("the notes are not kept")
	}
	n.Take(notebook.Tools{Tool: notebook.Rubs})
	if k.State.State.Tools == nil {
		t.Error("the tools in hand are not remembered")
	}
	k.State.Err = errDisk
	k.Restart()
	if k.Page() != gamedesk.Front || k.Note() == "" {
		t.Error("nothing says that the state could not be read")
	}
	k.State.Err = nil
	k.State.State = State{State: gamedesk.State{Page: gamedesk.Replay, Game: 44, Look: 9, List: -4}, Setup: Setup{Clock: gameclock.Setting{Kind: 3}}}
	k.State.State.Setup.Seats[0].Player = 77
	k.Restart()
	if k.Page() != gamedesk.Front || k.Look() != Walnut || on(k.Setup().Sizes) != "7 x 6" {
		t.Error("a state of nonsense is taken as it is")
	}
	good := Setup{Size: four.Standard, Seats: [2]played.Seat{{Player: 77}, {Player: 2}}, Clock: gameclock.Setting{Kind: gameclock.Move, Base: 7}}
	k.State.State.Setup = good
	k.Restart()
	good.Clock = gameclock.Setting{}
	k.State.State.Setup = good
	k.Restart()
	if on(k.Setup().Seats[0].Who) != "Player 1" {
		t.Error("a player there is none of has a seat")
	}
}

func TestGamesTheRulesDoNotKnow(t *testing.T) {
	t.Parallel()
	of := func(moves string, end *played.End) Game {
		g := Game{Start: played.Start[Set]{Set: Set{Size: four.Standard}, Seats: []played.Seat{{Player: 1}, {Player: 2}}, Starter: 1}, End: end}
		for _, c := range moves {
			g.Moves = append(g.Moves, played.Move{Text: string(c)})
		}
		return g
	}
	for _, good := range []Game{of("44", nil), of("2131475", &played.End{Winner: 1}), of("4", &played.End{Winner: 1, Reason: played.TimeUp})} {
		if err := Check(good); err != nil {
			t.Errorf("%v is refused: %v", good.Texts(), err)
		}
	}
	level, size, two := of("", nil), of("", nil), of("4", nil)
	level.Seats[0].Level = 9
	size.Set.Size.Columns = 9
	two.Moves[0].Text = "44"
	for i, bad := range []Game{
		level, size, two, of("4444444", nil), of("x", nil), of("2131475", nil), of("2131475", &played.End{Winner: 0}),
		of("44", &played.End{Winner: 1}), of("44", &played.End{Winner: played.Nobody, Reason: played.Resigned}),
		{Start: played.Start[Set]{Set: Set{Size: four.Standard}, Seats: []played.Seat{{Who: played.Machine}, {Who: played.Machine}}}},
	} {
		if Check(bad) == nil {
			t.Errorf("game %d is taken: %v", i, bad.Texts())
		}
	}
}

func TestNothingIsPromisedOfALevel(t *testing.T) {
	t.Parallel()
	for l := range search.Levels {
		if n := strings.ToLower(l.Name()); strings.Contains(n, "perfect") || strings.Contains(n, "unbeatable") {
			t.Errorf("a level is called %s", n)
		}
	}
}
