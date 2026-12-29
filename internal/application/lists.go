package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkfour/internal/domain/four"
)

// Filter narrows the list of games; the zero one wants them all. Size counts from 1.
type Filter struct{ Player, Size, Result, Kind int }

// The four ways to narrow the list, in the order of their buttons.
const (
	byPlayer = iota
	bySize
	byResult
	byKind
)

// The results to narrow by. The last two are those of a player, so they wait for one to be chosen.
var results = []struct{ button, word string }{
	{"Any result", ""}, {"Unfinished", "unfinished "}, {"Finished", "finished "}, {"Draws", "drawn "}, {"Won", "won "}, {"Lost", "lost "},
}

const (
	unfinished = iota + 1
	finished
	drawn
	won
	lost
)

var sorts = []struct{ button, word, after string }{
	{"Every kind", "", ""}, {"Casual", "casual ", ""}, {"Rated", "rated ", ""}, {"Computer", "", " against the computer"},
}

const (
	casual = iota + 1
	rated
	computer
)

// narrows goes to the next choice of one of the four.
func (t *Desk) narrows(by int) {
	f := &t.s.Filter
	t.s.List = 0
	switch by {
	case byPlayer:
		next := 0
		for i, p := range t.book.Players() {
			if f.Player == 0 && i == 0 || next == none {
				next = p.ID
				break
			}
			if p.ID == f.Player {
				next = none
			}
		}
		if f.Player = max(0, next); f.Player == 0 && f.Result >= won {
			f.Result = 0
		}
	case bySize:
		f.Size = (f.Size + 1) % (len(four.Sizes) + 1)
	case byResult:
		of := len(results)
		if f.Player == 0 {
			of = won
		}
		f.Result = (f.Result + 1) % of
	case byKind:
		f.Kind = (f.Kind + 1) % len(sorts)
	}
}

// wants reports whether a game is one to list.
func (f Filter) wants(g Game) bool {
	if f.Player != 0 && !g.Has(f.Player) || f.Size != 0 && g.Set.Size != four.Sizes[f.Size-1] {
		return false
	}
	switch f.Kind {
	case casual:
		if g.Rated {
			return false
		}
	case rated:
		if !g.Rated {
			return false
		}
	case computer:
		if machine(g) == none {
			return false
		}
	}
	if f.Result <= unfinished || !g.Over() {
		return f.Result == 0 || f.Result == unfinished && !g.Over()
	}
	theirs := func(seat int) bool {
		return seat != played.Nobody && g.Seats[seat].Who == played.Named && g.Seats[seat].Player == f.Player
	}
	switch f.Result {
	case drawn:
		return g.End.Winner == played.Nobody
	case won:
		return theirs(g.End.Winner)
	case lost:
		return g.End.Winner != played.Nobody && theirs(1-g.End.Winner)
	}
	return true
}

// Row is a game in the list. How and Who are said in parts, since a name may be written by hand.
type Row struct {
	ID       int
	How, Who []ink.Words
	What     string
	Board    four.Board
	Starter  int
}

// GamesView is a page of the list: Narrowed are its four buttons, None what is said where no game fits.
type GamesView struct {
	Narrowed []Choice
	Rows     []Row
	None     string
	Listing
}

// Games is the page of the list showing, with so many games on it.
func (t *Desk) Games(each int) GamesView {
	f := t.s.Filter
	v := GamesView{Narrowed: []Choice{
		{Name: typed("Everyone"), Under: "by player"}, {Name: typed("Every size"), Under: "by board"},
		{Name: typed(results[f.Result].button), Under: "by result"}, {Name: typed(sorts[f.Kind].button), Under: "by kind"},
	}}
	p, chosen := t.book.Player(f.Player)
	if chosen {
		v.Narrowed[byPlayer].Name = p.Name
	}
	if f.Size != 0 {
		v.Narrowed[bySize].Name = typed(four.Sizes[f.Size-1].Name())
	}
	all := t.book.Games(f.wants)
	v.Listing = t.listed(len(all), each)
	for _, g := range all[v.From:v.To] {
		v.Rows = append(v.Rows, t.row(g))
	}
	if len(all) == 0 {
		v.None = "No " + results[f.Result].word + sorts[f.Kind].word + "games" + sorts[f.Kind].after
		if f.Size != 0 {
			v.None += " on " + four.Sizes[f.Size-1].Name()
		}
		if chosen {
			if v.None += " with "; p.Name.Typed != "" {
				v.None += p.Name.Typed
			} else {
				v.None += "that player"
			}
		}
	}
	return v
}

