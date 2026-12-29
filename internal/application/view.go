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

// tight is the least time for a whole game that goes without a word about the panel.
const tight = 3 * time.Minute

// Plate is a player beside the board. Tag is said on the one whose turn it is or who won.
type Plate struct {
	Name              ink.Words
	Under, Clock, Tag string
}

// Button is one on a game's page besides the tools along its foot.
type Button struct {
	Label  string
	Act    Act
	Strong bool
}

// Table is a game's page: the game itself, moves being tried in it or an ended one played through.
type Table struct {
	Title, Info, Said, Key string
	Plates                 [2]Plate
	Board                  four.Board
	Starter, Ghost         int
	// Live is whether the columns answer and Covered whether the board is hidden.
	Live, Covered bool
	Buttons       []Button
	Beside        string
	Tools         []Act
	// Steps is how many moves there are to step through; Step how many show.
	Steps, Step int
	Trying      bool
}

// ringed is the key of the ring round the last counter.
const ringed = "Ringed: the last counter dropped."

// Table is the game's page as it stands.
func (t *Desk) Table() Table {
	g := t.sit.Game()
	v := Table{Title: Name, Info: about(g), Board: t.board, Starter: g.Starter, Ghost: t.ghost, Live: t.Live(), Key: ringed}
	for i := range v.Plates {
		v.Plates[i] = t.plate(g, i)
	}
	switch {
	case t.s.Page == Trying:
		t.trying(&v)
	case t.s.Page == Replay:
		t.replay(&v)
	case g.Over():
		v.Said, v.Key = t.result(g), t.closing(g)
		v.Tools = []Act{GoHome, Rematch, GoGames, Notes}
		if g.End.Winner != played.Nobody {
			v.Plates[g.End.Winner].Tag = "won"
		}
	case g.Paused:
		v.Covered, v.Key, v.Beside, v.Tools = true, "", t.why, []Act{GoHome}
		v.Said = "The board is covered."
		if g.Clock.Timed() {
			v.Said = "The clocks are stopped. The board is covered."
		}
		v.Buttons = []Button{{"Go on", Resume, true}}
	default:
		t.playing(&v)
	}
	if len(v.Board.Moves) == 0 && v.Key == ringed {
		v.Key = ""
	}
	if t.note != "" {
		v.Said = t.note
	}
	return v
}

func (t *Desk) plate(g Game, at int) Plate {
	p := Plate{Name: t.name(g, at), Under: "second"}
	if at == g.Starter {
		p.Under = "first"
	}
	switch s := g.Seats[at]; {
	case s.Who == played.Machine:
		p.Under = level(g, at)
	case g.Rated && s.Who == played.Named:
		r := t.book.Ratings(s.Player, kin(g.Set.Size, g.Clock.Timed()))
		p.Under = fmt.Sprintf("rating %d", r[len(r)-1])
	}
	if g.Clock.Timed() {
		p.Clock = gameclock.Shown(t.sit.Left(at))
	}
	if !g.Over() && at == t.sit.Turn() {
		p.Tag = "to move"
	}
	return p
}

// level is what the computer in a seat plays at.
func level(g Game, at int) string { return search.Level(g.Seats[at].Level).Name() }

// playing fills in a game that goes on.
func (t *Desk) playing(v *Table) {
	g := t.sit.Game()
	v.Tools = []Act{GoHome}
	if t.ask != Nothing {
		t.question(v)
		return
	}
	if t.canTakeBack() {
		v.Tools = append(v.Tools, TakeBack)
	}
	if v.Live && !g.Rated {
		v.Tools = append(v.Tools, TryMove)
	}
	v.Tools = append(v.Tools, Pause, Resign)
	if t.follows() {
		v.Key = "Game 1 of the match. " + v.Key
	}
	if g.Second != 0 {
		v.Key = "Game 2 of the match. " + v.Key
	}
	if g.Clock.Timed() {
		v.Key = "Clocks are up to 10 s behind. " + v.Key
	}
	switch {
	case t.failed:
		v.Said, v.Buttons = "The computer could not find a move.", []Button{{"Try again", TryAgain, true}}
	case !v.Live:
		v.Said, v.Buttons = "The computer is thinking.", []Button{{"Move now", MoveNow, false}}
	case t.ghost != none:
		v.Said, v.Key = fmt.Sprintf("Tap column %d again to drop it there.", t.ghost+1), "Broken ring: where the counter would go. "+v.Key
	case t.s.Straight:
		v.Said = "Tap a column to drop a counter."
	default:
		v.Said = "Tap a column to see where the counter goes."
	}
}

