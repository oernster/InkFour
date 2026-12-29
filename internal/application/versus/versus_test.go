package versus

import (
	"strings"
	"testing"

	"inkfour/internal/domain/search"
)

// A few games with small budgets; cmd/strength plays the whole ladder.
func TestTheLadder(t *testing.T) {
	t.Parallel()
	const games, speed = 24, 5000
	all := Ladder(search.Intermediate, games, speed)
	if len(all) != int(search.Levels)-1 {
		t.Fatalf("%d matches", len(all))
	}
	for _, r := range all {
		if r.Won+r.Drawn+r.Lost != games || !strings.Contains(r.String(), r.Level.Name()+" against ") {
			t.Errorf("%s, %+v", r, r)
		}
	}
	if !all[0].Enough() {
		t.Errorf("not enough: %s", all[0])
	}
	if (Result{Won: 1, Drawn: 1, Lost: 8}).Enough() {
		t.Error("15% is enough")
	}
}
