package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/theme"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// Sizes on the page of a new game. Row is a label with buttons under it.
const (
	setupTop           = 160
	labelDown, labelPx = 38, 38
	rowDown, rowH      = 56, 96
	tallH              = 130
	rowStep            = 182
	whoStep            = 350 // of a seat with the computer's levels under it
	levelDown, levelH  = 166, 124
	wideStart          = 660
	startH, startPx    = 100, 50
	startUp            = 126 // over the foot
)

// setup is the page of a new game.
func (p *Painter) setup(g *page, v application.SetupView) {
	g.Titled("New game", application.Name, p.mark)
	x, w := gamepage.Margin, g.W-2*gamepage.Margin
	col := pick(g.Wide, (w-gamepage.Margin)/2, w)
	b := pick(g.Wide, x+col+gamepage.Margin, x)
	seats := [2]int{rowStep, rowStep}
	air := 34
	for i, s := range v.Seats {
		if s.Levels != nil {
			seats[i], air = whoStep, 0
		}
	}
	if v.Base != "" {
		air = 0
	}
	label := func(x, y int, s string) { g.Say(s, x, y+labelDown, col, labelPx, canvas.SansBold, canvas.Start) }

	second := setupTop + seats[0] + air
	if g.Wide {
		second = setupTop
	}
	p.who(g, image.Pt(x, setupTop), col, v.Seats[0], 0)
	p.who(g, image.Pt(b, second), col, v.Seats[1], 1)

	y := second + air + seats[1]
	if g.Wide {
		tall := max(seats[0], seats[1])
		y = setupTop + tall + pick(tall == whoStep, 22, 48)
	}
	label(x, y, "Board")
	g.Choices(rect(x, y+rowDown, col, tallH), choices(v.Sizes), 42, application.SetSize, 0)
	g.Tell("Under each size: how it ends when both sides play perfectly.", x, y+226, col, gamepage.Label, 38, 2, canvas.Sans, canvas.Start)

	starts := pick(g.Wide, y, y+262+air)
	label(b, starts, "Who starts")
	g.Choices(rect(b, starts+rowDown, col, rowH), choices(v.Starts), 38, application.SetStarts, 0)

	clock := pick(g.Wide, y+290+air, starts+rowStep+air)
	label(x, clock, "Clock")
	g.Choices(rect(x, clock+rowDown, col, rowH), choices(v.Clocks), 34, application.SetClock, 0)
	p.times(g, v, x, clock)

	kind := pick(g.Wide, starts+200+air, clock+air+pick(v.Base == "", rowStep, 280))
	label(b, kind, "Kind of game")
	g.Choices(rect(b, kind+rowDown, col, tallH), choices(v.Kinds), 40, application.SetKind, 0)

	p.first(g, rect(b, kind+200, col, rowH), v.Straight)
	at := g.H - gamepage.Foot - startUp
	if v.Stands != "" {
		r := rect(x, at-6, w, startH+6)
		g.Box(r, 6)
		g.Fit(v.Stands, g.W/2, at+60, w-40, 40, gamepage.Said, canvas.SansBold, theme.Black, canvas.Middle)
	} else {
		g.Button(rect((g.W-wideStart)/2, at, wideStart, startH), "Start", true, startPx, application.Start, 0)
	}
	if v.BaseNote != "" {
		const from, bars = 330, 160
		g.Fit(v.BaseNote, from, g.H-gamepage.Foot/2+12, g.W-from-bars, gamepage.Said, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
	}
	g.Along(home)
}

func choices(of []application.Choice) (out []gamepage.Choice) {
	for _, c := range of {
		out = append(out, gamepage.Choice(c))
	}
	return out
}

// who chooses who plays a side.
func (p *Painter) who(g *page, at image.Point, w int, s application.SeatView, seat int) {
	const counter, up, right, px, levelPx, note = 70, 22, 76, 36, 34, 326
	g.Say(s.Side, at.X, at.Y+labelDown, w-right, labelPx, canvas.SansBold, canvas.Start)
	p.art.Counter(g.Canvas, rect(at.X+w-right, at.Y-up, counter, counter), p.look, four.Side(seat))
	row := rect(at.X, at.Y+rowDown, w, rowH)
	for i, act := range []Act{application.SeatNamed, application.SeatAnother, application.SeatGuest, application.SeatMachine} {
		g.Push(gamepage.Across(row, len(s.Who), i, 14), gamepage.Choice(s.Who[i]), px, canvas.Sans, act, seat)
	}
	if s.Levels != nil {
		g.Choices(rect(at.X, at.Y+levelDown, w, levelH), choices(s.Levels), levelPx, application.SeatLevel, seat*int(search.Levels))
		g.Say("Strength is approximate.", at.X, at.Y+note, w, gamepage.Label, canvas.Sans, canvas.Start)
	}
}

// times are how long the clock is, with an arrow each way.
func (p *Painter) times(g *page, v application.SetupView, x, y int) {
	const text, arrows, arrowW, arrowH, px, valuePx = 220, 164, 96, 92, 36, 40
	if v.Base == "" {
		return
	}
	one := func(before, value string, at int, down, up bool, act Act) {
		g.Say(before, at-18, y+text, 220, px, canvas.Sans, canvas.End)
		g.Step(rect(at, y+arrows, arrowW, arrowH), -1, false, down, act, 0)
		g.Say(value, at+176, y+text+2, 156, valuePx, canvas.SansBold, canvas.Middle)
		g.Step(rect(at+256, y+arrows, arrowW, arrowH), 1, false, up, act, 1)
	}
	one(v.Each, v.Base, x+232, v.BaseDown, v.BaseUp, application.SetBase)
	if v.Extra != "" {
		one("+", v.Extra, x+pick(g.Wide, 660, 860), v.ExtraDown, v.ExtraUp, application.SetExtra)
	}
}

// first is whether a counter shows before it drops.
func (p *Painter) first(g *page, r image.Rectangle, straight bool) {
	const box, in, down, px = 56, 4, 20, 36
	b := rect(r.Min.X+in, r.Min.Y+down, box, box)
	g.Panel(b, 0, 5, theme.White, theme.Black)
	if !straight {
		x, y := float64(b.Min.X), float64(b.Min.Y)
		g.Polyline([][2]float64{{x + 10, y + 28}, {x + 24, y + 42}, {x + 48, y + 10}}, 8, same(theme.Black))
	}
	g.Say("Show the counter first, drop on a second tap", r.Min.X+80, r.Min.Y+62, r.Dx()-80, px, canvas.Sans, canvas.Start)
	g.Spot(r, application.LookFirst, 0)
}
