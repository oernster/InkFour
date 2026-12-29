package application

import (
	"time"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkfour/internal/domain/four"
)

// Keeper is where the state is kept.
type Keeper interface {
	Read() (State, error)
	Write(State) error
}

// Books are the notebooks of the games, one under each game's number.
type Books interface {
	Read(number int) (ink.Book, error)
	Write(number int, b ink.Book) error
	Remove(number int) error
}

// Deps are what the desk works with. Seed answers another number each time.
type Deps struct {
	Games gamebook.Store[Set]
	State Keeper
	Books Books
	Now   func() time.Time
	Seed  func() uint64
	Log   logging.Logger
}

// What is said when saving fails.
const (
	notMade = "That could not be saved, so nothing was changed."
	notKept = "Your choices could not be saved."
)

// Ask is a question on a game's page that waits for its answer.
type Ask int

const (
	Nothing Ask = iota
	AskBack
	AskResign
	AskCasual
	AskDelete
)

// none is no column.
const none = -1

// Desk is the app as it runs. Only the run loop uses it.
type Desk struct {
	d    Deps
	s    State
	book *gamebook.Book[Set]
	kit  *notebook.Kit

	sit   *sitting.Sitting[Set] // nil while no game is open
	board four.Board
	ghost int // the column a counter shows over before it is dropped
	ask   Ask
	note  string
	why   string // why the game stands
	// tried are the moves of a branch, which began where the game stands.
	tried []int
	// failed says that the computer's search ended in a fault; tries counts those begun anew.
	failed bool
	tries  int
	// picks is the seat a player is being chosen for, none while none is.
	picks  int
	naming naming
}

// Open is the app as it was left.
func Open(d Deps) *Desk {
	t := &Desk{d: d, ghost: none, picks: none}
	s, err := d.State.Read()
	if err != nil {
		d.Log.Printf("reading what was remembered: %v", err)
	}
	t.s = s.sound()
	t.kit = notebook.NewKit(t.s.Tools, func(of notebook.Tools) {
		t.s.Tools = &of
		t.keep()
	}, d.Log)
	t.book = gamebook.Open(d.Games, d.Log, "Player 1", "Player 2")
	t.settle()
	if t.note = t.book.Note(); t.note != "" || err != nil {
		t.note, t.s.Page = gamebook.Unreadable, Front
	}
	return t
}

// settle opens again what the page that was showing needs; a page that has lost it gives way to another.
func (t *Desk) settle() {
	for i, seat := range t.s.Setup.Seats {
		if _, ok := t.book.Player(seat.Player); !ok {
			t.s.Setup.Seats[i].Player = t.book.Players()[0].ID
		}
	}
	if _, ok := t.book.Player(t.s.Player); !ok {
		t.s.Player = t.book.Players()[0].ID
	}
	switch t.s.Page {
	case Naming:
		t.s.Page = Players
	case Play, Trying, Replay:
		g, ok := t.book.Game(t.s.Game)
		if !ok {
			t.s.Page = Front
			return
		}
		at, step := t.s.Page, t.s.Step
		if t.open(g); at == Replay && g.Over() {
			t.s.Page, t.s.Step = Replay, min(max(0, step), len(g.Moves))
		}
	}
}

// keep remembers the state.
func (t *Desk) keep() {
	if err := t.d.State.Write(t.s); err != nil {
		t.d.Log.Printf("remembering: %v", err)
		if t.note == "" {
			t.note = notKept
		}
	}
}

// Page is the one showing, Note what is said on it once and Look the look in use.
func (t *Desk) Page() Page   { return t.s.Page }
func (t *Desk) Note() string { return t.note }
func (t *Desk) Look() Look   { return t.s.Look }

// Act is what a tap asks for; a number that comes with it says which one.
type Act int

