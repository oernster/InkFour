// Package shot is a sample of every page: what the tests lay out and what the pictures of the README show. Its
// names are nobody's.
package shot

import (
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
	byhand "remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/gameroom/shots"

	"inkfour/internal/application"
	"inkfour/internal/application/sample"
)

// Middle is a game in the middle of it.
const Middle = "443525364"

// Sample is a page with a desk that shows it.
type Sample = shots.Shot[*application.Desk]

// written is a name by hand.
var written = byhand.ByHand("player three")

type taps = []tap.Tap

var (
	against = func(level int) taps {
		return taps{tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, 4+level)}
	}
	alone   = taps{tap.On(gamedesk.SeatNamed, 1), tap.On(application.SetSize, 2), tap.On(application.SetKind, 0)}
	small   = taps{tap.On(gamedesk.SeatNamed, 0), tap.On(gamedesk.SeatGuest, 1), tap.On(application.SetSize, 0), tap.On(application.SetKind, 0)}
	counted = append(alone[:2:2], tap.On(application.SetKind, 1))
)

func who(seat, player int) taps {
	return taps{tap.On(gamedesk.SeatAnother, seat), tap.On(gamedesk.OpenPlayer, player)}
}

func does(k *sample.Kit, of ...tap.Tap) *sample.Kit {
	for _, t := range of {
		k.Do(t.Do, t.At)
	}
	return k
}

func starts(k *sample.Kit, moves string, of ...taps) *sample.Kit {
	var all taps
	for _, t := range of {
		all = append(all, t...)
	}
	k.Chooses(all...)
	k.Drops(moves)
	return k
}

func fresh(moves string, of ...taps) *sample.Kit { return starts(sample.New(), moves, of...) }

// answered are moves against the computer, whose own are given with the rest.
func answered(k *sample.Kit, moves string) *sample.Kit {
	for _, c := range moves {
		if j, ok := k.Job(); ok {
			k.Took(j, int(c-'1'), nil)
			continue
		}
		k.Drops(string(c))
	}
	return k
}

// Added is a kit with two more players, one of them with a name by hand.
func added() *sample.Kit {
	k := sample.New()
	does(k, tap.On(gamedesk.AddPlayer, 0))
	k.Named(written)
	does(k, tap.On(gamedesk.KeepName, 0), tap.On(gamedesk.AddPlayer, 0))
	k.Named(ink.Words{Typed: "Player 4"})
	return does(k, tap.On(gamedesk.KeepName, 0))
}

// Kept is a kit with games of every kind behind it, the last an unfinished one.
func Kept() *sample.Kit {
	const draw = "174166227341672362665415453424277135575133"
	k := added()
	for i := range 6 { // won in turn by each
		starts(k, []string{"1122335566774", "34211432145364"}[i%2], counted)
	}
	starts(k, "665655444613", counted, who(0, 3), who(1, 1))
	starts(k, "1122335566774", counted, who(0, 1), who(1, 2))
	starts(k, draw, counted, who(0, 2), who(1, 1))
	starts(k, "", alone, who(0, 1), against(0))
	answered(k, "2131475")
	starts(k, "34211432145364", alone, who(1, 2))
	starts(k, "33224", small, who(0, 2))
	starts(k, "", alone, who(0, 1), against(3))
	answered(k, "4453")
	return starts(k, Middle, alone, who(1, 2))
}

