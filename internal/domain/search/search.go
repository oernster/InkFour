// Package search looks ahead in four in a row. It deepens a move at a time; what it proves is told apart from
// what it estimates.
package search

import (
	"math/bits"

	"inkfour/internal/domain/four"
)

// Known is how much is known of a position.
type Known int

const (
	Unknown   Known = iota // nothing was looked at
	Estimated              // looked ahead so far and no further
	Proven                 // no play can come to anything else
)

// Answer is a move with what is known of the position it is played in.
type Answer struct {
	Column int
	Known  Known
	// Value is above 0 where the side to move stands better, below 0 where the other does and 0 for a draw.
	Value int
	// Ends is the number of the move the game ends on under best play; 0 where that is not proven.
	Ends int
	// Depth is how many moves ahead were looked at in full, Positions how many positions.
	Depth, Positions int
}

const (
	// sure is the least a proven win is worth. Each move sooner is worth one more; no estimate reaches it.
	sure = 1000
	most = sure + sure
	// between is how many positions are looked at from one asking of Stop to the next.
	between = 1024
)

// Stop reports whether a search has to end, after so many positions.
type Stop func(positions int) bool

// Table remembers positions met before. It may be used by one search at a time.
type Table struct {
	entries []entry
	shift   int
}

type entry struct {
	key    uint64
	value  int16
	depth  int8
	column int8
	bound  bound
}

type bound uint8

const (
	exact bound = iota
	least
	greatest
)

// spread is a large odd number that scatters keys over the table (2 to the 64th over the golden ratio).
const spread = 0x9E3779B97F4A7C15

// NewTable has room for 2 to the power of size positions.
func NewTable(size int) *Table {
	const wide = 64
	return &Table{entries: make([]entry, 1<<size), shift: wide - size}
}

// EntryBytes is the memory one position takes in a table.
const EntryBytes = 16

func (t *Table) at(key uint64) *entry { return &t.entries[key*spread>>t.shift] }

// wiped forgets every position a part at a time, asking stop before each: a large table takes a while. It
// answers false where it was stopped.
func (t *Table) wiped(stop Stop) bool {
	const part = 1 << 16
	for i := 0; i < len(t.entries); i += part {
		if stop(0) {
			return false
		}
		clear(t.entries[i:min(i+part, len(t.entries))])
	}
	return true
}

// Best looks for the best move until it is proven, depth moves were looked ahead or stop says so; it then
// answers from the last depth it finished. With none finished it answers the free column nearest the middle.
func Best(p four.Bits, depth int, t *Table, stop Stop) Answer {
	s := &searcher{table: t, stop: stop}
	best := Answer{Column: nearest(p)}
	if !t.wiped(stop) {
		return best
	}
	for d := 1; d <= min(depth, p.Left()); d++ {
		if a, done := s.look(p, d); done {
			best = a
		}
		if best.Known == Proven || s.stopped {
			break
		}
	}
	best.Positions = s.positions
	return best
}

// Solve looks to the end of the game at once. Its answer is proven, else unknown where stop ended it.
func Solve(p four.Bits, t *Table, stop Stop) Answer {
	if !t.wiped(stop) {
		return Answer{Column: nearest(p)}
	}
	s := &searcher{table: t, stop: stop}
	a, done := s.look(p, p.Left())
	if !done {
		a = Answer{Column: nearest(p)}
	}
	a.Positions = s.positions
	return a
}

// nearest is the free column nearest the middle.
func nearest(p four.Bits) int { return columnOf(p, p.Next()) }

// columnOf is the column nearest the middle that holds one of some places.
func columnOf(p four.Bits, places uint64) int {
	i := 0
	for places&p.Column(p.Order()[i]) == 0 {
		i++
	}
	return p.Order()[i]
}

type searcher struct {
	table     *Table
	stop      Stop
	positions int
	stopped   bool
}