const (
	GoHome Act = iota
	GoOn       // with the last unfinished game
	GoNew
	GoGames
	GoPlayers
	GoEquipment
	GoHow
	Turn // to a page of the list, or of how to play

	Column
	TakeBack
	TryMove
	Pause
	Resume
	Resign
	Yes
	No
	PlayTried
	LeaveTrying
	TryAgain
	Rematch
	MakeCasual
	Delete
	Step // of a game played through

	SeatNamed
	SeatAnother
	SeatGuest
	SeatMachine
	SeatLevel // four for each seat
	SetSize
	SetStarts
	SetClock
	SetBase  // 1 up, 0 down
	SetExtra // the same
	SetKind
	LookFirst
	Start

	Narrow   // the list, by one of its four
	OpenGame // of a number
	OpenPlayer
	AddPlayer
	Rename
	TheirGames
	OtherSize
	OtherClock
	KeepName
	TypeName // by hand, else with keys
	ClearName
	Key

	SetLook
	SetTurning

	MoveNow // these are the run loop's own
	Notes
	Menu
)

// Do does what a tap asks and remembers it.
func (t *Desk) Do(a Act, at int) {
	if t.sit != nil {
		t.sit.Touch()
	}
	if t.note = ""; a != Column {
		t.ghost = none
	}
	switch {
	case a <= Turn:
		t.goes(a, at)
	case a <= Step:
		t.plays(a, at)
	case a <= Start:
		t.sets(a, at)
	case a <= Key:
		t.people(a, at)
	case a == SetLook:
		t.s.Look = Look(at)
	case a == SetTurning:
		t.s.Turning = at == 1
	}
	t.keep()
}

// goes shows another page.
func (t *Desk) goes(a Act, at int) {
	if a == Turn {
		if t.s.Page == How {
			t.s.Told = at
		} else {
			t.s.List = at
		}
		return
	}
	t.Leave()
	t.s.List, t.picks = 0, none
	switch a {
	case GoHome:
		t.s.Page = Front
	case GoOn:
		if g := t.book.Games(func(g Game) bool { return !g.Over() }); len(g) > 0 {
			t.open(g[0])
		}
	case GoNew:
		t.s.Page = New
	case GoGames:
		t.s.Page, t.s.Filter = Games, Filter{}
	case GoPlayers:
		t.s.Page = Players
	case GoEquipment:
		t.s.Page = Equipment
	case GoHow:
		t.s.Page, t.s.Told = How, 0
	}
}

// open shows a game: one that goes on to be played, an ended one as it ended.
func (t *Desk) open(g Game) {
	t.sit = sitting.Open(t.book, t.d.Now, turn, g)
	t.why = ""
	if t.sit.Game().Paused && !g.Paused {
		t.why = "The clocks stand as they were last saved."
	}
	t.shows()
}

// shows brings the page to the game that is open.
func (t *Desk) shows() {
	g := t.sit.Game()
	t.s.Page, t.s.Game, t.s.Step = Play, g.ID, len(g.Moves)
	t.board, t.ghost, t.ask, t.failed, t.tried = board(g, len(g.Moves)), none, Nothing, false, nil
}

// Leave lets go of the game that is open; one with a clock running is paused first.
func (t *Desk) Leave() {
	if t.sit != nil && t.sit.Game().Clock.Timed() && !t.sit.Game().Over() && !t.sit.Game().Paused {
		if err := t.sit.Pause(); err != nil {
			t.note = notKept
		}
	}
	t.sit = nil
}

// Stands stops the clock while another screen shows over the game, else lets it go on.
func (t *Desk) Stands(on bool) {
	if t.sit != nil && t.ask == Nothing {
		t.sit.Stands(on)
	}
}

// machine is the computer's seat in a game, none where it has none.
func machine(g Game) int {
	for i, s := range g.Seats {
		if s.Who == played.Machine {
			return i
		}
	}
	return none
}

// Clocked is how long until the clock has to be looked at again; 0 while none runs.
func (t *Desk) Clocked() time.Duration {
	if t.sit == nil {
		return 0
	}
	return t.sit.Next()
}

// Tick looks at the clock. It answers whether more than the clock's own figure is different now.
func (t *Desk) Tick() (changed bool) {
	alone, err := t.sit.Look()
	switch {
	case err != nil:
		t.note = notMade
	case alone:
		t.why = "Nobody touched the tablet for a while."
	case t.sit.Game().Over():
		t.late()
	default:
		return false
	}
	if alone {
		t.shows()
		t.keep()
	}
	return true
}

// late shows a game whose time ran out, a branch being let go of.
func (t *Desk) late() {
	tried := t.s.Page == Trying
	if t.shows(); tried {
		t.note = "The game ended while you tried moves, so none of them was played."
	}
	t.keep()
}
