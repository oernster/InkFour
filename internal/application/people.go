package application

import (
	"fmt"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/played"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// naming is a name being written: that of a player there is, else of a new one.
type naming struct {
	player int
	name   ink.Words
	types  bool
}

// NamePx is how many letters a typed name has at most.
const nameLetters = 16

// people answers a tap on the lists and on the players' pages.
func (t *Desk) people(a Act, at int) {
	switch a {
	case Narrow:
		t.narrows(at)
	case OpenGame:
		if g, ok := t.book.Game(at); ok {
			if t.open(g); g.Over() {
				t.s.Page = Replay
			}
		}
	case OpenPlayer:
		if t.picks != none {
			t.s.Setup.Seats[t.picks].Player, t.s.Setup.Seats[t.picks].Who = at, played.Named
			t.picks, t.s.Page = none, New
			return
		}
		t.s.Page, t.s.Player = Player, at
	case AddPlayer:
		t.naming, t.s.Page = naming{}, Naming
	case Rename:
		p, _ := t.book.Player(t.s.Player)
		t.naming, t.s.Page = naming{player: p.ID, name: p.Name, types: len(p.Name.Strokes) == 0}, Naming
	case TheirGames:
		t.s.Page, t.s.List, t.s.Filter = Games, 0, Filter{Player: t.s.Player}
	case OtherSize:
		for i, s := range four.Sizes {
			if s == t.s.Size {
				t.s.Size = four.Sizes[(i+1)%len(four.Sizes)]
				break
			}
		}
	case OtherClock:
		t.s.Timed = !t.s.Timed
	case KeepName:
		t.keepsName()
	case TypeName:
		t.naming.types = !t.naming.types
		t.naming.name = ink.Words{}
	case ClearName:
		t.naming.name = ink.Words{}
	}
}

// keepsName keeps the name written; an empty one is asked for again.
func (t *Desk) keepsName() {
	n := t.naming
	if n.name.Empty() {
		t.note = "Write a name first."
		return
	}
	if n.player != 0 {
		if err := t.book.Rename(n.player, n.name); err != nil {
			t.note = notMade
			return
		}
		t.s.Page = Player
		return
	}
	if _, err := t.book.Add(n.name); err != nil {
		t.note = notMade
		return
	}
	t.s.Page = Players
}

// NamingView is the page a name is written on.
type NamingView struct {
	Title string
	Name  ink.Words
	Types bool
}

// Naming is that page; Named puts another name there, Types enters a letter and Jot opens it for the pen.
func (t *Desk) Naming() NamingView {
	v := NamingView{Title: "Add a player", Name: t.naming.name, Types: t.naming.types}
	if t.naming.player != 0 {
		v.Title = "Change a name"
	}
	return v
}

func (t *Desk) Named(w ink.Words) { t.naming.name = w }

func (t *Desk) Types(letter string, deletes bool) {
	t.note = ""
	t.naming.name = t.naming.name.Typing(letters.Entered(t.naming.name.Typed, letter, deletes, nameLetters))
}

func (t *Desk) Jot() *notebook.Notebook { return t.kit.Jot(t.naming.name.Strokes) }

// Someone is a player in the list of them.
type Someone struct {
	ID          int
	Name        ink.Words
	Played, How string
	Rating      int
	Rated       string
}

// Listing is a page of a list: From and To of Of, with Pages in all.
type Listing struct{ Page, Pages, From, To, Of int }

// listed is the page showing of a list of n with so many to a page.
func (t *Desk) listed(n, each int) Listing {
	pages := max(1, (n+each-1)/each)
	at := min(t.s.List, pages-1)
	return Listing{Page: at, Pages: pages, From: at * each, To: min(n, (at+1)*each), Of: n}
}

// kin are the games whose ratings go together: of one size, with a clock or without.
func kin(s four.Size, timed bool) func(Game) bool {
	return func(g Game) bool { return g.Set.Size == s && g.Clock.Timed() == timed }
}

// Everyone is a page of the players with so many on it. Title asks for one where a seat waits for it.
func (t *Desk) Everyone(each int) (title string, of []Someone, l Listing) {
	title = "Players"
	if t.picks != none {
		title = "Who plays " + lower(sides[t.s.Look][t.picks]) + "?"
	}
	all := t.book.Players()
	l = t.listed(len(all), each)
	for _, p := range all[l.From:l.To] {
		s := Someone{ID: p.ID, Name: p.Name, Played: "no games yet"}
		if y := t.book.Tally(p.ID, nil); y.Games > 0 {
			s.Played, s.How = many(y.Games, "game"), fmt.Sprintf("%d won, %d drawn, %d lost", y.Won, y.Drawn, y.Lost)
		}
		r := t.book.Ratings(p.ID, kin(four.Standard, false))
		s.Rating, s.Rated = r[len(r)-1], fmt.Sprintf("%d rated", len(r)-1)
		of = append(of, s)
	}
	return title, of, l
}

// Figures are how games ended, told apart by something.
type Figures struct {
	Name string
	gamebook.Tally
}

// PlayerView is a player's page. Ratings begin with the one before the first game shown, which is number First.
type PlayerView struct {
	Name             ink.Words
	Kind             string // which boards and clocks the figures are of
	People, Computer []Figures
	Ratings          []int
	First            int
	Says             string
	Size, Clock      string
	Games            bool
}

// shownRatings is how many of the last ratings a player's page has room for.
const shownRatings = 9

// Player is the page of the player looked at.
func (t *Desk) Player() PlayerView {
	p, _ := t.book.Player(t.s.Player)
	like := kin(t.s.Size, t.s.Timed)
	count := func(name string, wanted func(g Game, seat int) bool) Figures {
		return Figures{name, t.book.Tally(p.ID, func(g Game, seat int) bool { return like(g) && wanted(g, seat) })}
	}
	person := func(g Game) bool { return machine(g) == none }
	v := PlayerView{Name: p.Name, Size: t.s.Size.Name(), Clock: "Without a clock", Games: len(t.book.Games(func(g Game) bool { return g.Has(p.ID) })) > 0}
	if t.s.Timed {
		v.Clock = "With a clock"
	}
	v.Kind = v.Size + " " + lower(v.Clock)
	v.People = []Figures{
		count("As first", func(g Game, seat int) bool { return person(g) && seat == g.Starter }),
		count("As second", func(g Game, seat int) bool { return person(g) && seat != g.Starter }),
		count("Together", func(g Game, _ int) bool { return person(g) }),
	}
	for l := range search.Levels {
		v.Computer = append(v.Computer, count(l.Name(), func(g Game, seat int) bool { return !person(g) && g.Seats[1-seat].Level == int(l) }))
	}
	v.Ratings = t.book.Ratings(p.ID, like)
	rated := len(v.Ratings) - 1
	v.First = max(0, len(v.Ratings)-shownRatings)
	v.Ratings = v.Ratings[v.First:]
	v.Says = fmt.Sprintf("Worked out on this tablet from its own games: %d rated so far.", rated)
	if Known(t.s.Size) != "draw" {
		v.Says += " On " + v.Size + " the first player has the advantage."
	}
	return v
}
