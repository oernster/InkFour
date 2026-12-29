package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/theme"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
	"inkfour/internal/ui/look"
)

// The pictures over the names on the front page, each in a place of its own.

func inRow(r image.Rectangle, n int, each func(i int, at image.Rectangle)) {
	const apart = 16
	k := min(r.Dy(), (r.Dx()-apart*(n-1))/n)
	left := r.Min.X + (r.Dx()-n*k-apart*(n-1))/2
	for i := range n {
		each(i, rect(left+i*(k+apart), r.Min.Y+(r.Dy()-k)/2, k, k))
	}
}

func (p *Painter) newMark(g *page, r image.Rectangle) {
	inRow(r, four.Line, func(i int, at image.Rectangle) {
		p.art.Counter(g.Canvas, at, p.look, four.Side(i/(four.Line-1)))
	})
}

func (p *Painter) gamesMark(g *page, r image.Rectangle) {
	texts := []string{"2131475", "4455", "1122335566774"}
	const apart, around = 20, 60
	cell := min((r.Dy()-8)*10/66, (r.Dx()-around)/(len(texts)*four.Standard.Columns))
	size := look.Extent(four.Standard, cell)
	left := r.Min.X + (r.Dx()-len(texts)*size.X-(len(texts)-1)*apart)/2
	for i, t := range texts {
		moves, _ := four.Read(t)
		b, _ := four.Played(four.Standard, moves)
		p.small(g, b, 0, left+i*(size.X+apart), r.Min.Y+(r.Dy()-size.Y)/2, cell)
	}
}

func (p *Painter) playersMark(g *page, r image.Rectangle) {
	k := float64(min(r.Dy(), 200))
	y := float64(r.Min.Y+r.Max.Y) / 2
	for i := range 2 {
		m := float64(r.Min.X+r.Max.X)/2 + float64(i*2-1)*k*.62
		g.Ring(m, y-k*.2, k*.19, 7, theme.Black)
		body := func(by float64) [][2]float64 { return half(m, y+k*.45, k*.42-by) }
		g.Polygon(body(0), theme.Black)
		g.Polygon(body(7), theme.White)
		g.Fill(image.Rect(int(m-k*.42), int(y+k*.45)-7, int(m+k*.42), int(y+k*.45)), theme.Black)
		c := int(k * .34)
		p.art.Counter(g.Canvas, rect(int(m)-c/2, int(y+k*.1), c, c), p.look, four.Side(i))
	}
}

func (p *Painter) looksMark(g *page, r image.Rectangle) {
	inRow(r, int(application.Looks), func(i int, at image.Rectangle) {
		b := look.Placed{At: at.Min, Size: look.Tiny}
		b.Cell = at.Dx() * look.Full(b.Size) / look.Extent(b.Size, look.Full(b.Size)).X
		moves, _ := four.Read("12")
		of, _ := four.Played(b.Size, moves)
		b.At.Y += (at.Dy() - look.Extent(b.Size, b.Cell).Y) / 2
		p.art.Board(g.Canvas, b, application.Look(i), look.Shown{Board: of, Ghost: -1})
	})
}

func (p *Painter) howMark(g *page, r image.Rectangle) {
	k := min(r.Dy()/2, 110)
	m := (r.Min.X + r.Max.X) / 2
	p.art.Counter(g.Canvas, rect(m-k/2, r.Min.Y, k, k), p.look, four.First)
	x, y := float64(m), float64(r.Max.Y)
	g.Line(x, float64(r.Min.Y+k+8), x, y-24, 10, theme.Black)
	g.Polygon([][2]float64{{x - 28, y - 36}, {x + 28, y - 36}, {x, y}}, theme.Black)
}

func same(c color.Color) func(int) color.Color { return func(int) color.Color { return c } }

// half is the upper half of a circle.
func half(x, y, r float64) (out [][2]float64) {
	const steps = 24
	for i := range steps + 1 {
		a := math.Pi * float64(i) / steps
		out = append(out, [2]float64{x - r*math.Cos(a), y - r*math.Sin(a)})
	}
	return out
}
