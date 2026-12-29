package application

import (
	"fmt"
	"time"

	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// sets answers a tap on the page of a new game.
func (t *Desk) sets(a Act, at int) {
	s := &t.s.Setup
	switch a {
	case SeatNamed, SeatGuest, SeatMachine:
		s.Seats[at].Who = map[Act]played.Sitter{SeatNamed: played.Named, SeatGuest: played.Guest, SeatMachine: played.Machine}[a]
	case SeatAnother:
		t.picks, t.s.Page, t.s.List = at, Players, 0
	case SeatLevel:
		s.Seats[at/int(search.Levels)].Level = at % int(search.Levels)
	case SetSize:
		s.Size = four.Sizes[at]
	case SetStarts:
		s.Starts = at
	case SetClock:
		s.Clock = clocked(gameclock.Kind(at))
	case SetBase:
		s.Clock.Base = gameclock.Step(ladder(s.Clock.Kind), s.Clock.Base, at == 1)
	case SetExtra:
		s.Clock.Extra = gameclock.Step(extras, s.Clock.Extra, at == 1)
	case SetKind:
		s.Kind = Kind(at)
	case LookFirst:
		t.s.Straight = !t.s.Straight
	case Start:
		if s.Stands() != "" {
			return
		}
		g := Game{Start: played.Start[Set]{
			Set: Set{Size: s.Size}, Seats: s.Seats[:], Starter: s.Starts, Clock: s.Clock, Rated: s.Kind != Casual, Match: s.Kind == Match,
		}}
		g.Seats = append([]played.Seat(nil), g.Seats...)
		for i := range g.Seats { // what a seat was before is no part of the game
			switch g.Seats[i].Who {
			case played.Named:
				g.Seats[i].Level = 0
			case played.Guest:
				g.Seats[i] = played.Seat{Who: played.Guest}
			case played.Machine:
				g.Seats[i].Player = 0
			}
		}
		if s.Starts == byChance {
			g.Starter = int(t.d.Seed() % 2)
		}
		t.begin(g)
	}
}

// Choice is one of a row of buttons, with a second line under some.
type Choice struct {
	Name  ink.Words
	Under string
	On    bool
}

// SeatView is who plays a side: Levels are there where the computer does.
type SeatView struct {
	Side   string
	Who    []Choice
	Levels []Choice
}

// SetupView is the page of a new game.
type SetupView struct {
	Seats                 [2]SeatView
	Sizes, Starts, Clocks []Choice
	Kinds                 []Choice
	Each, Base, Extra     string // empty where the clock has none
	BaseDown, BaseUp      bool   // whether there is another that way
	ExtraDown, ExtraUp    bool
	BaseNote              string
	Straight              bool
	Stands                string
}

// does says on a level's button what it does.
func does(l search.Level) string {
	switch l {
	case search.Beginner:
		return "makes slips"
	case search.Intermediate:
		return "4 moves deep"
	}
	b := l.Budget()
	return "up to " + gameclock.Said(b.Whole+b.Part)
}

// Known is how a board of a size ends when both sides play perfectly (RULES.md, P-1 and P-7).
func Known(s four.Size) string {
	if s == four.Sizes[0] || s == four.Sizes[1] {
		return "draw"
	}
	return "first wins"
}

func typed(s string) ink.Words { return ink.Words{Typed: s} }

func choices(on int, names ...string) (out []Choice) {
	for i, n := range names {
		out = append(out, Choice{Name: typed(n), On: i == on})
	}
	return out
}

// Setup is the page of a new game as it stands.
func (t *Desk) Setup() SetupView {
	s := t.s.Setup
	v := SetupView{Straight: t.s.Straight, Stands: s.Stands()}
	var sit [2]ink.Words
	for i, seat := range s.Seats {
		p, _ := t.book.Player(seat.Player)
		who := []Choice{{Name: p.Name}, {Name: typed("Another")}, {Name: typed("Guest")}, {Name: typed("Computer")}}
		at := map[played.Sitter]int{played.Named: 0, played.Guest: 2, played.Machine: 3}[seat.Who]
		who[at].On, sit[i] = true, who[at].Name
		v.Seats[i] = SeatView{Side: marked[t.s.Look][i], Who: who}
		if seat.Who == played.Machine {
			for l := range search.Levels {
				v.Seats[i].Levels = append(v.Seats[i].Levels, Choice{Name: typed(l.Name()), Under: does(l), On: int(l) == seat.Level})
			}
		}
	}
	for _, o := range four.Sizes {
		v.Sizes = append(v.Sizes, Choice{Name: typed(o.Name()), Under: Known(o), On: o == s.Size})
	}
	v.Starts = []Choice{{Name: sit[0], On: s.Starts == 0}, {Name: sit[1], On: s.Starts == 1}, {Name: typed("By chance"), On: s.Starts == byChance}}
	v.Clocks = choices(int(s.Clock.Kind), "None", "Per move", "Total", "Added", "Delay")
	if s.Clock.Kind == gameclock.Move {
		v.Each = "Each move"
	} else {
		v.Each = "Each player"
	}
	v.Kinds = choices(int(s.Kind), "Casual", "Rated", "Match")
	for i, under := range []string{"help allowed", "no help", "rated, two games"} {
		v.Kinds[i].Under = under
	}
	if c := s.Clock; c.Timed() {
		other := func(l []time.Duration, from time.Duration, up bool) bool { return gameclock.Step(l, from, up) != from }
		v.Base, v.BaseDown, v.BaseUp = gameclock.Said(c.Base), other(ladder(c.Kind), c.Base, false), other(ladder(c.Kind), c.Base, true)
		if c.Adds() {
			v.Extra, v.ExtraDown, v.ExtraUp = gameclock.Said(c.Extra), other(extras, c.Extra, false), other(extras, c.Extra, true)
		}
		if c.Base < tight && c.Kind != gameclock.Move {
			v.BaseNote = "The panel takes about half a second for each move."
		}
	}
	return v
}

// Looks are what the three are called and made of.
type LookView struct {
	Look       Look
	Name, What string
	On         bool
}

var looks = [Looks]struct{ name, what string }{
	{"Walnut", "Walnut and brass, teal ceramic, cream wood"},
	{"Plain", "White, cyan with a ring, purple with a bar"},
	{"High contrast", "Black, white and grey alone"},
}

// What the two sides are called in each look; marked says how to tell them apart as well.
var (
	sides  = [Looks][2]string{{"Teal", "Cream"}, {"Cyan", "Purple"}, {"Black", "White"}}
	marked = [Looks][2]string{{"Teal, with a ring", "Cream, with a dot"}, {"Cyan, with a ring", "Purple, with a bar"}, {"Black, all of it", "White, with a dot"}}
)

// Equipment is the page of looks and whether the page is turned to whoever moves.
func (t *Desk) Equipment() (of []LookView, turning bool) {
	for i, l := range looks {
		of = append(of, LookView{Look(i), l.name, l.what, Look(i) == t.s.Look})
	}
	return of, t.s.Turning
}

// Lesson is a page of how to play: a board with what it shows.
type Lesson struct {
	Title, Says, Under, More string
	Board                    four.Board
}

var told = []struct{ title, says, moves, under, more string }{
	{"Dropping", "The players take turns. Each drops one counter into a column. It falls to the lowest empty place.", "4435", "After four drops: two counters in column 4, one each in columns 3 and 5.", "Take turns to start: on most boards starting helps."},
	{"Four in a row", "Whoever first has four of their counters joined in a line wins. A longer line wins as well.", "2131475", "A row. %s has columns 2 to 5 and wins with move 7.", ""},
	{"Lines may slant", "A line may run across, up or along either slant.", "34633431455", "A slanting line. %s wins with move 11.", ""},
	{"A draw", "When the board is full and nobody has a line, the game is a draw.", "174166227341672362665415453424277135575133", "42 counters and no line of four.", ""},
}

// Lesson is the page of how to play that shows, which of them it is and how many there are.
func (t *Desk) Lesson() (l Lesson, page, pages int) {
	of := told[t.s.Told]
	moves, _ := four.Read(of.moves)
	b, _ := four.Played(four.Standard, moves)
	l = Lesson{Title: of.title, Says: of.says, Under: of.under, More: of.more, Board: b}
	if b.Winner() != four.None {
		l.Under = fmt.Sprintf(of.under, sides[t.s.Look][b.Winner()])
	}
	return l, t.s.Told, len(told)
}
