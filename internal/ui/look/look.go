// Package look is what the board and the counters look like. The walnut ones are pictures made by tools/looks.py;
// the plain and the high contrast ones are drawn here, in the hues the panel shows as they are.
package look

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // the boards
	_ "image/png"  // the counters
	"io/fs"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
)

//go:embed art
var art embed.FS

// Edge is how wide the frame is beside the cells of a board at its full size.
const Edge = 30

// Tiny is a board only a sign shows.
var Tiny = four.Size{Columns: 2, Rows: 2}

// cells are how large a cell is on a game's page: what the page has room for (FR-040).
var cells = map[four.Size]int{Tiny: 210, {Columns: 5, Rows: 4}: 294, {Columns: 6, Rows: 5}: 245, {Columns: 7, Rows: 6}: 210, {Columns: 8, Rows: 7}: 180}

// Full is the cell of a size on a game's page.
func Full(s four.Size) int { return cells[s] }

// Parts of a cell.
const (
	slot, counter       = 0.425, 0.405
	ghost               = 0.26
	ghostRing, dashes   = 0.38, 12
	thin, ringed, wide  = 1.0 / 60, 0.031, 0.074
	hoop, middle        = 0.22, 0.09
	barLong, barTall    = 0.48, 0.105
	winRing, winOver    = 0.43, 0.42
	winEdge, winInner   = 0.075, 0.05
	lineEdge, lineInner = 0.13, 0.08
	degrees, dash       = 30, 18
)

type boardKey struct {
	look application.Look
	size four.Size
	cell int
}

type counterKey struct {
	look application.Look
	side four.Side
	px   int
}

// Art draws boards and counters, keeping each it has made: one goroutine uses it.
type Art struct {
	fonts    *canvas.Fonts
	pictures map[string]image.Image
	boards   map[boardKey]*image.RGBA
	counters map[counterKey]*image.RGBA
	bare     bool // a picture is missing
}

// New reads the pictures of the walnut look. Where one cannot be read the error names it and the high contrast
// look, which needs none, stands in for the walnut one.
func New(f *canvas.Fonts) (*Art, error) { return from(f, art) }

func from(f *canvas.Fonts, files fs.FS) (*Art, error) {
	a := &Art{fonts: f, pictures: map[string]image.Image{}, boards: map[boardKey]*image.RGBA{}, counters: map[counterKey]*image.RGBA{}}
	var bad error
	for _, name := range names() {
		data, err := fs.ReadFile(files, "art/"+name)
		if err == nil {
			a.pictures[name], _, err = image.Decode(bytes.NewReader(data))
		}
		if err != nil {
			bad = errors.Join(bad, fmt.Errorf("the picture %s: %w", name, err))
		}
	}
	a.bare = bad != nil
	return a, bad
}

// names are the pictures the walnut look needs.
func names() []string {
	out := sides[:]
	for s := range cells {
		out = append(out, boardOf(s))
	}
	return out
}

func boardOf(s four.Size) string { return fmt.Sprintf("%dx%d.jpg", s.Columns, s.Rows) }

// can is the look asked for, else the one that needs no picture.
func (a *Art) can(look application.Look) application.Look {
	if look == application.Walnut && a.bare {
		return application.HighContrast
	}
	return look
}

var sides = [2]string{"teal.png", "cream.png"}

// Counter draws a counter in the middle of r, as in a cell of r's size.
func (a *Art) Counter(c canvas.Canvas, r image.Rectangle, look application.Look, side four.Side) {
	look = a.can(look)
	px := min(r.Dx(), r.Dy())
	k := counterKey{look, side, px}
	img := a.counters[k]
	if img == nil {
		if look == application.Walnut {
			img = image.NewRGBA(image.Rect(0, 0, px, px))
			canvas.Over(a.fonts, img).Picture(a.pictures[sides[side]], img.Rect)
		} else {
			img = a.marked(look, side, px)
		}
		a.counters[k] = img
	}
	at := r.Min.Add(r.Size().Sub(img.Rect.Size()).Div(2))
	c.Picture(img, image.Rectangle{Min: at, Max: at.Add(img.Rect.Size())})
}

// marked is a counter told from the other by its mark.
func (a *Art) marked(look application.Look, side four.Side, px int) *image.RGBA {
	c, n := canvas.New(a.fonts, px, px), float64(px)
	m := n / 2
	switch {
	case look == application.Plain && side == four.First:
		c.Disc(m, m, counter*n, theme.Black)
		c.Disc(m, m, (counter-thin)*n, theme.Cyan)
		c.Ring(m, m, hoop*n, ringed*n, theme.Black)
	case look == application.Plain:
		c.Disc(m, m, counter*n, theme.Black)
		c.Disc(m, m, (counter-thin)*n, theme.Purple)
		c.Line(m-(barLong-barTall)*n/2, m, m+(barLong-barTall)*n/2, m, barTall*n, theme.White)
	case side == four.First:
		c.Disc(m, m, counter*n, theme.Black)
	default:
		c.Disc(m, m, counter*n, theme.Black)
		c.Disc(m, m, (counter-wide)*n, theme.White)
		c.Disc(m, m, middle*n, theme.Black)
	}
	return c.Img
}

// Extent is how large a board with its frame is at a size of cell.
func Extent(s four.Size, cell int) image.Point {
	e := edge(s, cell)
	return image.Pt(s.Columns*cell+2*e, s.Rows*cell+2*e)
}

