package fit

import (
	"image"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/spots"

	"inkfour/internal/application"
	"inkfour/internal/application/sample"
	"inkfour/internal/domain/four"
	"inkfour/internal/ui/look"
)

func never(gamedesk.Act) bool { return false }

// FR-040 and FR-041: on every size in both layouts the board is on the page with a cell no smaller than a target;
// a tap anywhere on a column, from the arrow over it to the number under it, is that column.
func TestTheWholeColumnAnswers(t *testing.T) {
	t.Parallel()
	const inside, least = 5, 90
	by := painters(t)
	for n, size := range four.Sizes {
		k := sample.New()
		k.Chooses(tap.On(application.SetSize, n))
		for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
			d := by.For(l).Page(k.Desk)
			columns, next := 0, 0
			for _, s := range d.Spots {
				if s.Act != application.Column {
					continue
				}
				if columns > 0 && s.Box.Min.X != next {
					t.Errorf("%s, %s: a gap before column %d", size.Name(), l, s.At+1)
				}
				columns, next = columns+1, s.Box.Max.X
				board := size.Rows * look.Full(size)
				if s.Box.Dx() < least || s.Box.Dy() < board || !s.Box.In(d.Frame.Rect) {
					t.Errorf("%s, %s: column %d answers at %v", size.Name(), l, s.At+1, s.Box)
				}
				r := s.Box.Inset(inside)
				for _, p := range []image.Point{r.Min, {X: r.Max.X, Y: r.Min.Y}, {X: r.Min.X, Y: r.Max.Y}, r.Max} {
					if hit, ok := spots.Hit(d.Spots, p, never); !ok || hit.Act != application.Column || hit.At != s.At {
						t.Errorf("%s, %s: a tap at %v is %+v", size.Name(), l, p, hit)
					}
				}
			}
			if columns != size.Columns {
				t.Errorf("%s, %s: %d columns answer", size.Name(), l, columns)
			}
		}
	}
}
