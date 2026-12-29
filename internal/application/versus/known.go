package versus

import (
	"fmt"
	"sync"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

// Sizes are the boards a game may have.
var Sizes = four.Sizes

// Known solves the empty board of each size at once until halted says so and answers what came of each.
func Known(sizes []four.Size, halted func() bool) []string {
	out := make([]string, len(sizes))
	var all sync.WaitGroup
	for i, s := range sizes {
		all.Go(func() {
			a := search.Solve(four.Packed(four.New(s)), search.NewTable(search.Room), func(int) bool { return halted() })
			out[i] = s.Name() + ": " + settled(a)
		})
	}
	all.Wait()
	return out
}

func settled(a search.Answer) string {
	switch {
	case a.Known != search.Proven:
		return "not settled"
	case a.Value > 0:
		return fmt.Sprintf("the first player wins with move %d", a.Ends)
	case a.Value < 0:
		return fmt.Sprintf("the second player wins with move %d", a.Ends)
	}
	return "a draw"
}