func edge(s four.Size, cell int) int {
	return int(math.Round(Edge * float64(cell) / float64(cells[s])))
}

func (a *Art) empty(k boardKey) *image.RGBA {
	if b := a.boards[k]; b != nil {
		return b
	}
	size := Extent(k.size, k.cell)
	var img *image.RGBA
	if k.look == application.Walnut {
		img = canvas.Fit(a.pictures[boardOf(k.size)], size)
	} else {
		const round, line, slotLine = 30, 6, 3
		scale := float64(k.cell) / float64(cells[k.size])
		c := canvas.NewWhite(a.fonts, size.X, size.Y)
		c.Panel(c.Img.Rect, round*scale, max(2, math.Round(line*scale)), theme.White, theme.Black)
		ground := theme.White
		if k.look == application.HighContrast {
			ground = theme.Grey
		}
		b := Placed{Size: k.size, Cell: k.cell}
		for x := range k.size.Columns {
			for y := range k.size.Rows {
				m := b.Middle(four.Cell{Column: x, Row: y})
				c.Disc(m[0], m[1], slot*float64(k.cell), theme.Black)
				c.Disc(m[0], m[1], slot*float64(k.cell)-max(1, slotLine*scale), ground)
			}
		}
		img = c.Img
	}
	a.boards[k] = img
	return img
}

// Placed is where a board is drawn: its frame's upper left corner and the size of its cells.
type Placed struct {
	At   image.Point
	Size four.Size
	Cell int
}

// Middle is the middle of a cell.
func (b Placed) Middle(c four.Cell) [2]float64 {
	e, k := float64(edge(b.Size, b.Cell)), float64(b.Cell)
	return [2]float64{float64(b.At.X) + e + (float64(c.Column)+0.5)*k, float64(b.At.Y) + e + (float64(b.Size.Rows-c.Row)-0.5)*k}
}

// Column is what a column takes across the page.
func (b Placed) Column(i int) (from, to int) {
	from = b.At.X + edge(b.Size, b.Cell) + i*b.Cell
	return from, from + b.Cell
}

// Shown is a board as it is to be drawn: Swap where the player who moved first has the second colour, Ring round
// the last counter and Ghost over a column, below 0 for none.
type Shown struct {
	four.Board
	Swap, Ring bool
	Ghost      int
}

// Board draws a board with its counters, marking the lines that won.
func (a *Art) Board(c canvas.Canvas, b Placed, look application.Look, s Shown) {
	look = a.can(look)
	img := a.empty(boardKey{look, b.Size, b.Cell})
	c.Picture(img, img.Rect.Add(b.At))
	k := float64(b.Cell)
	put := func(at four.Cell, side four.Side, px int) {
		if s.Swap {
			side = side.Other()
		}
		m := b.Middle(at)
		r := image.Rect(0, 0, px, px).Add(image.Pt(int(math.Round(m[0]))-px/2, int(math.Round(m[1]))-px/2))
		a.Counter(c, r, look, side)
	}
	for x := range b.Size.Columns {
		for y := range b.Size.Rows {
			at := four.Cell{Column: x, Row: y}
			if side := s.At(at); side != four.None {
				put(at, side, b.Cell)
			}
		}
	}
	won := s.Won()
	for _, w := range won {
		from, to := b.Middle(w[0]), b.Middle(w[len(w)-1])
		c.Line(from[0], from[1], to[0], to[1], k*lineEdge, theme.Black)
		c.Line(from[0], from[1], to[0], to[1], k*lineInner, theme.Yellow)
	}
	for _, w := range won {
		for _, at := range w {
			m := b.Middle(at)
			c.Ring(m[0], m[1], k*winRing, k*winEdge, theme.Black)
			c.Ring(m[0], m[1], k*winOver, k*winInner, theme.Yellow)
		}
	}
	if last, ok := s.Last(); ok && s.Ring && len(won) == 0 {
		a.ring(c, b.Middle(last), k, look)
	}
	if s.Ghost >= 0 {
		at := four.Cell{Column: s.Ghost, Row: s.Height(s.Ghost)}
		col := theme.White
		if look == application.Plain {
			col = theme.Black
		}
		m := b.Middle(at)
		for i := range dashes {
			c.Polyline(arc(m, k*ghostRing, float64(i*degrees), dash), 9, func(int) color.Color { return col })
		}
		put(at, s.Turn(), int(2*ghost*k))
	}
}

// ring goes round the last counter in black and white, so that it shows on any ground.
func (a *Art) ring(c canvas.Canvas, m [2]float64, k float64, look application.Look) {
	if look == application.Walnut {
		c.Ring(m[0], m[1], k*0.455, 13, theme.Black)
		c.Ring(m[0], m[1], k*0.44, 6, theme.White)
		return
	}
	c.Ring(m[0], m[1], k*0.45, k*0.045, theme.White)
	c.Ring(m[0], m[1], k*0.488, k*0.045, theme.Black)
}

func arc(m [2]float64, r, from, over float64) (out [][2]float64) {
	const steps = 4
	for i := range steps + 1 {
		t := (from + over*float64(i)/steps) * math.Pi / 180
		out = append(out, [2]float64{m[0] + r*math.Cos(t), m[1] + r*math.Sin(t)})
	}
	return out
}
