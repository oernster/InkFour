// Package versus plays the levels of the computer against each other, to hold that each is stronger than the
// one below it.
package versus

import (
	"fmt"
	"runtime"
	"sync"
	"time"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// Level is one of the computer's, for a command, which may not reach the domain.
type Level = search.Level

// enough is the share a level has to score against the one below it.
const enough = 0.6

// opening is how many moves of each game are left to chance, so that no two are the same.
const opening = 2

// Result is how a level did against the one below it.
type Result struct {
	Level            search.Level
	Won, Drawn, Lost int
}

// Share is what it scored of all there was, a draw being half.
func (r Result) Share() float64 {
	return (float64(r.Won) + float64(r.Drawn)/2) / float64(r.Won+r.Drawn+r.Lost)
}

// Enough reports whether that is as much as is asked.
func (r Result) Enough() bool { return r.Share() >= enough }

func (r Result) String() string {
	return fmt.Sprintf("%s against %s: %d won, %d drawn, %d lost, %.0f%%", r.Level.Name(), (r.Level - 1).Name(), r.Won, r.Drawn, r.Lost, 100*r.Share())
}

// Ladder plays each level so many games against the one below, the start changing sides, with budgets worth
// speed positions a second. It begins with the level from.
func Ladder(from search.Level, games, speed int) (out []Result) {
	for l := from; l < search.Levels; l++ {
		out = append(out, match(l, games, speed))
	}
	return out
}

func match(l search.Level, games, speed int) Result {
	r := Result{Level: l}
	var mu sync.Mutex
	var all sync.WaitGroup
	next := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		all.Go(func() {
			t := search.NewTable(search.Room)
			for g := range next {
				winner := play(l, g, speed, t)
				mu.Lock()
				drawn, won := winner == four.None, winner == four.Side(g%2)
				for n, was := range map[*int]bool{&r.Drawn: drawn, &r.Won: won, &r.Lost: !drawn && !won} {
					if was {
						*n++
					}
				}
				mu.Unlock()
			}
		})
	}
	for g := range games {
		next <- g
	}
	close(next)
	all.Wait()
	return r
}

// play is one game, the stronger level on the side of the game's number; two games share each opening.
func play(l search.Level, g, speed int, t *search.Table) four.Side {
	b := four.New(four.Standard)
	for !b.Over() {
		level, seed := l, uint64(g/2)
		if len(b.Moves)%2 != g%2 {
			level--
		}
		if len(b.Moves) < opening {
			level = search.Beginner
		} else {
			seed = uint64(g)
		}
		within := func(d time.Duration) search.Stop {
			most := int(d.Seconds() * float64(speed))
			return func(positions int) bool { return positions >= most }
		}
		a := search.Choose(four.Packed(b), level, seed, t, within(level.Budget().Whole), within(level.Budget().Part))
		b, _ = b.Drop(a.Column)
	}
	return b.Winner()
}
