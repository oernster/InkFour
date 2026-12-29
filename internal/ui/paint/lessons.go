package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
	"inkfour/internal/ui/look"
)

// middle is a game in the middle of it, to show a look with.
const middle = "443525364"

// equipment is the page of looks.
func (p *Painter) equipment(g *page, d *application.Desk) {
	const top, on, off = 150, 10, 3
	of, turning := d.Equipment()
	w := g.W - 2*gamepage.Margin
	moves, _ := four.Read(middle)
	b, _ := four.Played(four.Standard, moves)
	g.Titled("Equipment", application.Name, p.mark)
	for i, l := range of {
		r := rect(gamepage.Margin, top+i*480, w, 464)
		if g.Wide {
			r = gamepage.Across(rect(gamepage.Margin, top, w, 760), len(of), i, 20)
		}
		g.Box(r, float64(pick(l.On, on, off)))
		g.Spot(r, application.SetLook, int(l.Look))
		name := l.Name
		if l.On {
			name += ", in use"
		}
		cell := pick(g.Wide, 86, 66)
		at := image.Pt(r.Min.X+30, r.Min.Y+22)
		if g.Wide {
			at = image.Pt((r.Min.X+r.Max.X-look.Extent(b.Size, cell).X)/2, r.Min.Y+28)
		}
		p.art.Board(g.Canvas, look.Placed{At: at, Size: b.Size, Cell: cell}, l.Look, look.Shown{Board: b, Ghost: -1})
		if g.Wide {
			m := (r.Min.X + r.Max.X) / 2
			g.Say(name, m, r.Min.Y+636, r.Dx()-20, 46, canvas.SansBold, canvas.Middle)
			g.Tell(l.What, m, r.Min.Y+690, r.Dx()-40, 34, 42, 2, canvas.Sans, canvas.Middle)
		} else {
			g.Say(name, r.Min.X+560, r.Min.Y+180, w-600, 48, canvas.SansBold, canvas.Start)
			g.Tell(l.What, r.Min.X+560, r.Min.Y+246, w-600, 38, 50, 2, canvas.Sans, canvas.Start)
		}
	}
	y := pick(g.Wide, 940, 1606)
	g.Say("Two people at one tablet", gamepage.Margin, y+40, w, 40, canvas.SansBold, canvas.Start)
	g.Choices(rect(gamepage.Margin, y+58, w, 120), []gamepage.Choice{
		{Name: typed("Page stays as it is"), Under: "both sit on one side", On: !turning},
		{Name: typed("Turn the page to whoever moves"), Under: "facing each other", On: turning},
	}, 38, application.SetTurning, 0)
	g.Tell("The marks on the counters tell the sides apart without their colours.", gamepage.Margin, y+226, w, 34, 45, 2, canvas.Sans, canvas.Start)
	g.Along(home)
}

// lesson is a page of how to play.
func (p *Painter) lesson(g *page, d *application.Desk) {
	const titlePx, px, step, underPx, underStep, arrowW, arrowH = 56, 42, 55, 38, 50, 200, 100
	l, at, pages := d.Lesson()
	g.Titled("How to play", fmt.Sprintf("Page %d of %d", at+1, pages), p.mark)
	cell := pick(g.Wide, 172, 206)
	size := look.Extent(l.Board.Size, cell)
	place := pick(g.Wide, image.Pt(gamepage.Margin, 160), image.Pt((g.W-size.X)/2, 430))
	p.small(g, l.Board, 0, place.X, place.Y, cell)
	x, room := gamepage.Margin, wide
	title, says := 220, 296
	if g.Wide {
		x, title, says = place.X+size.X+60, 240, 330
		room = g.W - gamepage.Margin - x
	}
	g.Say(l.Title, x, title, room, titlePx, canvas.SerifBold, canvas.Start)
	y := g.Tell(l.Says, x, says, room, px, step, pick(g.Wide, 6, 2), canvas.Sans, canvas.Start)
	y = pick(g.Wide, y+30, 1800)
	y = g.Tell(l.Under, x, y, room, underPx, underStep, pick(g.Wide, 5, 1), canvas.Sans, canvas.Start)
	if l.More != "" {
		g.Tell(l.More, x, pick(g.Wide, y+30, y), room, underPx, underStep, pick(g.Wide, 5, 1), canvas.Sans, canvas.Start)
	}
	arrows := pick(g.Wide, 1330, 1890)
	g.Step(rect(x, arrows, arrowW, arrowH), -1, false, at > 0, application.Turn, at-1)
	g.Step(rect(x+room-arrowW, arrows, arrowW, arrowH), 1, false, at < pages-1, application.Turn, at+1)
	g.Along(home)
}
