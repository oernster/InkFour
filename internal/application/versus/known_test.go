package versus

import (
	"slices"
	"testing"

	"inkfour/internal/domain/four"
	"inkfour/internal/domain/search"
)

func TestWhatIsKnownOfASize(t *testing.T) {
	t.Parallel()
	small := []four.Size{{Columns: 4, Rows: 4}, {Columns: 5, Rows: 3}}
	if got := Known(small, func() bool { return false }); !slices.Equal(got, []string{"4 x 4: a draw", "5 x 3: a draw"}) {
		t.Error(got)
	}
	if got := Known(small[:1], func() bool { return true }); got[0] != "4 x 4: not settled" {
		t.Error(got)
	}
	won := search.Answer{Known: search.Proven, Value: 1, Ends: 41}
	lost := search.Answer{Known: search.Proven, Value: -1, Ends: 40}
	if settled(won) != "the first player wins with move 41" || settled(lost) != "the second player wins with move 40" {
		t.Error(settled(won), settled(lost))
	}
}
