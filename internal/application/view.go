package application

import (
	"fmt"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkfour/internal/domain/four"
)

// tight is the least time for a whole game that goes without a word about the panel.
const tight = 3 * time.Minute

// Table is a game's page: the game itself, moves being tried in it or an ended one played through.
type Table struct {
	gamedesk.Table
	Board          four.Board
	Starter, Ghost int
}

// ringed is the key of the ring round the last counter.
const ringed = "Ringed: the last counter dropped."

// Table is the game's page as it stands.
func (t *Desk) Table() Table {
	g := t.Sit.Game()
	v := Table{Table: t.Desk.Table(under), Board: t.board, Starter: g.Starter, Ghost: t.ghost}
	v.Key = ringed
	switch {
	case t.S.Page == gamedesk.Trying:
		t.trying(&v)
	case t.S.Page == gamedesk.Replay:
		t.replay(&v)
	case g.Over():
		v.Said, v.Key = t.result(g), t.closing(g)
		v.Tools = []gamedesk.Act{gamedesk.GoHome, gamedesk.Rematch, gamedesk.GoGames, gamedesk.Notes}
		if g.End.Winner != played.Nobody {
			v.Plates[g.End.Winner].Tag = "won"
		}
	case g.Paused:
		t.Paused(&v.Table, "The board")
	default:
		t.playing(&v)
	}
	if len(v.Board.Moves) == 0 && v.Key == ringed {
		v.Key = ""
	}
	if t.Says != "" {
		v.Said = t.Says
	}
	return v
}

// under is the line beneath a name.
func under(g Game, seat int) string {
	if seat == g.Starter {
		return "first"
	}
	return "second"
}

// playing fills in a game that goes on.
func (t *Desk) playing(v *Table) {
	g := t.Sit.Game()
	v.Tools = []gamedesk.Act{gamedesk.GoHome}
	if t.Ask != gamedesk.Nothing {
		t.question(v)
		return
	}
	if t.canTakeBack() {
		v.Tools = append(v.Tools, gamedesk.TakeBack)
	}
	if v.Live && !g.Rated {
		v.Tools = append(v.Tools, gamedesk.TryMove)
	}
	v.Tools = append(v.Tools, gamedesk.Pause, gamedesk.Resign)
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
	case t.Failed:
		v.Fault()
	case !v.Live:
		v.Said, v.Buttons = "The computer is thinking.", []gamedesk.Button{{Label: "Move now", Act: gamedesk.MoveNow}}
	case t.ghost != gamedesk.None:
		v.Said, v.Key = fmt.Sprintf("Tap column %d again to drop it there.", t.ghost+1), "Broken ring: where the counter would go. "+v.Key
	case t.s.Straight:
		v.Said = "Tap a column to drop a counter."
	default:
		v.Said = "Tap a column to see where the counter goes."
	}
}

// question fills in what is asked with its answers.
func (t *Desk) question(v *Table) {
	if t.Ask != gamedesk.AskBack {
		t.Question(&v.Table)
		return
	}
	g, at := t.Sit.Game(), t.back()
	v.Said = t.Spoken(g, (g.Starter+at)%len(g.Seats)) + " asks to take back."
	v.Beside = fmt.Sprintf("Move %d, column %s, would go. The tablet cannot tell who taps.", at+1, g.Moves[at].Text)
	v.Answers("Agree", "Decline")
}

func (t *Desk) trying(v *Table) {
	v.Title, v.Trying, v.Live, v.Ghost, v.Board = "Trying", true, true, gamedesk.None, t.branch()
	v.Info = t.Sit.Game().Set.Size.Name() + ", " + gamedesk.Counts(t.Sit.Game())
	next := (v.Starter + len(v.Board.Moves)) % len(v.Plates)
	v.Said = fmt.Sprintf("The game itself stays at move %d.", len(t.board.Moves)+1)
	for i := range v.Plates {
		v.Plates[i].Tag = ""
	}
	if v.Live = !v.Board.Over(); v.Live {
		v.Plates[next].Tag = "to move"
	}
	v.Tools = []gamedesk.Act{gamedesk.GoHome}
	if len(t.tried) > 0 {
		v.Tools = append(v.Tools, gamedesk.TakeBack)
		v.Buttons = []gamedesk.Button{{Label: "Play this move", Act: gamedesk.PlayTried, Strong: true}}
		v.Beside = fmt.Sprintf("Only the first move tried, column %d, is played.", t.tried[0]+1)
	}
	v.Buttons = append(v.Buttons, gamedesk.Button{Label: "Back to the game", Act: gamedesk.LeaveTrying})
}

func (t *Desk) replay(v *Table) {
	g := t.Sit.Game()
	v.Steps, v.Step = len(g.Moves), t.S.Step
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
	v.Tools = []gamedesk.Act{gamedesk.GoHome, gamedesk.GoGames, gamedesk.Notes, gamedesk.Rematch}
}

// result is how a game ended, in words.
func (t *Desk) result(g Game) string {
	if g.End.Winner == played.Nobody {
		return "A draw: the board is full."
	}
	wins, loses := t.Spoken(g, g.End.Winner), t.Spoken(g, 1-g.End.Winner)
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
	case gamedesk.Machine(g) != gamedesk.None:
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

// count is a small number in words: one counter completes seven lines at most.
func count(n int) string {
	return []string{"no", "one", "two", "three", "four", "five", "six", "seven"}[n]
}
