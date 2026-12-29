// Package loop runs InkFour: it draws the page showing in the layout the tablet is held in, answers taps from the
// places the frame was drawn with, has the computer's moves looked for beside it and keeps an eye on the clocks.
package loop

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
	"remarkablepro-common/ui/writing"

	"inkfour/internal/application"
	"inkfour/internal/ui/paint"
)

// Fault titles the page that says that the app itself failed.
const Fault = application.Name + " has a fault"

// Tablet is what the app runs on, as its composition root hands it over.
type Tablet struct {
	Screen writing.Screen
	Log    logging.Logger
	// After waits; time.After in production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	Info  screens.Info
}

// Think looks for the computer's move until halted says so, as application.Thinker does.
type Think func(j application.Job, halted func() bool) (column int, err error)

// Loop runs one session. Only its own goroutine touches it; a search answers through a channel.
type Loop struct {
	t        Tablet
	desk     *application.Desk
	painters paint.Painters
	think    Think

	spots []spots.Spot[paint.Act]
	last  *image.RGBA // as it shows; nil after another screen
	page  application.Page
	boxes *writing.Boxes // of the page a name is written on

	search *search
	found  chan answer
	clock  <-chan time.Time
	holds  func() // lets the tablet sleep again; nil while no clock holds it awake
}

// New is the run of a desk on a tablet.
func New(t Tablet, d *application.Desk, p paint.Painters, think Think) *Loop {
	return &Loop{t: t, desk: d, painters: p, think: think, boxes: writing.NewBoxes(t.Screen, t.After, t.Log), found: make(chan answer, 1)}
}

// Run shows the app until ctx ends, the window closes or the menu closes it. A search is over and a game with a
// clock paused before it returns.
func (l *Loop) Run(ctx context.Context) {
	defer l.ends()
	l.draw()
	for {
		l.settles()
		select {
		case <-ctx.Done():
			return
		case <-l.t.Screen.Closed():
			return
		case <-l.t.Screen.Turns():
			l.draw()
		case <-l.clock:
			l.guard(func() { l.desk.Tick() })
			l.draw()
		case a := <-l.found:
			left := l.search.left
			if l.search = nil; !left {
				l.guard(func() { l.desk.Took(a.job, a.column, a.err) })
				l.draw()
			}
		case <-l.boxes.Settling:
			l.guard(l.boxes.Settle)
		case <-l.boxes.Saving:
			l.guard(func() {
				if l.boxes.Save() {
					l.again()
				}
			})
		case <-l.t.Screen.Hands(): // they undo in a notebook alone
		case p := <-l.t.Screen.Pens():
			taps := false
			if l.guard(func() { taps = l.boxes.Pen(p) }); taps && l.tap(ctx, p.At) {
				return
			}
		case p := <-l.t.Screen.Taps():
			if l.tap(ctx, p) {
				return
			}
		}
	}
}

// ends lets go of all there is before the run is over.
func (l *Loop) ends() {
	l.guard(func() { l.boxes.Turn(nil) })
	l.guard(l.desk.Leave)
	l.settles()
	if l.search != nil {
		<-l.found
	}
}

// settles has the search and the clock follow what the desk has become.
func (l *Loop) settles() {
	l.searches()
	l.clock = nil
	wait := l.desk.Clocked()
	if wait > 0 {
		l.clock = l.t.After(wait)
	}
	switch {
	case wait > 0 && l.holds == nil:
		l.holds = l.t.Awake()
	case wait == 0 && l.holds != nil:
		l.holds()
		l.holds = nil
	}
}

func (l *Loop) painter() *paint.Painter { return l.painters.For(l.t.Screen.Layout()) }

// draw shows the page: where it is the one that shows already, only what is different on it.
func (l *Loop) draw() {
	l.guard(func() {
		b := l.named()
		l.boxes.Turn(b)
		var d paint.Drawn
		if b != nil {
			d = b.(*named).drawn
		} else {
			d = l.painter().Page(l.desk)
		}
		l.shows(d, l.page == l.desk.Page() && b == nil)
	})
}

// again shows what is different on a page being written on, without a change of refresh, which would hold the pen up.
func (l *Loop) again() { l.shows(l.painter().Page(l.desk), true) }

func (l *Loop) shows(d paint.Drawn, parts bool) {
	if l.desk.Turned() {
		turn(d.Frame)
	}
	was := l.last
	l.spots, l.last, l.page = d.Spots, d.Frame, l.desk.Page()
	l.boxes.Shown(d.Frame)
	if !parts || was == nil || was.Rect != d.Frame.Rect {
		l.session().Show(d.Frame)
		return
	}
	for _, part := range changed(was, d.Frame) {
		if err := l.t.Screen.ShowPart(d.Frame, part); err != nil {
			l.t.Log.Printf("showing a part: %v", err)
		}
	}
}

// session runs the shared screens on this app's screen.
func (l *Loop) session() screens.Session {
	return screens.Session{Screen: l.t.Screen, After: l.t.After, Guard: func(work func()) { l.guard(work) }, Log: l.t.Log}
}

// guard runs work, turning a panic into a log line and a page that says so. It answers whether there was none.
func (l *Loop) guard(work func()) (well bool) {
	defer func() {
		if p := recover(); p != nil {
			l.fault(fmt.Sprint(p))
		}
	}()
	work()
	return true
}

func (l *Loop) fault(detail string) {
	l.t.Log.Printf("panic: %s", detail)
	l.boxes.Fault()
	d := l.painter().Fault(Fault, detail)
	l.spots, l.last = d.Spots, nil
	l.session().Show(d.Frame)
}
