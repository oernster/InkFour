package four

import "math/bits"

// Bits is a position packed for searching: a bit for each place, a column after another, with one more above
// each column that is always free. Own are the counters of the side to move, all those of both.
type Bits struct {
	shape    *shape
	own, all uint64
	played   int
}

// shape is what the packed positions of a size share.
type shape struct {
	size         Size
	tall         int    // from a column to the next
	foot, places uint64 // the lowest place of each column; every place
	middle       uint64 // those of the middle columns
	order        []int  // the columns, the middle ones first
}

func shaped(s Size) *shape {
	sh := &shape{size: s, tall: s.Rows + 1, order: Middling(s)}
	for c := range s.Columns {
		sh.foot |= 1 << (c * sh.tall)
	}
	sh.places = sh.foot * (1<<s.Rows - 1)
	for _, c := range sh.order[:2-s.Columns%2] {
		sh.middle |= sh.column(c)
	}
	return sh
}

func (sh *shape) column(c int) uint64 { return (1<<sh.size.Rows - 1) << (c * sh.tall) }

// Middling are the columns of a board from the middle outwards.
func Middling(s Size) []int {
	out := make([]int, 0, s.Columns)
	for i := range s.Columns {
		step := (i + 1) / 2
		if i%2 == 1 {
			step = -step
		}
		out = append(out, s.Columns/2+step)
	}
	if s.Columns%2 == 0 {
		return append(out[:0], evenly(s.Columns)...)
	}
	return out
}

// evenly is Middling for a board with two columns in the middle.
func evenly(columns int) (out []int) {
	for i := range columns / 2 {
		out = append(out, columns/2-1-i, columns/2+i)
	}
	return out
}

// Packed is a board's position.
func Packed(b Board) Bits {
	p := Bits{shape: shaped(b.Size)}
	for _, m := range b.Moves {
		p = p.Drop(m)
	}
	return p
}

// Size is the board's; Played how many counters are on it; Left how many places are free.
func (p Bits) Size() Size  { return p.shape.size }
func (p Bits) Played() int { return p.played }
func (p Bits) Left() int   { return p.shape.size.Cells() - p.played }

// Order are the columns from the middle outwards.
func (p Bits) Order() []int { return p.shape.order }

// Next are the places a counter can come to lie in.
func (p Bits) Next() uint64 { return (p.all + p.shape.foot) & p.shape.places }

// Column are the places of a column.
func (p Bits) Column(c int) uint64 { return p.shape.column(c) }

// Free reports whether a column has room.
func (p Bits) Free(c int) bool { return p.Next()&p.shape.column(c) != 0 }

// Drop is the position after a counter in a column that has room.
func (p Bits) Drop(c int) Bits { return p.Put(p.Next() & p.shape.column(c)) }

// Put is the position after a counter in one of the places of Next. The other side is then to move.
func (p Bits) Put(place uint64) Bits {
	return Bits{shape: p.shape, own: p.own ^ p.all, all: p.all | place, played: p.played + 1}
}

// Key tells a position from every other of its size: the counters of the side to move with a mark on top of
// each column.
func (p Bits) Key() uint64 { return p.own | (p.all + p.shape.foot) }

// Lined reports whether the side that moved last has a line of four.
func (p Bits) Lined() bool {
	of := p.own ^ p.all
	for _, by := range p.shape.ways() {
		if pairs := of & (of >> by); pairs&(pairs>>(2*by)) != 0 {
			return true
		}
	}
	return false
}

// ways are how far apart neighbours in a line are: up, along and the two diagonals.
func (sh *shape) ways() [4]int { return [4]int{1, sh.tall, sh.tall - 1, sh.tall + 1} }

// Wins are the free places where the side to move, else the other, would complete a line.
func (p Bits) Wins(other bool) uint64 {
	of := p.own
	if other {
		of ^= p.all
	}
	var out uint64
	for _, by := range p.shape.ways() {
		up, down := of<<by, of>>by
		up2, down2 := up&(of<<(2*by)), down&(of>>(2*by))
		out |= up2&(of<<(3*by)) | up2&down | up&down2 | down2&(of>>(3*by))
	}
	return out & p.shape.places &^ p.all
}

// weights of what an estimate counts: a place that would complete a line and a counter in the middle.
const (
	placeWorth  = 8
	middleWorth = 1
)

// Estimate says how much better the side to move stands, by the places that would complete a line and the
// counters in the middle. It proves nothing.
func (p Bits) Estimate() int {
	count := func(of uint64) int { return bits.OnesCount64(of) }
	return placeWorth*(count(p.Wins(false))-count(p.Wins(true))) +
		middleWorth*(count(p.own&p.shape.middle)-count((p.own^p.all)&p.shape.middle))
}
