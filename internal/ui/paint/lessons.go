package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameroom"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
	"inkfour/internal/ui/look"
)

// middle is a game in the middle of it, to show a look with.
const middle = "443525364"

// equipment is the page of looks.
func (p *Painter) equipment(g *page, d *application.Desk) {
	const wideCard, beside = 636, 560
	of, turning := d.Equipment()
	var looks []gameroom.Look
	for _, l := range of {
		looks = append(looks, gameroom.Look{Name: l.Name, What: l.What})
	}
	moves, _ := four.Read(middle)
	b, _ := four.Played(four.Standard, moves)
	g.Titled("Equipment", application.Name, p.Mark)
	gameroom.Looks(g, looks, int(d.Look()), gameroom.Cards{Picture: wideCard, Beside: beside}, func(i int, r image.Rectangle) {
		cell := gameroom.Pick(g.Wide, 86, 66)
		at := image.Pt(r.Min.X+30, r.Min.Y+22)
		if g.Wide {
			at = image.Pt((r.Min.X+r.Max.X-look.Extent(b.Size, cell).X)/2, r.Min.Y+28)
		}
		p.art.Board(g.Canvas, look.Placed{At: at, Size: b.Size, Cell: cell}, application.Look(i), look.Shown{Board: b, Ghost: gamedesk.None})
	})
	y := gameroom.Facing(g, gameroom.Pick(g.Wide, 940, 1606), turning)
	g.Tell("The marks on the counters tell the sides apart without their colours.", margin, y+48, g.W-2*margin, 34, 45, 2, canvas.Sans, canvas.Start)
	g.Along(p.Along(gamedesk.GoHome)...)
}

// lesson is a page of how to play.
func (p *Painter) lesson(g *page, d *application.Desk) {
	const titlePx, px, step, underPx, underStep = 56, 42, 55, 38, 50
	l, at, pages := d.Lesson()
	p.LessonHead(g, at, pages)
	cell := gameroom.Pick(g.Wide, 172, 206)
	size := look.Extent(l.Board.Size, cell)
	place := gameroom.Pick(g.Wide, image.Pt(margin, 160), image.Pt((g.W-size.X)/2, 430))
	p.small(g, l.Board, 0, place.X, place.Y, cell)
	x, room := margin, gameroom.Upright
	title, says := 220, 296
	if g.Wide {
		x, title, says = place.X+size.X+60, 240, 330
		room = g.W - margin - x
	}
	g.Say(l.Title, x, title, room, titlePx, canvas.SerifBold, canvas.Start)
	y := g.Tell(l.Says, x, says, room, px, step, gameroom.Pick(g.Wide, 6, 2), canvas.Sans, canvas.Start)
	y = gameroom.Pick(g.Wide, y+30, 1800)
	y = g.Tell(l.Under, x, y, room, underPx, underStep, gameroom.Pick(g.Wide, 5, 1), canvas.Sans, canvas.Start)
	if l.More != "" {
		g.Tell(l.More, x, gameroom.Pick(g.Wide, y+30, y), room, underPx, underStep, gameroom.Pick(g.Wide, 5, 1), canvas.Sans, canvas.Start)
	}
	gameroom.Arrows(g, x, gameroom.Pick(g.Wide, 1330, 1890), room, at, pages)
}