// question fills in what is asked with its answers.
func (t *Desk) question(v *Table) {
	g := t.sit.Game()
	yes, no := "Yes", "No, play on"
	v.Key = ""
	switch t.ask {
	case AskBack:
		at := t.back()
		asks := t.spoken(g, (g.Starter+at)%len(g.Seats))
		v.Said = asks + " asks to take back."
		v.Beside = fmt.Sprintf("Move %d, column %s, would go. The tablet cannot tell who taps.", at+1, g.Moves[at].Text)
		yes, no = "Agree", "Decline"
	case AskResign:
		v.Said, yes = "Resign? "+t.spoken(g, 1-t.resigns())+" then wins.", "Yes, resign"
	case AskCasual:
		v.Said, yes, no = "Make this game casual?", "Yes, make it casual", "No, keep it rated"
		v.Beside = "It then changes no rating, which cannot be undone."
	case AskDelete:
		v.Said, yes, no = "Delete this game?", "Yes, delete it", "No, keep it"
		v.Beside = "Its moves and its notes go. No result is kept."
	}
	v.Buttons = []Button{{yes, Yes, true}, {no, No, false}}
}

func (t *Desk) trying(v *Table) {
	v.Title, v.Trying, v.Live, v.Ghost, v.Board = "Trying", true, true, none, t.branch()
	v.Info = t.sit.Game().Set.Size.Name() + ", " + kindly(t.sit.Game())
	next := (v.Starter + len(v.Board.Moves)) % len(v.Plates)
	v.Said = fmt.Sprintf("The game itself stays at move %d.", len(t.board.Moves)+1)
	for i := range v.Plates {
		v.Plates[i].Tag = ""
	}
	if v.Live = !v.Board.Over(); v.Live {
		v.Plates[next].Tag = "to move"
	}
	v.Tools = []Act{GoHome}
	if len(t.tried) > 0 {
		v.Tools = append(v.Tools, TakeBack)
		v.Buttons = []Button{{"Play this move", PlayTried, true}}
		v.Beside = fmt.Sprintf("Only the first move tried, column %d, is played.", t.tried[0]+1)
	}
	v.Buttons = append(v.Buttons, Button{"Back to the game", LeaveTrying, false})
}

func (t *Desk) replay(v *Table) {
	g := t.sit.Game()
	v.Steps, v.Step = len(g.Moves), t.s.Step
	v.Board = board(g, v.Step)
	v.Said = fmt.Sprintf("After move %d of %d.", v.Step, v.Steps)
	if v.Step == 0 {
		v.Said = "Before the first move."
	}
	v.Beside = t.result(g)
	if v.Step == v.Steps {
		v.Said, v.Beside, v.Key = v.Beside, "", t.closing(g)
		if g.End.Winner != played.Nobody {
			v.Plates[g.End.Winner].Tag = "won"
		}
	} else {
		v.Plates[(g.Starter+v.Step)%len(g.Seats)].Tag = "to move"
	}
	v.Tools = []Act{GoHome, GoGames, Notes, Rematch}
}

// result is how a game ended, in words.
func (t *Desk) result(g Game) string {
	if g.End.Winner == played.Nobody {
		return "A draw: the board is full."
	}
	wins, loses := t.spoken(g, g.End.Winner), t.spoken(g, 1-g.End.Winner)
	switch lines := len(board(g, len(g.Moves)).Won()); {
	case g.End.Reason == played.Resigned:
		return fmt.Sprintf("%s wins: %s resigned.", wins, loses)
	case g.End.Reason == played.TimeUp:
		return fmt.Sprintf("%s wins: %s ran out of time.", wins, loses)
	case lines > 1:
		return fmt.Sprintf("%s wins with %s lines.", wins, count(lines))
	}
	return wins + " wins."
}

// closing is the key of an ended game with what it did to the ratings.
func (t *Desk) closing(g Game) (key string) {
	if g.End.Reason == played.Ruled && g.End.Winner != played.Nobody {
		key = "Yellow: the winning lines. "
	} else if len(g.Moves) > 0 {
		key = ringed + " "
	}
	switch {
	case g.Counts():
		return key + "Both ratings changed."
	case machine(g) != none:
		return key + "Games against the computer change no rating."
	}
	return key + "Casual: no rating changed."
}

// Again is what the tool that starts the next game says.
func (t *Desk) Again() string {
	if t.follows() {
		return "Second game"
	}
	return "Rematch"
}

// Extras are the acts of a game's own in the corner menu, with their labels.
func (t *Desk) Extras() (acts []Act, labels []string) {
	if t.s.Page != Play || t.sit == nil || t.sit.Game().Over() {
		return nil, nil
	}
	if t.sit.Game().Rated {
		acts, labels = append(acts, MakeCasual), append(labels, "Make this game casual")
	}
	return append(acts, Delete), append(labels, "Delete this game")
}

// count is a small number in words: one counter completes seven lines at most.
func count(n int) string {
	return []string{"no", "one", "two", "three", "four", "five", "six", "seven"}[n]
}
