package paint

import (
	"image"
	"strconv"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
	"inkfour/internal/ui/look"
)

// Sizes on a game's page: the band over the board and under it, where a column still answers, the numbers in it and
// the room there is for a board.
const (
	band       = 100
	numberDown = 62
	numberPx   = 48
	boardRoom  = 1530
	boardTop   = 530 // upright
	boardTall  = 1320
)

// table draws a game: the board as large as it goes with all else beside it, else over it and under it.
func (p *Painter) table(g *page, d *application.Desk) {
	v := d.Table()
	seat := func(g *page, r image.Rectangle, i int) {
		g.Seat(r, gameroom.Plate(v.Plates[i]), p.piece(g, four.Side(i)))
	}
	if v.Covered {
		p.Paused(g, v.Table, seat)
		return
	}
	along := p.Along(v.Tools...)
	for i := range along {
		if along[i].Act == gamedesk.Rematch {
			along[i].Label = d.Again()
		}
	}
	size := look.Extent(v.Board.Size, look.Full(v.Board.Size))
	at := image.Pt((g.W-size.X)/2, boardTop+(boardTall-size.Y)/2)
	if g.Wide {
		at = image.Pt(margin+(boardRoom-size.X)/2, (g.H-size.Y)/2+4)
	}
	p.board(g, v, at)
	p.Table(g, v.Table, seat, along)
}

// board draws the board at its full size with its numbers. Where it is live, each column answers from the arrow
// over it to its number.
func (p *Painter) board(g *page, v application.Table, at image.Point) {
	b := look.Placed{At: at, Size: v.Board.Size, Cell: look.Full(v.Board.Size)}
	foot := at.Y + look.Extent(b.Size, b.Cell).Y
	p.art.Board(g.Canvas, b, p.look, look.Shown{Board: v.Board, Swap: v.Starter == 1, Ring: true, Ghost: v.Ghost})
	for i := range b.Size.Columns {
		from, to := b.Column(i)
		m := (from + to) / 2
		g.Say(strconv.Itoa(i+1), m, foot+numberDown, b.Cell, numberPx, canvas.SansBold, canvas.Middle)
		if !v.Live {
			continue
		}
		g.Spot(image.Rect(from, at.Y-band, to, foot+band-6), application.Column, i)
		switch {
		case i == v.Ghost:
			const dropPx, up = 44, 34
			g.Panel(rect(from+6, at.Y-band+4, b.Cell-12, band-12), 10, 1, theme.Black, theme.Black)
			g.StyledText("Drop", m, at.Y-up, dropPx, canvas.SansBold, theme.White, canvas.Middle)
		case v.Board.Height(i) < b.Size.Rows:
			x, y := float64(m), float64(at.Y)
			g.Polygon([][2]float64{{x - 24, y - 62}, {x + 24, y - 62}, {x, y - 26}}, theme.Black)
		}
	}
}

// front is the first page: the game to go on with, else a new one, beside the ways to the others.
func (p *Painter) front(g *page, v gamedesk.FrontView[application.Set]) {
	act := gamedesk.GoNew
	if v.Open != nil {
		act = gamedesk.GoOn
	}
	r := p.Front(g, act, gameroom.Tiles(v,
		gameroom.Tile{Under: "two people or the computer", Mark: p.newMark}, gameroom.Tile{Mark: p.gamesMark}, gameroom.Tile{Mark: p.playersMark},
		gameroom.Tile{Under: "3 looks", Mark: p.looksMark}, gameroom.Tile{Under: "4 short pages", Mark: p.howMark}))
	cell := gameroom.Pick(g.Wide, 118, 104)
	if v.Open != nil {
		p.goesOn(g, v, r, cell)
		return
	}
	const px = 44
	gameroom.FrontTitle(g, r, "New game")
	b := four.New(four.Standard)
	p.small(g, b, 0, (r.Min.X+r.Max.X-look.Extent(b.Size, cell).X)/2, r.Min.Y+gameroom.Pick(g.Wide, 116, 100), cell)
	g.Say("Two people or the computer", (r.Min.X+r.Max.X)/2, r.Min.Y+gameroom.Pick(g.Wide, 960, 810), r.Dx(), px, canvas.SansBold, canvas.Middle)
}

// goesOn is the panel of the game to go on with.
func (p *Painter) goesOn(g *page, v gamedesk.FrontView[application.Set], r image.Rectangle, cell int) {
	const px, namePx, morePx = 38, 44, 34
	m := (r.Min.X + r.Max.X) / 2
	gameroom.FrontTitle(g, r, "Continue")
	b, starter := application.Shown(v.Open.Game), v.Open.Game.Starter
	size := look.Extent(b.Size, cell)
	stand := look.Extent(four.Standard, cell) // the room there is for a board
	for size.Y > stand.Y || size.X > stand.X {
		cell--
		size = look.Extent(b.Size, cell)
	}
	bold := func(of []ink.Words, x, y, room int, a canvas.Anchor) {
		g.Names(of, x, y, room, namePx, gamepage.Said, canvas.SansBold, theme.Black, a)
	}
	if g.Wide {
		p.small(g, b, starter, m-size.X/2, r.Min.Y+116+(stand.Y-size.Y)/2, cell)
		bold(v.Open.Who, m, r.Min.Y+960, r.Dx()-40, canvas.Middle)
		g.Fit(v.Turn[0]+", "+v.Turn[1], m, r.Min.Y+1018, r.Dx()-40, px, gamepage.Said, canvas.Sans, theme.Black, canvas.Middle)
		g.Fit(v.Turn[2], m, r.Min.Y+1072, r.Dx()-40, px, gamepage.Said, canvas.Sans, theme.Black, canvas.Middle)
		if v.More != "" {
			g.Say(v.More, m, r.Min.Y+1150, r.Dx()-40, morePx, canvas.Sans, canvas.Middle)
		}
		return
	}
	p.small(g, b, starter, r.Min.X+40+(stand.X-size.X)/2, r.Min.Y+126+(stand.Y-size.Y)/2, cell)
	x := r.Min.X + stand.X + 90
	room := r.Max.X - x - 40
	bold(append(v.Open.Who[:1:1], gamedesk.Said(" against")), x, r.Min.Y+220, room, canvas.Start)
	bold(v.Open.Who[2:], x, r.Min.Y+276, room, canvas.Start)
	for i, s := range v.Turn {
		g.Fit(s, x, r.Min.Y+360+i*52, room, px, gamepage.Said, canvas.Sans, theme.Black, canvas.Start)
	}
	if v.More != "" {
		g.Tell(v.More, x, r.Min.Y+560, room, morePx, 45, 3, canvas.Sans, canvas.Start)
	}
}