// All are the pages in the order they were drawn in.
func All() []Sample {
	const plain, contrast = int(application.Plain), int(application.HighContrast)
	first := append(taps{tap.On(application.SetStarts, 1)}, tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, 5))
	timed := taps{tap.On(application.SetKind, 1), tap.On(application.SetClock, int(gameclock.Total))}
	clocks := func() *sample.Kit {
		k := fresh("1122335", taps{tap.On(application.SetKind, 1)})
		starts(does(k, tap.On(gamedesk.SetLook, plain)), "", timed)
		for _, c := range "443534" {
			k.Passes(25 * time.Second)
			k.Drops(string(c))
		}
		return k
	}
	thinks := func() *sample.Kit { return answered(fresh("", first), "4453") }
	at := func(k *sample.Kit, of ...tap.Tap) *application.Desk { return does(k, of...).Desk }
	new := func(of ...tap.Tap) *application.Desk {
		return at(sample.New(), append(taps{tap.On(gamedesk.GoNew, 0)}, of...)...)
	}
	name := func() *sample.Kit { return does(sample.New(), tap.On(gamedesk.AddPlayer, 0)) }
	hand, keys := name(), name()
	hand.Named(written)
	keys.Do(gamedesk.TypeName, 0)
	keys.Named(ink.Words{Typed: "Player 3"})
	replay := func() *sample.Kit {
		k := fresh("34211432145364")
		return does(k, tap.On(gamedesk.GoHome, 0), tap.On(gamedesk.OpenGame, k.Last().ID), tap.On(gamedesk.Step, 10))
	}
	return []Sample{
		{Name: "front", Desk: at(Kept(), tap.On(gamedesk.GoHome, 0))},
		{Name: "new-game", Desk: new()},
		{Name: "new-computer", Desk: new(tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, 5), tap.On(application.SetStarts, 2))},
		{Name: "new-refused", Desk: new(tap.On(gamedesk.SeatGuest, 1), tap.On(application.SetClock, int(gameclock.Increment)), tap.On(application.SetKind, 1))},
		{Name: "game", Desk: fresh(Middle).Desk},
		{Name: "look-first", Desk: at(fresh(Middle), tap.On(application.Column, 0))},
		{Name: "computer", Desk: thinks().Desk},
		{Name: "clocks", Desk: clocks().Desk},
		{Name: "won", Desk: fresh("34211432145364").Desk},
		{Name: "agree", Desk: at(fresh(Middle), tap.On(gamedesk.TakeBack, 0))},
		{Name: "trying", Desk: at(tries(fresh(Middle), "136"))},
		{Name: "paused", Desk: at(clocks(), tap.On(gamedesk.Pause, 0))},
		{Name: "resign", Desk: at(fresh(Middle), tap.On(gamedesk.Resign, 0))},
		{Name: "eight", Desk: at(fresh("7531665475684346", taps{tap.On(application.SetSize, 3)}), tap.On(gamedesk.SetLook, contrast))},
		{Name: "five", Desk: fresh("33224", taps{tap.On(application.SetSize, 0)}).Desk},
		{Name: "games", Desk: at(Kept(), tap.On(gamedesk.GoGames, 0))},
		{Name: "replay", Desk: replay().Desk},
		{Name: "players", Desk: at(Kept(), tap.On(gamedesk.GoPlayers, 0))},
		{Name: "player", Desk: at(Kept(), tap.On(gamedesk.GoPlayers, 0), tap.On(gamedesk.OpenPlayer, 1))},
		{Name: "equipment", Desk: at(sample.New(), tap.On(gamedesk.GoLooks, 0))},
		{Name: "how-1", Desk: at(sample.New(), tap.On(gamedesk.GoHow, 0))},
		{Name: "how-2", Desk: at(sample.New(), tap.On(gamedesk.GoHow, 0), tap.On(gamedesk.Turn, 1))},
		{Name: "how-3", Desk: at(sample.New(), tap.On(gamedesk.GoHow, 0), tap.On(gamedesk.Turn, 2))},
		{Name: "how-4", Desk: at(sample.New(), tap.On(gamedesk.GoHow, 0), tap.On(gamedesk.Turn, 3))},
		{Name: "full", Desk: at(fresh("444444"), tap.On(application.Column, 3))},
		{Name: "menu", Desk: fresh(Middle).Desk, Menu: true},
		{Name: "name", Desk: hand.Desk},
		{Name: "name-typed", Desk: keys.Desk},
		{Name: "front-first", Desk: sample.New().Desk},
	}
}

func tries(k *sample.Kit, moves string) *sample.Kit {
	does(k, tap.On(gamedesk.TryMove, 0))
	for _, c := range moves {
		k.Do(application.Column, int(c-'1'))
	}
	return k
}
