// Package four is the rules of four in a row: a counter dropped in a column lies on the topmost one there;
// the first line of four wins; a full board without one is a draw.
package four

import (
	"errors"
	"fmt"
	"strings"
)

// Line is how many counters in a row win, on every board.
const Line = 4

// Size is a board's.
type Size struct{ Columns, Rows int }

// Sizes are the boards there are, the smallest first.
var Sizes = []Size{{5, 4}, {6, 5}, {7, 6}, {8, 7}}

// Standard is the board a first game is offered on.
var Standard = Sizes[2]

// Name is what a size is called.
func (s Size) Name() string { return fmt.Sprintf("%d x %d", s.Columns, s.Rows) }

// Cells is how many there are.
func (s Size) Cells() int { return s.Columns * s.Rows }

// Offered reports whether there is a board of that size.
func (s Size) Offered() bool {
	for _, o := range Sizes {
		if s == o {
			return true
		}
	}
	return false
}

// Side is who moves first, else who moves second. None is neither.
type Side int

const (
	First Side = iota
	Second
	None Side = -1
)

// Other is the other side.
func (s Side) Other() Side { return First + Second - s }

// Cell is a place on a board, column and row counted from 0 at the left foot.
type Cell struct{ Column, Row int }

// Window is a line of four places.
type Window [Line]Cell

// directions are the ways a line runs: along, up and the two diagonals.
var directions = []Cell{{1, 0}, {0, 1}, {1, 1}, {1, -1}}

// Windows are every line of four on a board.
func (s Size) Windows() (out []Window) {
	for c := range s.Columns {
		for r := range s.Rows {
			for _, d := range directions {
				end := Cell{c + (Line-1)*d.Column, r + (Line-1)*d.Row}
				if end.Column >= s.Columns || end.Row >= s.Rows || end.Row < 0 {
					continue
				}
				var w Window
				for i := range w {
					w[i] = Cell{c + i*d.Column, r + i*d.Row}
				}
				out = append(out, w)
			}
		}
	}
	return out
}

// Why a move is refused.
var (
	ErrOver   = errors.New("the game is over")
	ErrFull   = errors.New("the column is full")
	ErrColumn = errors.New("there is no such column")
)

// Board is a game as its moves have left it. It is never changed: a move answers another.
type Board struct {
	Size  Size
	Moves []int // the columns played, from 0
	cells []Side
	won   []Window
}

// New is an empty board.
func New(s Size) Board {
	cells := make([]Side, s.Cells())
	for i := range cells {
		cells[i] = None
	}
	return Board{Size: s, cells: cells}
}

// At is whose counter lies in a place; None for an empty one.
func (b Board) At(c Cell) Side { return b.cells[c.Column*b.Size.Rows+c.Row] }

// Height is how many counters are in a column.
func (b Board) Height(column int) (n int) {
	for n < b.Size.Rows && b.At(Cell{column, n}) != None {
		n++
	}
	return n
}

// Turn is the side whose move it is, else would be.
func (b Board) Turn() Side { return Side(len(b.Moves) % 2) }

// Won are the lines of four the last move made. Winner is whose they are; None without one.
func (b Board) Won() []Window { return b.won }

func (b Board) Winner() Side {
	if len(b.won) == 0 {
		return None
	}
	return b.Turn().Other()
}

// Drawn reports a full board without a line.
func (b Board) Drawn() bool { return len(b.won) == 0 && len(b.Moves) == b.Size.Cells() }

// Over reports whether the game has ended.
func (b Board) Over() bool { return len(b.won) > 0 || b.Drawn() }

// Last is where the last counter lies.
func (b Board) Last() (Cell, bool) {
	if len(b.Moves) == 0 {
		return Cell{}, false
	}
	column := b.Moves[len(b.Moves)-1]
	return Cell{column, b.Height(column) - 1}, true
}

// Refuses is why a counter cannot be dropped in a column; nil where it can.
func (b Board) Refuses(column int) error {
	switch {
	case b.Over():
		return ErrOver
	case column < 0 || column >= b.Size.Columns:
		return ErrColumn
	case b.Height(column) == b.Size.Rows:
		return ErrFull
	}
	return nil
}

// Legal are the columns a counter can be dropped in.
func (b Board) Legal() (out []int) {
	for c := range b.Size.Columns {
		if b.Refuses(c) == nil {
			out = append(out, c)
		}
	}
	return out
}

// Drop is the board after a counter in a column.
func (b Board) Drop(column int) (Board, error) {
	if err := b.Refuses(column); err != nil {
		return b, err
	}
	at, side := Cell{column, b.Height(column)}, b.Turn()
	next := Board{Size: b.Size, Moves: append(b.Moves[:len(b.Moves):len(b.Moves)], column), cells: append([]Side(nil), b.cells...)}
	next.cells[column*b.Size.Rows+at.Row] = side
	next.won = next.through(at, side)
	return next, nil
}

// through are the lines of four of side that hold a place.
func (b Board) through(at Cell, side Side) (out []Window) {
	for _, d := range directions {
		for back := range Line {
			var w Window
			whole := true
			for i := range w {
				w[i] = Cell{at.Column + (i-back)*d.Column, at.Row + (i-back)*d.Row}
				whole = whole && b.holds(w[i]) && b.At(w[i]) == side
			}
			if whole {
				out = append(out, w)
			}
		}
	}
	return out
}

func (b Board) holds(c Cell) bool {
	return c.Column >= 0 && c.Column < b.Size.Columns && c.Row >= 0 && c.Row < b.Size.Rows
}

// Played is the board after moves, as far as the rules allow them; the error names the first they do not.
func Played(s Size, moves []int) (Board, error) {
	b := New(s)
	for i, m := range moves {
		next, err := b.Drop(m)
		if err != nil {
			return b, fmt.Errorf("move %d, column %d: %w", i+1, m+1, err)
		}
		b = next
	}
	return b, nil
}

// Text is a move as it is written: its column, from 1.
func Text(column int) string { return string(rune('1' + column)) }

// Texts are moves as they are written, one after another.
func Texts(moves []int) string {
	var out strings.Builder
	for _, m := range moves {
		out.WriteString(Text(m))
	}
	return out.String()
}

// Read is the moves of a text such as "4453", whether or not the rules allow them.
func Read(text string) (moves []int, err error) {
	for _, r := range text {
		if r < '1' || r > '9' {
			return nil, fmt.Errorf("%w: %q", ErrColumn, r)
		}
		moves = append(moves, int(r-'1'))
	}
	return moves, nil
}
