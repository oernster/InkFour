// Package speed times the pages, a drop and the computer's moves; it holds no checks.
package speed

import (
	"fmt"
	"image"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfour/internal/application"
	"inkfour/internal/application/sample"
	"inkfour/internal/domain/search"
	"inkfour/internal/ui/look"
	"inkfour/internal/ui/paint"
	"inkfour/internal/ui/shot"
)

var (
	size  = image.Pt(screens.ShortSide, screens.LongSide)
	panel = make([]byte, qtfb.Bytes(size))
	turns = map[surface.Layout]qtfb.Turn{surface.Portrait: qtfb.TurnNone, surface.Landscape: qtfb.TurnLeft}
)

func painters(b *testing.B) paint.Painters {
	b.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	art, err := look.New(fonts)
	if err != nil {
		b.Fatal(err)
	}
	return paint.New(fonts, art, screens.About{})
}

// NFR-SPEED-001: from a tap to the frame handed to AppLoad. "first" has nothing kept from a page before.
func BenchmarkPages(b *testing.B) {
	kept := painters(b)
	for _, s := range shot.All() {
		for l, turn := range turns {
			for name, fresh := range map[string]bool{"first": true, "again": false} {
				b.Run(fmt.Sprintf("%s/%s/%s", name, s.Name, l), func(b *testing.B) {
					for b.Loop() {
						by := kept
						if fresh {
							b.StopTimer()
							by = painters(b)
							b.StartTimer()
						}
						if err := qtfb.Pack(panel, s.Draw(by.For(l)).Frame, size, turn); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}

// NFR-SPEED-003 and NFR-CANCEL-001: a whole move of each level, then how long one goes on once it is halted.
func BenchmarkMoves(b *testing.B) {
	for l := range search.Levels {
		k := sample.New()
		k.Chooses(tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, int(search.Levels)+int(l)))
		k.Drops("4")
		job, ok := k.Job()
		if !ok || job.Level != l {
			b.Fatalf("level %d is asked for %+v", l, job)
		}
		think := application.NewThinker(time.Now)
		b.Run(l.Name(), func(b *testing.B) {
			for b.Loop() {
				if _, err := think.Think(job, func() bool { return false }); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(l.Name()+"-halted", func(b *testing.B) {
			for b.Loop() {
				began := time.Now()
				if _, err := think.Think(job, func() bool { return time.Since(began) > time.Millisecond }); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