// look searches depth moves ahead; done is false where it was stopped.
func (s *searcher) look(p four.Bits, depth int) (a Answer, done bool) {
	if s.stopped = s.stop(s.positions); s.stopped {
		return a, false
	}
	value := s.value(p, depth, -most, most)
	if s.stopped {
		return a, false
	}
	a = Answer{Column: s.chosen(p), Value: value, Known: Estimated, Depth: depth}
	switch {
	case value >= sure:
		a.Known, a.Ends = Proven, p.Size().Cells()+1-(value-sure)
	case value <= -sure:
		a.Known, a.Ends = Proven, p.Size().Cells()+1-(-value-sure)
	case depth >= p.Left():
		a.Known, a.Ends = Proven, p.Size().Cells()
	}
	return a, true
}

// chosen is the column that led to the value of p, just looked at. One that wins at once and one that holds
// such a win are never put in the table, so they are looked for first; any other was put there last of all.
func (s *searcher) chosen(p four.Bits) int {
	next := p.Next()
	if wins := next & p.Wins(false); wins != 0 {
		return columnOf(p, wins)
	}
	if held := next & p.Wins(true); held != 0 {
		return columnOf(p, held)
	}
	return int(s.table.at(p.Key()).column)
}

// won is what a line on the counter numbered at is worth to the side that makes it.
func won(p four.Bits, at int) int { return sure + p.Size().Cells() + 1 - at }

// value is what p is worth to the side to move, looked at depth moves ahead. A win on the move after those and
// a loss on the one after that are always seen, so that a win found is the soonest and a loss the latest.
func (s *searcher) value(p four.Bits, depth, low, high int) int {
	if s.positions++; s.positions%between == 0 && s.stop(s.positions) {
		s.stopped = true
	}
	if s.stopped {
		return 0
	}
	next := p.Next()
	if next == 0 {
		return 0
	}
	if next&p.Wins(false) != 0 {
		return won(p, p.Played()+1)
	}
	threats := p.Wins(true)
	if held := next & threats; held != 0 {
		if held&(held-1) != 0 {
			return -won(p, p.Played()+2) // two at once cannot both be held
		}
		next = held
	}
	if depth <= 0 {
		return p.Estimate()
	}
	key, first := p.Key(), -1
	e := s.table.at(key)
	if e.key == key {
		v, whole := int(e.value), int(e.depth) >= depth
		switch {
		case e.bound == exact && (whole || v >= sure || v <= -sure),
			e.bound == least && v >= high && (whole || v >= sure),
			e.bound == greatest && v <= low && (whole || v <= -sure):
			return v
		}
		first = int(e.column)
	}
	return s.among(p, next, first, depth, low, high)
}

// move is one to try, with how promising it looks.
type move struct {
	place  uint64
	column int
	looks  int
}

// mostColumns is that of the widest board.
const mostColumns = 8

// among is the best value of the moves to places, the one in column first being tried first.
func (s *searcher) among(p four.Bits, places uint64, first, depth, low, high int) int {
	var room [mostColumns]move
	moves := room[:0]
	for _, c := range p.Order() {
		place := places & p.Column(c)
		if place == 0 {
			continue
		}
		m := move{place, c, bits.OnesCount64(p.Put(place).Wins(true))}
		if c == first {
			m.looks = most
		}
		at := len(moves)
		moves = append(moves, m)
		for ; at > 0 && moves[at-1].looks < m.looks; at-- {
			moves[at] = moves[at-1]
		}
		moves[at] = m
	}
	best, column, from := -most, moves[0].column, low
	for _, m := range moves {
		v := -s.value(p.Put(m.place), depth-1, -high, -low)
		if s.stopped {
			return 0
		}
		if v > best {
			best, column = v, m.column
		}
		if low = max(low, v); low >= high {
			break
		}
	}
	b := exact
	if best >= high {
		b = least
	} else if best <= from {
		b = greatest
	}
	*s.table.at(p.Key()) = entry{p.Key(), int16(best), int8(depth), int8(column), b}
	return best
}
