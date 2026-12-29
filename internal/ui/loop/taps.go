package loop

import (
	"context"
	"image"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
	"remarkablepro-common/ui/writing"

	"inkfour/internal/application"
	"inkfour/internal/ui/paint"
)

// tap answers a tap; gone reports that the run is over. A tap on nothing is ignored.
func (l *Loop) tap(ctx context.Context, at image.Point) (gone bool) {
	l.guard(l.boxes.Lift)
	if l.last != nil && l.desk.Turned() {
		at = opposite(at, l.last.Rect.Max)
	}
	s, ok := spots.Hit(l.spots, at, func(a paint.Act) bool { return a == application.Menu })
	if !ok {
		return false
	}
	well := l.guard(func() {
		switch s.Act {
		case application.Menu:
			l.boxes.Aside(func() { gone = l.menu(ctx, l.over, l.desk.Turned()) })
		case application.Notes:
			gone = l.notes(ctx)
		case application.MoveNow:
			l.halts()
		case application.Key:
			l.desk.Types(l.painter().Typed(s.At))
		default:
			l.desk.Do(s.Act, s.At)
		}
	})
	if !gone && well { // else the page that says so stays
		l.draw()
	}
	return gone
}

// over is the menu over the page of the game, before it is turned.
func (l *Loop) over(s screens.Session) screens.Session {
	s.Under = func() *image.RGBA { return l.painter().Page(l.desk).Frame }
	return s
}

// menu shows the corner menu over a page, turned with it for whoever sits at the other side; the clocks stand
// meanwhile. gone reports that the run is over.
func (l *Loop) menu(ctx context.Context, over screens.Over, other bool) (gone bool) {
	acts, extras := l.desk.Extras()
	labels := append(append([]string{screens.BackLabel}, extras...), "About", "Licence", screens.CloseLabel(application.Name))
	l.desk.Stands(true)
	l.settles()
	s := over(l.session())
	s.Drawer = func() screens.Drawer {
		of := l.painter().Menu(labels)
		if other {
			return turned{of}
		}
		return of
	}
	c, _ := s.MenuWith(ctx, l.t.Info, len(acts)+1, len(acts)+2, nil, nil)
	l.last = nil
	l.desk.Stands(false)
	switch {
	case c == len(labels)-1:
		l.t.Log.Printf("closed from the menu")
		return true
	case c > 0 && c <= len(acts):
		l.desk.Do(acts[c-1], 0)
	}
	return c == screens.Gone
}

// notes has the notes of the game showing written until the reader leaves them.
func (l *Loop) notes(ctx context.Context) (gone bool) {
	s := l.session()
	s.Drawer = func() screens.Drawer { return l.painter().Menu(nil) }
	l.boxes.Aside(func() {
		gone = writing.Pad{
			Screen: l.t.Screen, Session: s,
			Menu:   func(ctx context.Context, over screens.Over) bool { return l.menu(ctx, over, false) },
			Drawer: func(at surface.Layout) writing.Drawer { return l.painters.For(at).Notes() },
			Fault:  func(detail string) *image.RGBA { return l.painter().Fault(Fault, detail).Frame },
		}.Run(ctx, l.desk.Write())
	})
	l.last = nil
	return gone
}

// named is the page a name is written on, as the pen writes on it.
type named struct {
	l     *Loop
	drawn paint.Drawn
}

// named is that page where it is the one showing; nil for any other.
func (l *Loop) named() writing.Boxed {
	if l.desk.Page() == application.Naming && !l.desk.Naming().Types {
		return &named{l: l}
	}
	return nil
}

// Boxes draws the page, once what was written before is kept.
func (n *named) Boxes() []writing.Box {
	n.drawn = n.l.painter().Page(n.l.desk)
	return []writing.Box{*n.drawn.Box}
}

func (n *named) Words(int) ink.Words        { return n.l.desk.Naming().Name }
func (n *named) Put(_ int, w ink.Words)     { n.l.desk.Named(w) }
func (n *named) Jot(int) *notebook.Notebook { return n.l.desk.Jot() }
func (n *named) Keep() (says bool)          { return true } // the plate shows the name too

func (n *named) Draw(frame *image.RGBA, _ int, w ink.Words, part image.Rectangle) {
	n.l.painter().Name(frame, *n.drawn.Box, w, part)
}
