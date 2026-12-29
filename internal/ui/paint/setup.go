package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
)

// Sizes on the page of a new game.
const (
	setupTop = 160
	tallH    = 130 // of buttons with a second line
)

// setup is the page of a new game.
func (p *Painter) setup(g *page, v application.SetupView) {
	g.Titled("New game", application.Name, p.Mark)
	x, w := gamepage.Margin, g.W-2*gamepage.Margin
	col := gameroom.Pick(g.Wide, (w-gamepage.Margin)/2, w)
	b := gameroom.Pick(g.Wide, x+col+gamepage.Margin, x)
	tall := func(i int) int {
		if v.Seats[i].Levels != nil {
			return gameroom.WhoStep
		}
		return gameroom.RowStep
	}
	air := 34
	if v.Base.Value != "" || tall(0)+tall(1) > 2*gameroom.RowStep {
		air = 0
	}
	who := func(x, y, seat int) {
		gameroom.Who(g, image.Pt(x, y), col, v.Seats[seat], seat, gameroom.Strength, p.piece(g, four.Side(seat)))
	}

	second := setupTop + tall(0) + air
	if g.Wide {
		second = setupTop
	}
	who(x, setupTop, 0)
	who(b, second, 1)

	y := second + air + tall(1)
	if g.Wide {
		most := max(tall(0), tall(1))
		y = setupTop + most + gameroom.Pick(most == gameroom.WhoStep, 22, 48)
	}
	gameroom.Choose(g, rect(x, y, col, tallH), "Board", v.Sizes, 42, application.SetSize, 0)
	g.Tell("Under each size: how it ends when both sides play perfectly.", x, y+226, col, gamepage.Label, 38, 2, canvas.Sans, canvas.Start)

	starts := gameroom.Pick(g.Wide, y, y+262+air)
	gameroom.Choose(g, rect(b, starts, col, gameroom.RowTall), "Who starts", v.Starts, 38, application.SetStarts, 0)

	clock := gameroom.Pick(g.Wide, y+290+air, starts+gameroom.RowStep+air)
	gameroom.Choose(g, rect(x, clock, col, gameroom.RowTall), "Clock", v.Clocks, 34, application.SetClock, 0)
	p.times(g, v, x, clock)

	kind := gameroom.Pick(g.Wide, starts+200+air, clock+air+gameroom.Pick(v.Base.Value == "", gameroom.RowStep, 280))
	gameroom.Choose(g, rect(b, kind, col, tallH), "Kind of game", v.Kinds, 40, application.SetKind, 0)

	gameroom.Tick(g, rect(b, kind+200, col, gameroom.RowTall), "Show the counter first, drop on a second tap", !v.Straight, application.LookFirst, 0)
	if v.Stands != "" {
		gameroom.Stands(g, v.Stands)
	} else {
		gameroom.Start(g, "Start", gamedesk.Start)
	}
	if v.BaseNote != "" {
		const from, bars = 330, 160
		g.Fit(v.BaseNote, from, g.H-gamepage.Foot/2+12, g.W-from-bars, gamepage.Said, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
	}
	g.Along(p.Along(gamedesk.GoHome)...)
}

// times are how long the clock is, with an arrow each way.
func (p *Painter) times(g *page, v application.SetupView, x, y int) {
	const down, base = 164, 232
	if v.Base.Value == "" {
		return
	}
	gameroom.Dial(g, x+base, y+down, v.Each, v.Base, application.SetBase)
	if v.Extra.Value != "" {
		gameroom.Dial(g, x+gameroom.Pick(g.Wide, 660, 860), y+down, "+", v.Extra, application.SetExtra)
	}
}
