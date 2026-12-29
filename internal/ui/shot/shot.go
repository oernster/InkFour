// Package shot is a sample of every page: what the tests lay out and what the pictures of the README show. Its
// names are nobody's.
package shot

import (
	"image"
	"time"

	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"inkfour/internal/application"
	"inkfour/internal/application/sample"
	"inkfour/internal/ui/paint"
)

// Middle is a game in the middle of it.
const Middle = "443525364"

// Sample is a page: its name with a desk that shows it. Menu is one with the corner menu open.
type Sample struct {
	Name string
	Desk *application.Desk
	Menu bool
}

// Draw is the page as a painter draws it.
func (s Sample) Draw(p *paint.Painter) paint.Drawn {
	d := p.Page(s.Desk)
	if s.Menu {
		under := func() *image.RGBA { return d.Frame }
		d.Frame = p.Menu(under, []string{screens.BackLabel, "About", "Licence", screens.CloseLabel(application.Name)}).Menu()
	}
	return d
}

// Each draws samples in both layouts, one after another, for keep to take under a name.
func Each(of []Sample, by paint.Painters, keep func(name string, img *image.RGBA) error) error {
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		for _, s := range of {
			if err := keep(s.Name+"-"+string(l), s.Draw(by.For(l)).Frame); err != nil {
				return err
			}
		}
	}
	return nil
}

// written is a name by hand.
var written = shots.ByHand("player three")

type taps = [][2]int

var (
	against = func(level int) taps {
		return taps{sample.Tap(application.SeatMachine, 1), sample.Tap(application.SeatLevel, 4+level)}
	}
	alone   = taps{sample.Tap(application.SeatNamed, 1), sample.Tap(application.SetSize, 2), sample.Tap(application.SetKind, 0)}
	small   = taps{sample.Tap(application.SeatNamed, 0), sample.Tap(application.SeatGuest, 1), sample.Tap(application.SetSize, 0), sample.Tap(application.SetKind, 0)}
	counted = append(alone[:2:2], sample.Tap(application.SetKind, 1))
)

func who(seat, player int) taps {
	return taps{sample.Tap(application.SeatAnother, seat), sample.Tap(application.OpenPlayer, player)}
}

func does(k *sample.Kit, of ...[2]int) *sample.Kit {
	for _, t := range of {
		k.Do(application.Act(t[0]), t[1])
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
	does(k, sample.Tap(application.AddPlayer, 0))
	k.Named(written)
	does(k, sample.Tap(application.KeepName, 0), sample.Tap(application.AddPlayer, 0))
	k.Named(ink.Words{Typed: "Player 4"})
	return does(k, sample.Tap(application.KeepName, 0))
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
	first := append(taps{sample.Tap(application.SetStarts, 1)}, sample.Tap(application.SeatMachine, 1), sample.Tap(application.SeatLevel, 5))
	timed := taps{sample.Tap(application.SetKind, 1), sample.Tap(application.SetClock, int(gameclock.Total))}
	clocks := func() *sample.Kit {
		k := fresh("1122335", taps{sample.Tap(application.SetKind, 1)})
		starts(does(k, sample.Tap(application.SetLook, plain)), "", timed)
		for _, c := range "443534" {
			k.Passes(25 * time.Second)
			k.Drops(string(c))
		}
		return k
	}
	thinks := func() *sample.Kit { return answered(fresh("", first), "4453") }
	at := func(k *sample.Kit, of ...[2]int) *application.Desk { return does(k, of...).Desk }
	new := func(of ...[2]int) *application.Desk {
		return at(sample.New(), append(taps{sample.Tap(application.GoNew, 0)}, of...)...)
	}
	name := func() *sample.Kit { return does(sample.New(), sample.Tap(application.AddPlayer, 0)) }
	hand, keys := name(), name()
	hand.Named(written)
	keys.Do(application.TypeName, 0)
	keys.Named(ink.Words{Typed: "Player 3"})
	replay := func() *sample.Kit {
		k := fresh("34211432145364")
		return does(k, sample.Tap(application.GoHome, 0), sample.Tap(application.OpenGame, k.Last().ID), sample.Tap(application.Step, 10))
	}
	return []Sample{
		{Name: "front", Desk: at(Kept(), sample.Tap(application.GoHome, 0))},
		{Name: "new-game", Desk: new()},
		{Name: "new-computer", Desk: new(sample.Tap(application.SeatMachine, 1), sample.Tap(application.SeatLevel, 5), sample.Tap(application.SetStarts, 2))},
		{Name: "new-refused", Desk: new(sample.Tap(application.SeatGuest, 1), sample.Tap(application.SetClock, int(gameclock.Increment)), sample.Tap(application.SetKind, 1))},
		{Name: "game", Desk: fresh(Middle).Desk},
		{Name: "look-first", Desk: at(fresh(Middle), sample.Tap(application.Column, 0))},
		{Name: "computer", Desk: thinks().Desk},
		{Name: "clocks", Desk: clocks().Desk},
		{Name: "won", Desk: fresh("34211432145364").Desk},
		{Name: "agree", Desk: at(fresh(Middle), sample.Tap(application.TakeBack, 0))},
		{Name: "trying", Desk: at(tries(fresh(Middle), "136"))},
		{Name: "paused", Desk: at(clocks(), sample.Tap(application.Pause, 0))},
		{Name: "resign", Desk: at(fresh(Middle), sample.Tap(application.Resign, 0))},
		{Name: "eight", Desk: at(fresh("7531665475684346", taps{sample.Tap(application.SetSize, 3)}), sample.Tap(application.SetLook, contrast))},
		{Name: "five", Desk: fresh("33224", taps{sample.Tap(application.SetSize, 0)}).Desk},
		{Name: "games", Desk: at(Kept(), sample.Tap(application.GoGames, 0))},
		{Name: "replay", Desk: replay().Desk},
		{Name: "players", Desk: at(Kept(), sample.Tap(application.GoPlayers, 0))},
		{Name: "player", Desk: at(Kept(), sample.Tap(application.GoPlayers, 0), sample.Tap(application.OpenPlayer, 1))},
		{Name: "equipment", Desk: at(sample.New(), sample.Tap(application.GoEquipment, 0))},
		{Name: "how-1", Desk: at(sample.New(), sample.Tap(application.GoHow, 0))},
		{Name: "how-2", Desk: at(sample.New(), sample.Tap(application.GoHow, 0), sample.Tap(application.Turn, 1))},
		{Name: "how-3", Desk: at(sample.New(), sample.Tap(application.GoHow, 0), sample.Tap(application.Turn, 2))},
		{Name: "how-4", Desk: at(sample.New(), sample.Tap(application.GoHow, 0), sample.Tap(application.Turn, 3))},
		{Name: "full", Desk: at(fresh("444444"), sample.Tap(application.Column, 3))},
		{Name: "menu", Desk: fresh(Middle).Desk, Menu: true},
		{Name: "name", Desk: hand.Desk},
		{Name: "name-typed", Desk: keys.Desk},
		{Name: "front-first", Desk: sample.New().Desk},
	}
}

func tries(k *sample.Kit, moves string) *sample.Kit {
	does(k, sample.Tap(application.TryMove, 0))
	for _, c := range moves {
		k.Do(application.Column, int(c-'1'))
	}
	return k
}
