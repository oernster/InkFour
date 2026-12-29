package search

import (
	"time"

	"inkfour/internal/domain/four"
)

// Level is how well the computer plays.
type Level int

const (
	Beginner Level = iota
	Intermediate
	Advanced
	Expert
	Levels // the number of them
)

// Budget is how long a level may look for a move: Whole for an exact search, Part for a deepening one.
type Budget struct{ Whole, Part time.Duration }

// played are the names of the levels and their budgets (REQUIREMENTS.md B-1 to B-3).
var played = [Levels]struct {
	name string
	Budget
}{
	{"Beginner", Budget{Part: time.Second}},
	{"Intermediate", Budget{Part: time.Second}},
	{"Advanced", Budget{Part: 2 * time.Second}},
	{"Expert", Budget{Part: 12 * time.Second}},
}

// Name is what a level is called and Budget its time.
func (l Level) Name() string   { return played[l].name }
func (l Level) Budget() Budget { return played[l].Budget }

// Room is the size of the table of positions met before, as a power of two: 64 MB of them.
const Room = 22

// Version names this way of choosing moves; it is raised whenever a seed could come to another game.
const Version = 1

// shallow is how many moves ahead Intermediate looks.
const shallow = 4

// chance is a number that follows from a game's seed and how many counters are on the board, so that a
// position met again in the same game is answered the same way.
func chance(seed uint64, played, turn int) uint64 {
	// The mixing of splitmix64, by Sebastiano Vigna, in the public domain.
	x := seed + uint64(played*2+turn+1)*spread
	x = (x ^ x>>30) * 0xBF58476D1CE4E5B9
	x = (x ^ x>>27) * 0x94D049BB133111EB
	return x ^ x>>31
}

// Choose is the move a level makes. whole and part say when an exact search and a deepening one have to end.
func Choose(p four.Bits, l Level, seed uint64, t *Table, whole, part Stop) Answer {
	switch l {
	case Beginner:
		return Answer{Column: begins(p, seed)}
	case Intermediate:
		return Best(p, shallow, t, part)
	case Expert:
		if a := Solve(p, t, whole); a.Known == Proven {
			return a
		}
	}
	return Best(p, p.Left(), t, part)
}

// begins takes a line it can complete, holds one of the other side every second time and otherwise leaves the
// column to chance, the middle ones coming up more often.
func begins(p four.Bits, seed uint64) int {
	next := p.Next()
	if wins := next & p.Wins(false); wins != 0 {
		return columnOf(p, wins)
	}
	if held := next & p.Wins(true); held != 0 && chance(seed, p.Played(), 0)%2 == 0 {
		return columnOf(p, held)
	}
	var tickets []int
	for i, c := range p.Order() {
		if p.Free(c) {
			for range p.Size().Columns - i {
				tickets = append(tickets, c)
			}
		}
	}
	return tickets[chance(seed, p.Played(), 1)%uint64(len(tickets))]
}
