package four

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

func board(t *testing.T, s Size, text string) Board {
	t.Helper()
	moves, err := Read(text)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Played(s, moves)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// named is a place as the requirements write it, such as c4.
func named(c Cell) string { return string(rune('a'+c.Column)) + string(rune('1'+c.Row)) }

func TestWorkedGames(t *testing.T) {
	t.Parallel()
	for text, c := range map[string]struct {
		winner  Side
		drawn   bool
		windows int
		holds   []string
	}{
		"2131475":        {First, false, 1, []string{"b1", "c1", "d1", "e1"}},
		"1212121":        {First, false, 1, []string{"a1", "a2", "a3", "a4"}},
		"665655444613":   {Second, false, 1, []string{"c1", "d2", "e3", "f4"}},
		"34633431455":    {First, false, 1, []string{"c4", "d3", "e2", "f1"}},
		"1122335566774":  {First, false, 4, []string{"a1", "b1", "c1", "d1", "e1", "f1", "g1"}},
		"34211432145364": {Second, false, 2, []string{"a1", "b2", "c3", "d1", "d2", "d3", "d4"}},
		"533551172714257375353237116174664466224426": {Second, false, 1, []string{"c3", "d4", "e5", "f6"}},
		"174166227341672362665415453424277135575133": {None, true, 0, nil},
		"213147":          {None, false, 0, nil},
		"161676251521121": {None, false, 0, nil},
		"6611227":         {None, false, 0, nil},
	} {
		b := board(t, Standard, text)
		var cells []string
		for _, w := range b.Won() {
			for _, at := range w {
				cells = append(cells, named(at))
			}
		}
		slices.Sort(cells)
		cells = slices.Compact(cells)
		if b.Winner() != c.winner || b.Drawn() != c.drawn || len(b.Won()) != c.windows || !slices.Equal(cells, c.holds) {
			t.Errorf("%s: winner %d, drawn %v, %d lines through %v", text, b.Winner(), b.Drawn(), len(b.Won()), cells)
		}
		if p := Packed(b); p.Lined() != (c.winner != None) || p.Played() != len(text) || p.Left() != 42-len(text) {
			t.Errorf("%s: packed, lined is %v", text, p.Lined())
		}
	}
}

func TestDropsAndTheirRefusals(t *testing.T) {
	t.Parallel()
	b := board(t, Standard, "444")
	if b.At(Cell{3, 0}) != First || b.At(Cell{3, 1}) != Second || b.At(Cell{3, 2}) != First || b.Height(3) != 3 {
		t.Error("444 lies otherwise")
	}
	if last, ok := b.Last(); !ok || last != (Cell{3, 2}) {
		t.Errorf("the last counter is at %v", last)
	}
	if _, ok := New(Standard).Last(); ok {
		t.Error("an empty board has a last counter")
	}
	for text, want := range map[string]error{"4444444": ErrFull, "8": ErrColumn, "21314751": ErrOver} {
		moves, err := Read(text)
		if err != nil {
			t.Fatal(err)
		}
		left, err := Played(Standard, moves)
		if !errors.Is(err, want) || len(left.Moves) != len(moves)-1 {
			t.Errorf("%s: %v with %d moves", text, err, len(left.Moves))
		}
	}
	if err := b.Refuses(-1); !errors.Is(err, ErrColumn) {
		t.Errorf("column 0: %v", err)
	}
	if _, err := Read("40"); !errors.Is(err, ErrColumn) {
		t.Errorf("column 0 is read: %v", err)
	}
	if got := board(t, Standard, "444444").Legal(); !slices.Equal(got, []int{0, 1, 2, 4, 5, 6}) {
		t.Errorf("columns with room are %v", got)
	}
	if board(t, Standard, "2131475").Legal() != nil {
		t.Error("a game that is over goes on")
	}
	if Texts([]int{0, 6}) != "17" {
		t.Error("moves are written otherwise")
	}
}

// One board is not changed by two different moves from it.
func TestABoardIsNeverChanged(t *testing.T) {
	t.Parallel()
	b := board(t, Standard, "44")
	one, _ := b.Drop(0)
	two, _ := b.Drop(1)
	if Texts(one.Moves) != "441" || Texts(two.Moves) != "442" || one.At(Cell{1, 0}) != None || b.Height(0) != 0 {
		t.Error("two moves from one board touch each other")
	}
}

func TestSizes(t *testing.T) {
	t.Parallel()
	for i, windows := range []int{17, 39, 69, 107} {
		s := Sizes[i]
		if got := len(s.Windows()); got != windows || !s.Offered() {
			t.Errorf("%s has %d lines, want %d", s.Name(), got, windows)
		}
	}
	if (Size{9, 8}).Offered() || Standard.Name() != "7 x 6" {
		t.Error("the sizes are others")
	}
	if got := Packed(New(Size{8, 7})).Order(); !slices.Equal(got, []int{3, 4, 2, 5, 1, 6, 0, 7}) {
		t.Errorf("from the middle of 8: %v", got)
	}
	if p := Packed(New(Standard)); !slices.Equal(p.Order(), []int{3, 2, 4, 1, 5, 0, 6}) || p.Size() != Standard || !p.Free(0) {
		t.Errorf("from the middle of 7: %v", p.Order())
	}
}

// same compares the two makings of the rules on one position.
func same(t *testing.T, b Board, p Bits) {
	t.Helper()
	if p.Lined() != (b.Winner() != None) {
		t.Fatalf("%s %s: lined is %v", b.Size.Name(), Texts(b.Moves), p.Lined())
	}
	if b.Winner() != None {
		return
	}
	next := p.Next()
	for c := range b.Size.Columns {
		if p.Free(c) != (b.Refuses(c) == nil) {
			t.Fatalf("%s %s: column %d", b.Size.Name(), Texts(b.Moves), c+1)
		}
		if !p.Free(c) {
			continue
		}
		after, _ := b.Drop(c)
		if wins := next&p.Wins(false)&p.Column(c) != 0; wins != (after.Winner() != None) {
			t.Fatalf("%s %s: column %d wins is %v", b.Size.Name(), Texts(b.Moves), c+1, wins)
		}
	}
}

// Every position of 4 x 4 that can be reached is the same in both.
func TestTheTwoMakingsAgreeOnEveryPosition(t *testing.T) {
	t.Parallel()
	const positions = 161029
	met := map[uint64]bool{}
	var walk func(b Board, p Bits)
	walk = func(b Board, p Bits) {
		if met[p.Key()] {
			return
		}
		met[p.Key()] = true
		same(t, b, p)
		for _, c := range b.Legal() {
			next, _ := b.Drop(c)
			walk(next, p.Drop(c))
		}
	}
	start := New(Size{4, 4})
	walk(start, Packed(start))
	if len(met) != positions {
		t.Errorf("%d positions, want %d", len(met), positions)
	}
}

func TestPositionsAfterEachMove(t *testing.T) {
	t.Parallel()
	level := map[uint64]Bits{0: Packed(New(Standard))}
	for ply, want := range []int{1, 7, 49, 238, 1120, 4263, 16422} {
		if len(level) != want {
			t.Errorf("%d positions after %d moves, want %d", len(level), ply, want)
		}
		next := map[uint64]Bits{}
		for _, p := range level {
			for c := range Standard.Columns {
				if p.Free(c) {
					n := p.Drop(c)
					next[n.Key()] = n
				}
			}
		}
		level = next
	}
}

// Chance games come to the same end in both, on every size.
func TestTheTwoMakingsAgreeOnChanceGames(t *testing.T) {
	t.Parallel()
	games := 20_000
	if *long {
		games = 1_000_000
	}
	for _, s := range Sizes {
		t.Run(s.Name(), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(uint64(s.Columns), uint64(s.Rows)))
			for range games {
				b, p := New(s), Packed(New(s))
				for !b.Over() {
					same(t, b, p)
					legal := b.Legal()
					c := legal[r.IntN(len(legal))]
					b, _ = b.Drop(c)
					p = p.Drop(c)
				}
				same(t, b, p)
			}
		})
	}
}

// After 21314 the second side has to hold column 5; the side with that place stands better.
func TestWhatAnEstimateSees(t *testing.T) {
	t.Parallel()
	p := Packed(board(t, Standard, "21314"))
	held := p.Column(4) & p.Next()
	if p.Wins(true)&p.Next() != held || p.Wins(false) != 0 {
		t.Error("the place to hold is another")
	}
	if p.Estimate() >= 0 || p.Drop(6).Estimate() <= 0 {
		t.Errorf("estimates are %d and %d", p.Estimate(), p.Drop(6).Estimate())
	}
}
