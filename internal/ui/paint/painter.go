// Package paint draws InkFour's pages in each layout. Every place, size and word is that of the approved drawings;
// what is the same in every board game's app is drawn by the shared gameroom.
package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
	"inkfour/internal/ui/look"
)

type page = gameroom.Page

// Painter draws in one layout. One goroutine uses it, as it does the art and the fonts.
type Painter struct {
	*gameroom.Painter
	art  *look.Art
	look application.Look // of the page being drawn
}

// Painters are those of both layouts.
type Painters struct{ gameroom.Both[*Painter] }

// All that is beside a board on its side.
const panelX, panelW = 1610, 510

// New is the painters of an app that calls itself so.
func New(f *canvas.Fonts, art *look.Art, about screens.About) Painters {
	kit := gameroom.Kit{Name: application.Name, Motto: application.Motto, Mark: about.Mark, Left: panelX, Room: panelW}
	return Painters{gameroom.Pair(func(l surface.Layout) *Painter { return &Painter{Painter: gameroom.New(f, l, kit), art: art} })}
}

// App is what the run loop runs: the desk as it is drawn, with what looks for the computer's moves.
func (p Painters) App(d *application.Desk, think func(application.Job, func() bool) (int, error)) gameloop.App[application.Job, int] {
	return gameloop.App[application.Job, int]{
		Desk: d, Job: d.Job, Think: think, Took: d.Took,
		Page: func(l surface.Layout) gameroom.Drawn { return p.For(l).Page(d) },
		Room: func(l surface.Layout) *gameroom.Painter { return p.For(l).Painter },
	}
}

// Page draws the page that is showing.
func (p *Painter) Page(d *application.Desk) gameroom.Drawn {
	const ratings = "Ratings are worked out on this tablet from its own games. They mean nothing beyond it. Games against the computer, with a guest or with help do not count."
	const figure = 165 // from one column of a player's tables to the next
	g := p.Begin()
	p.look = d.Look()
	note := d.Note()
	var box *writing.Box
	switch d.Page() {
	case gamedesk.Front:
		p.front(g, d.Front())
	case gamedesk.New:
		p.setup(g, d.Setup())
	case gamedesk.Play, gamedesk.Trying, gamedesk.Replay:
		note = "" // the page has a place of its own for it
		p.table(g, d)
	case gamedesk.Games:
		gameroom.Games(p.Painter, g, d.Games(gameroom.GamesEach), p.thumb)
	case gamedesk.Players:
		p.Players(g, d.Everyone(gameroom.PlayersEach(g.Wide)), ratings)
	case gamedesk.Player:
		p.Player(g, d.Player(), figure)
	case gamedesk.Naming:
		box = p.Naming(g, d.Naming(), "first", p.piece(g, four.First))
	case gamedesk.Looks:
		p.equipment(g, d)
	case gamedesk.How:
		p.lesson(g, d)
	}
	return p.Ends(g, note, box)
}

// small draws a board as a picture of itself.
func (p *Painter) small(g *page, b four.Board, starter, x, y, cell int) {
	p.art.Board(g.Canvas, look.Placed{At: image.Pt(x, y), Size: b.Size, Cell: cell}, p.look, look.Shown{Board: b, Swap: starter == 1, Ghost: gamedesk.None})
}

// thumb is a game in the list at the left of its row.
func (p *Painter) thumb(g *page, r image.Rectangle, of gamedesk.Row[application.Set]) int {
	const less = 6 // a board has a frame
	b := application.Shown(of.Game)
	room := look.Extent(four.Standard, (r.Dy()-less)/four.Standard.Rows)
	cell := (r.Dy() - less) / b.Size.Rows
	for look.Extent(b.Size, cell).X > room.X {
		cell--
	}
	size := look.Extent(b.Size, cell)
	p.small(g, b, of.Game.Starter, r.Min.X+(room.X-size.X)/2, r.Min.Y+(r.Dy()-size.Y)/2, cell)
	return r.Min.X + room.X
}

func (p *Painter) piece(g *page, side four.Side) func(image.Rectangle) {
	return func(r image.Rectangle) { p.art.Counter(g.Canvas, r, p.look, side) }
}

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

const margin = gamepage.Margin
