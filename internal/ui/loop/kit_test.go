package loop

import (
	"context"
	"errors"
	"image"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"

	"inkfour"
	"inkfour/internal/application"
	"inkfour/internal/application/sample"
	"inkfour/internal/ui/look"
	"inkfour/internal/ui/paint"
)

// seen is what the app stood at as it last showed something.
type seen struct {
	page          application.Page
	spots         []spots.Spot[paint.Act]
	said          string
	name          bool // one is written or typed
	moves, whole  int
	parts         []image.Rectangle // since the last whole frame
	size          image.Point
	turned, fault bool
}

// panel is a screen that notes what the app stood at, on the app's own goroutine, in place of the frames.
type panel struct {
	*testkit.Screen
	of *Loop
	mu sync.Mutex
	at seen
	// boom has the next thing shown panic; fails has the screen take no more.
	boom, fails atomic.Bool
}

func (p *panel) Show(f *image.RGBA) error {
	p.notes(func(s *seen) { s.whole++; s.parts, s.size = nil, f.Rect.Max })
	return nil
}

func (p *panel) ShowPart(_ *image.RGBA, part image.Rectangle) error {
	if p.boom.Swap(false) {
		panic("a bug")
	}
	p.notes(func(s *seen) { s.parts = append(s.parts, part) })
	if p.fails.Load() {
		return errors.New("no window")
	}
	return nil
}

func (p *panel) notes(also func(*seen)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	d, s := p.of.desk, &p.at
	s.page, s.spots, s.turned, s.fault, s.said, s.moves = d.Page(), p.of.spots, d.Turned(), p.of.last == nil, "", 0
	if s.page == application.Play || s.page == application.Trying || s.page == application.Replay {
		t := d.Table()
		s.said, s.moves = t.Said, len(t.Board.Moves)
	}
	s.name = s.page == application.Naming && !d.Naming().Name.Empty()
	also(s)
}

func (p *panel) now() seen {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.at
}

// rig is the app running on a screen a test taps.
type rig struct {
	t     *testing.T
	kit   *sample.Kit
	panel *panel
	holds testkit.Holds
	log   testkit.Log
	due   chan time.Time // what every wait of the app waits for
	waits atomic.Int64   // the last one asked for
	think Think
	stop  context.CancelFunc
	done  chan struct{}
}

// answers is a computer that drops in the first column that has room.
func answers(application.Job, func() bool) (int, error) { return 0, nil }

func newRig(t *testing.T) *rig {
	return &rig{t: t, kit: sample.New(), panel: &panel{Screen: testkit.NewScreen(surface.Landscape)}, due: make(chan time.Time), think: answers, done: make(chan struct{})}
}

func (r *rig) starts() *rig {
	r.t.Helper()
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkfour.Manifest, Logo: inkfour.Logo, Subtitle: "s", Version: "1", Licence: "one line\n", Address: "a",
	})
	if err != nil {
		r.t.Fatal(err)
	}
	f, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	art, err := look.New(f)
	if err != nil {
		r.t.Fatal(err)
	}
	r.panel.of = New(Tablet{
		Screen: r.panel, Log: &r.log, Awake: r.holds.Hold, Info: info,
		After: func(d time.Duration) <-chan time.Time { r.waits.Store(int64(d)); return r.due },
	}, r.kit.Desk, paint.New(f, art, info.About), r.think)
	ctx, stop := context.WithCancel(context.Background())
	r.stop = stop
	go func() { defer close(r.done); r.panel.of.Run(ctx) }()
	r.t.Cleanup(r.ends)
	r.sees("the first page", func(s seen) bool { return s.whole == 1 })
	return r
}

// ends stops the app, which answers for nothing being left running.
func (r *rig) ends() {
	r.stop()
	testkit.Stopped(r.t, r.done)
	if n := r.holds.Held(); n != 0 {
		testkit.Eventually(r.t, "the tablet let go", func() bool { return r.holds.Held() == 0 })
	}
}

func (r *rig) sees(what string, holds func(seen) bool) seen {
	r.t.Helper()
	testkit.Eventually(r.t, what, func() bool { return holds(r.panel.now()) })
	return r.panel.now()
}

// box is where act is on the page showing.
func (r *rig) box(act paint.Act, at int) (out image.Rectangle) {
	r.t.Helper()
	r.sees("a place to tap", func(s seen) bool {
		for _, p := range s.spots {
			if p.Act == act && p.At == at {
				out = p.Box
				return true
			}
		}
		return false
	})
	if s := r.panel.now(); s.turned {
		out = image.Rectangle{Min: s.size.Sub(out.Max), Max: s.size.Sub(out.Min)}
	}
	return out
}

func middle(r image.Rectangle) image.Point { return r.Min.Add(r.Max).Div(2) }

func (r *rig) taps(act paint.Act, at int) {
	r.t.Helper()
	r.panel.Tap(middle(r.box(act, at)))
}

// drops makes a move with its two taps.
func (r *rig) drops(column int) {
	r.t.Helper()
	n := r.panel.now().moves
	r.taps(application.Column, column)
	r.sees("where it goes", func(s seen) bool { return s.said != "" && s.said[:10] == "Tap column" })
	r.taps(application.Column, column)
	r.sees("the drop", func(s seen) bool { return s.moves > n })
}

// menu opens the corner menu and taps its row.
func (r *rig) menu(row, of int) {
	r.t.Helper()
	n := r.panel.now().whole
	r.taps(application.Menu, 0)
	s := r.sees("the menu", func(s seen) bool { return s.whole > n })
	r.panel.Tap(r.at(s, middle(rows(s.size, of)[row])))
}

// at is a place as whoever the page is turned to sees it.
func (r *rig) at(s seen, p image.Point) image.Point {
	if s.turned {
		return opposite(p, s.size)
	}
	return p
}
