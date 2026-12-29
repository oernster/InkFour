// Package fit lays out every page in both layouts and holds what a finger and an eye need of each.
package fit

import (
	"fmt"
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/screens"

	"inkfour"
	"inkfour/internal/ui/look"
	"inkfour/internal/ui/paint"
	"inkfour/internal/ui/shot"
)

func painters(t *testing.T) paint.Painters {
	t.Helper()
	about, err := screens.NewAbout(inkfour.Manifest, inkfour.Logo)
	if err != nil {
		t.Fatal(err)
	}
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	art, err := look.New(f)
	if err != nil {
		t.Fatal(err)
	}
	return paint.New(f, art, about)
}

// workers share the pages of each layout, every one with painters of its own.
const workers = 4

// NFR-TOUCH-001 with the words cut short: every page as it is drawn.
func TestEveryPageFits(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		for w := range workers {
			t.Run(fmt.Sprintf("%s-%d", l, w), func(t *testing.T) {
				t.Parallel()
				p := painters(t).For(l)
				for i, s := range shot.All() {
					if i%workers == w {
						fits(t, p, s, s.Name+"-"+string(l))
					}
				}
			})
		}
	}
}

func fits(t *testing.T, p *paint.Painter, s shot.Sample, name string) {
	t.Helper()
	d := s.Draw(p)
	for _, c := range d.Cut {
		t.Errorf("%s cuts %q", name, c)
	}
	for i, a := range d.Spots {
		if a.Box.Dx() < gamepage.Target || a.Box.Dy() < gamepage.Target {
			t.Errorf("%s: %v of %v is too small to tap", name, a.Box, a.Act)
		}
		if !a.Box.In(d.Frame.Rect) {
			t.Errorf("%s: %v of %v is off the page", name, a.Box, a.Act)
		}
		for _, b := range d.Spots[i+1:] {
			if a.Box.Overlaps(b.Box) {
				t.Errorf("%s: %v of %v is under %v of %v", name, a.Box, a.Act, b.Box, b.Act)
			}
		}
	}
	testkit.Golden(t, name, less(d.Frame))
}

// less is a frame at a fifth of its size, each pixel the mean of those it stands for: a golden of a photograph
// weighs megabytes otherwise.
func less(f *image.RGBA) *image.RGBA {
	const by, channels = 5, 4
	out := image.NewRGBA(image.Rect(0, 0, f.Rect.Dx()/by, f.Rect.Dy()/by))
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			for c := range channels {
				sum := 0
				for dy := range by {
					for dx := range by {
						sum += int(f.Pix[f.PixOffset(x*by+dx, y*by+dy)+c])
					}
				}
				out.Pix[out.PixOffset(x, y)+c] = uint8(sum / (by * by))
			}
		}
	}
	return out
}