// row is a game as a list and the front page show it.
func (t *Desk) row(g Game) Row {
	r := Row{ID: g.ID, What: about(g), Board: board(g, len(g.Moves)), Starter: g.Starter, How: []ink.Words{typed("Unfinished")}}
	one, two := t.called(g, 0), t.called(g, 1)
	if m := machine(g); m == 0 {
		one, two = two, one
	}
	r.Who = []ink.Words{one, typed(" against "), two}
	if g.Over() {
		if r.How = []ink.Words{typed("Draw")}; g.End.Winner != played.Nobody {
			r.How = []ink.Words{t.name(g, g.End.Winner), typed(" won")}
		}
	}
	return r
}

// name is who has a seat and called the same with the computer's level.
func (t *Desk) name(g Game, at int) ink.Words {
	switch s := g.Seats[at]; s.Who {
	case played.Guest:
		return typed("Guest")
	case played.Machine:
		return typed("Computer")
	default:
		p, _ := t.book.Player(s.Player)
		return p.Name
	}
}

func (t *Desk) called(g Game, at int) ink.Words {
	w := t.name(g, at)
	if g.Seats[at].Who == played.Machine {
		w = typed("Computer, " + level(g, at))
	}
	return w
}

// spoken is who has a seat in a sentence: a name written by hand gives way to the colour of the counters.
func (t *Desk) spoken(g Game, at int) string {
	if w := t.name(g, at); w.Typed != "" {
		return w.Typed
	}
	return sides[t.s.Look][at]
}

// kindly is what a game counts for in a word.
func kindly(g Game) string {
	if g.Rated {
		return "rated"
	}
	return "casual"
}

// about is a game's size, kind and how far it is.
func about(g Game) string {
	far := fmt.Sprintf("move %d", len(g.Moves)+1)
	if g.Over() {
		far = many(len(g.Moves), "move")
	}
	return fmt.Sprintf("%s, %s, %s", g.Set.Size.Name(), kindly(g), far)
}

func many(n int, of string) string {
	if n == 1 {
		return "1 " + of
	}
	return fmt.Sprintf("%d %ss", n, of)
}

func lower(s string) string { return strings.ToLower(s[:1]) + s[1:] }

// FrontView is the front page: Open is the game to go on with, if there is one. A list with nothing in it is
// left out.
type FrontView struct {
	Open    *Row
	Turn    []string
	More    string
	Games   string
	Players string
}

// Front is the front page.
func (t *Desk) Front() (v FrontView) {
	all := t.book.Games(nil)
	if len(all) > 0 {
		v.Games = fmt.Sprintf("%d kept", len(all))
	}
	v.Players = many(len(t.book.Players()), "name") + ", local ratings"
	going := t.book.Games(func(g Game) bool { return !g.Over() })
	if len(going) == 0 {
		return v
	}
	g := going[0]
	r := t.row(g)
	clock := "no clock"
	if g.Clock.Timed() {
		clock = "with a clock"
	}
	v.Open = &r
	v.Turn = []string{fmt.Sprintf("Move %d", len(g.Moves)+1), t.spoken(g, turn(g)) + " to move", fmt.Sprintf("%s, %s, %s", g.Set.Size.Name(), kindly(g), clock)}
	switch more := len(going) - 1; more {
	case 0:
	case 1:
		v.More = "1 more unfinished game is under Games."
	default:
		v.More = fmt.Sprintf("%d more unfinished games are under Games.", more)
	}
	return v
}

// Write opens the notes of the game that is showing.
func (t *Desk) Write() *notebook.Notebook {
	g := t.sit.Game()
	return t.kit.Open(fmt.Sprintf("Game %d, %s", g.ID, about(g)), notebook.Place{
		Read:  func() (ink.Book, error) { return t.d.Books.Read(g.ID) },
		Write: func(b ink.Book) error { return t.d.Books.Write(g.ID, b) },
	})
}
