package search

import (
	"flag"
	"math/rand/v2"
	"slices"
	"testing"

	"inkfour/internal/domain/four"
)

// long asks for the runs that take minutes, made by hand before a release.
var long = flag.Bool("long", false, "run the long comparisons")

const small = 18 // the size of a test's table

func never(int) bool  { return false }
func always(int) bool { return true }

func after(n int) Stop { return func(positions int) bool { return positions >= n } }

func board(t *testing.T, s four.Size, text string) four.Board {
	t.Helper()
	moves, err := four.Read(text)
	if err != nil {
		t.Fatal(err)
	}
	b, err := four.Played(s, moves)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Both ways of searching come to the published ends.
func TestKnownEnds(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		size    four.Size
		text    string
		sign    int
		ends    int
		columns []int
	}{
		{four.Standard, "4455", 1, 7, []int{3, 6}},
		{four.Standard, "44553", -1, 7, nil},
		{four.Standard, "44455554221", -1, 13, nil},
		{four.Standard, "223344", 1, 7, []int{1, 5}},
		{four.Size{Columns: 4, Rows: 4}, "", 0, 16, nil},
	} {
		p := four.Packed(board(t, c.size, c.text))
		tab := NewTable(small)
		a := Best(p, p.Left(), tab, never)
		if a.Known != Proven || sign(a.Value) != c.sign || a.Ends != c.ends || c.columns != nil && !slices.Contains(c.columns, a.Column+1) {
			t.Errorf("%s: %+v", c.text, a)
		}
	}
	// After 223344 columns 1 and 5 win at once; the others win too, later.
	b := board(t, four.Standard, "223344")
	for column, ends := range map[int]int{2: 9, 3: 9, 4: 9, 6: 9, 7: 9} {
		next, _ := b.Drop(column - 1)
		p := four.Packed(next)
		if a := Best(p, p.Left(), NewTable(small), never); a.Value > -sure || a.Ends != ends {
			t.Errorf("after 223344 and %d: %+v, want an end at %d", column, a, ends)
		}
	}
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// plain is what a position is worth by trying everything, on the board of plain places.
type plain map[uint64]int

func (known plain) value(b four.Board, p four.Bits) int {
	if b.Winner() != four.None {
		return -(sure + b.Size.Cells() + 1 - len(b.Moves))
	}
	if b.Drawn() {
		return 0
	}
	if v, met := known[p.Key()]; met {
		return v
	}
	best := -most
	for _, c := range b.Legal() {
		next, _ := b.Drop(c)
		best = max(best, -known.value(next, p.Drop(c)))
	}
	known[p.Key()] = best
	return best
}

// The search gives what trying everything gives. A run by hand asks about every position of both boards; the
// usual one about each hundredth.
func TestTheSearchIsHeldToTryingEverything(t *testing.T) {
	t.Parallel()
	every := 100
	if *long {
		every = 1
	}
	for _, s := range []four.Size{{Columns: 4, Rows: 4}, {Columns: 5, Rows: 3}} {
		t.Run(s.Name(), func(t *testing.T) {
			t.Parallel()
			known, met, n := plain{}, map[uint64]bool{}, 0
			const tiny = 12
			tab := NewTable(tiny)
			var walk func(b four.Board, p four.Bits)
			walk = func(b four.Board, p four.Bits) {
				if b.Over() || met[p.Key()] {
					return
				}
				met[p.Key()] = true
				if n++; n%every == 1%every {
					want := known.value(b, p)
					for name, a := range map[string]Answer{"deepened": Best(p, p.Left(), tab, never), "whole": Solve(p, tab, never)} {
						next, err := b.Drop(a.Column)
						if a.Known != Proven || a.Value != want || err != nil || -known.value(next, p.Drop(a.Column)) != want {
							t.Fatalf("%s %s: %+v, want %d", name, four.Texts(b.Moves), a, want)
						}
					}
				}
				for _, c := range b.Legal() {
					next, _ := b.Drop(c)
					walk(next, p.Drop(c))
				}
			}
			start := four.New(s)
			walk(start, four.Packed(start))
			if got := known.value(start, four.Packed(start)); got != 0 {
				t.Errorf("the empty board is worth %d, want a draw", got)
			}
		})
	}
}

// A position and its mirror are worth the same.
func TestMirrors(t *testing.T) {
	t.Parallel()
	mirror := func(text string) string {
		out := []rune(text)
		for i, r := range out {
			out[i] = '8' - r + '0'
		}
		return string(out)
	}
	for _, text := range []string{"44455554221", "223344", "4455", "21314"} {
		one, two := four.Packed(board(t, four.Standard, text)), four.Packed(board(t, four.Standard, mirror(text)))
		tab := NewTable(small)
		a, b := Best(one, shallow+shallow, tab, never), Best(two, shallow+shallow, tab, never)
		if a.Value != b.Value || a.Ends != b.Ends {
			t.Errorf("%s: %+v against %+v", text, a, b)
		}
	}
}

func TestABudgetUsedUp(t *testing.T) {
	t.Parallel()
	empty := four.Packed(four.New(four.Standard))
	tab := NewTable(small)
	if a := Best(empty, empty.Left(), tab, always); a.Column != 3 || a.Known != Unknown {
		t.Errorf("with no budget: %+v", a)
	}
	if a := Solve(empty, tab, always); a.Column != 3 || a.Known != Unknown || a.Positions != 0 {
		t.Errorf("halted before solving: %+v", a)
	}
	if a := Solve(empty, tab, after(5000)); a.Column != 3 || a.Known != Unknown || a.Positions < 5000 {
		t.Errorf("cut short while solving: %+v", a)
	}
	if a := Best(empty, empty.Left(), tab, after(50_000)); a.Known != Estimated || a.Depth < 5 || a.Ends != 0 {
		t.Errorf("cut short while deepening: %+v", a)
	}
	if a := Best(four.Packed(board(t, four.Standard, "444444")), 1, tab, always); a.Column != 2 {
		t.Errorf("with the middle full: %+v", a)
	}
}

// The best move is found although its entry in the table was written over by others.
func TestATableTooSmall(t *testing.T) {
	t.Parallel()
	p := four.Packed(board(t, four.Standard, "223344"))
	for _, size := range []int{0, 1, 2} {
		if a := Best(p, p.Left(), NewTable(size), never); a.Ends != 7 || a.Column != 0 && a.Column != 4 {
			t.Errorf("with room for %d: %+v", 1<<size, a)
		}
	}
}

func TestNoLevelHasLessTimeThanTheOneBelow(t *testing.T) {
	t.Parallel()
	for l := Intermediate; l < Levels; l++ {
		if a, b := (l - 1).Budget(), l.Budget(); b.Whole+b.Part < a.Whole+a.Part || l.Name() == (l-1).Name() {
			t.Errorf("%s has %v, %s has %v", (l - 1).Name(), a, l.Name(), b)
		}
	}
}

func TestWhatEachLevelTakesAndHolds(t *testing.T) {
	t.Parallel()
	tab := NewTable(small)
	part := after(200_000)
	for l := range Levels {
		held := 0
		const seeds = 200
		seed := uint64(0)
		for ; seed < seeds && (l == Beginner || seed < 1); seed++ {
			if a := Choose(four.Packed(board(t, four.Standard, "223344")), l, seed, tab, part, part); a.Column != 0 && a.Column != 4 {
				t.Fatalf("level %d leaves a line, seed %d: %+v", l, seed, a)
			}
			if Choose(four.Packed(board(t, four.Standard, "21314")), l, seed, tab, part, part).Column == 4 {
				held++
			}
		}
		if l != Beginner && held != 1 {
			t.Errorf("level %d does not hold 21314", l)
		}
		// Half the time by the rule, now and then by chance as well.
		if l == Beginner && (held < seeds*4/10 || held > seeds*7/10) {
			t.Errorf("Beginner holds %d of %d", held, seeds)
		}
	}
}

// Every level plays only what the rules allow, on every size.
func TestEveryMoveIsLegal(t *testing.T) {
	t.Parallel()
	games := 25
	if *long {
		games = 10_000
	}
	for l := range Levels {
		for _, s := range four.Sizes {
			t.Run(s.Name(), func(t *testing.T) {
				t.Parallel()
				tab, r := NewTable(10), rand.New(rand.NewPCG(uint64(l), uint64(s.Cells())))
				for g := range games {
					b := four.New(s)
					for !b.Over() {
						legal := b.Legal()
						c := legal[r.IntN(len(legal))]
						if len(b.Moves)%2 == g%2 {
							c = Choose(four.Packed(b), l, uint64(g), tab, after(200), after(500)).Column
						}
						next, err := b.Drop(c)
						if err != nil {
							t.Fatalf("level %d after %s: %v", l, four.Texts(b.Moves), err)
						}
						b = next
					}
				}
			})
		}
	}
}

// A game played again from its seed is the same game.
func TestTheSameGameAgain(t *testing.T) {
	t.Parallel()
	play := func(seed uint64) string {
		b := four.New(four.Standard)
		for !b.Over() {
			b, _ = b.Drop(Choose(four.Packed(b), Beginner, seed, nil, nil, nil).Column)
		}
		return four.Texts(b.Moves)
	}
	if one, two := play(7), play(7); one != two || one == play(8) {
		t.Errorf("seed 7 gives %s, then %s", one, two)
	}
}
