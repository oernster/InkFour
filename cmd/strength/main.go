// Command strength plays each level against the one below it and says what it scored:
//
//	go run ./cmd/strength -games 200
//
// With -known 1h it solves the empty board of each size instead, to be held against the published results.
//
// Budgets are counted in positions rather than in time, so that a run repeats; -speed is how many a second
// the tablet looks at (TESTING.md says how that is measured).
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"inkfour/internal/application/versus"
)

func main() {
	games := flag.Int("games", 200, "games for each pair of levels")
	speed := flag.Int("speed", 750_000, "positions the tablet looks at in a second (778,000 measured)")
	from := flag.Int("from", 1, "the first level to play the one below it, Expert being 3")
	known := flag.Duration("known", 0, "solve the empty board of each size for so long instead")
	flag.Parse()
	if *known > 0 {
		end := time.Now().Add(*known)
		for _, line := range versus.Known(versus.Sizes, func() bool { return time.Now().After(end) }) {
			fmt.Println(line)
		}
		return
	}
	low := false
	for _, r := range versus.Ladder(versus.Level(*from), *games, *speed) {
		fmt.Println(r)
		low = low || !r.Enough()
	}
	if low {
		os.Exit(1)
	}
}
