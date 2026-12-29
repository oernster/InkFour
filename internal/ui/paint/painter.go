// Package paint draws InkFour's pages in each layout. Every place, size and word is that of the approved drawings.
package paint

import (
	"image"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
	"inkfour/internal/ui/look"
)

// Act is what a tap asks for.
type Act = application.Act

type (
	page = gamepage.Page[Act]
	tool = gamepage.Tool[Act]
)

// Drawn is a frame with what answers a tap on it. Cut are words that had no room and Box is where a name is
// written, on the page that has one.
type Drawn struct {
	Frame *image.RGBA
	Spots []spots.Spot[Act]
	Cut   []string
	Box   *writing.Box
}

// Painter draws in one layout. One goroutine uses it, as it does the art and the fonts.
type Painter struct {
	*screens.Painter
	layout surface.Layout
	shared screens.Geometry
	fonts  *canvas.Fonts
	art    *look.Art
	mark   image.Image
	look   application.Look // of the page being drawn
}

// Painters are those of both layouts.
type Painters struct{ landscape, portrait *Painter }

// New is the painters of an app that calls itself so.
func New(f *canvas.Fonts, art *look.Art, about screens.About) Painters {
	of := func(l surface.Layout) *Painter {
		g := screens.For(l, 0)
		return &Painter{Painter: screens.NewPainter(g, f), layout: l, shared: g, fonts: f, art: art, mark: about.Mark}
	}
	return Painters{of(surface.Landscape), of(surface.Portrait)}
}

// For is the painter of a layout.
func (p Painters) For(l surface.Layout) *Painter {
	if l == surface.Portrait {
		return p.portrait
	}
	return p.landscape
}

// Page draws the page that is showing.
func (p *Painter) Page(d *application.Desk) Drawn {
	g := gamepage.New[Act](p.fonts, p.layout, application.Menu)
	p.look = d.Look()
	var box *writing.Box
	switch d.Page() {
	case application.Front:
		p.front(g, d)
	case application.New:
		p.setup(g, d.Setup())
	case application.Play, application.Trying, application.Replay:
		p.table(g, d)
	case application.Games:
		p.games(g, d)
	case application.Players:
		p.players(g, d)
	case application.Player:
		p.player(g, d.Player())
	case application.Naming:
		box = p.naming(g, d.Naming())
	case application.Equipment:
		p.equipment(g, d)
	case application.How:
		p.lesson(g, d)
	}
	if n := d.Note(); n != "" && !tells(d.Page()) {
		const px, up = 34, 14 // over the foot's line
		g.Fit(n, g.W/2, g.H-gamepage.Foot-up, g.W-2*gamepage.Margin, px, gamepage.Label, canvas.SansBold, theme.Black, canvas.Middle)
	}
	return Drawn{Frame: g.Img, Spots: g.Spots, Cut: g.Cut, Box: box}
}

// tells reports whether a page says a note in a place of its own.
func tells(p application.Page) bool {
	return p == application.Play || p == application.Trying || p == application.Replay
}

// Fault is a page that says that the app itself failed; its corner still opens the menu.
func (p *Painter) Fault(title, detail string) Drawn {
	g := gamepage.New[Act](p.fonts, p.layout, application.Menu)
	g.Bars(g.W-corner, g.H-gamepage.Foot/2)
	box := g.Spots[0].Box
	return Drawn{Frame: p.Painter.Fault(title, detail, box), Spots: g.Spots}
}

const corner = 76 // from the right edge to the middle of the menu's bars

// Menu is the shared screens in this layout with the menu over the page that under draws.
func (p *Painter) Menu(under func() *image.RGBA, labels []string) screens.Drawer {
	size := image.Pt(p.shared.Width, p.shared.Height)
	s := shown{Painter: p.Painter, at: p.shared, fonts: p.fonts, under: under, labels: labels}
	s.at.Menu = gamepage.MenuRows(size, len(labels))
	return s
}

type shown struct {
	*screens.Painter
	at     screens.Geometry
	fonts  *canvas.Fonts
	under  func() *image.RGBA
	labels []string
}

func (s shown) Shared() screens.Geometry { return s.at }

func (s shown) Menu() *image.RGBA {
	frame := s.under()
	gamepage.Menu(s.fonts, frame, s.labels)
	return frame
}

func (s shown) Story(v story.View, n int) *image.RGBA {
	return s.Painter.Story(v, n, screens.BackLabel)
}

func (s shown) Licence(v story.View, n int) *image.RGBA { return s.Story(v, n) }

// Notes draws the notebook of a game.
func (p *Painter) Notes() writing.Drawer {
	const side = 120
	at := screens.Rect(p.shared.Width-corner-side/2, p.shared.Height-gamepage.Foot/2-side/2, side, side)
	return writing.New(writing.For(p.shared, at), p.fonts)
}

// small draws a board as a picture of itself.
func (p *Painter) small(g *page, b four.Board, starter, x, y, cell int) {
	p.art.Board(g.Canvas, look.Placed{At: image.Pt(x, y), Size: b.Size, Cell: cell}, p.look, look.Shown{Board: b, Swap: starter == 1, Ghost: -1})
}

func (p *Painter) piece(g *page, side four.Side) func(image.Rectangle) {
	return func(r image.Rectangle) { p.art.Counter(g.Canvas, r, p.look, side) }
}

func pick[T any](wide bool, a, b T) T {
	if wide {
		return a
	}
	return b
}

func typed(s string) ink.Words { return ink.Words{Typed: s} }

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

var home = tool{Sign: gamepage.Home, Label: "Home", Act: application.GoHome}
