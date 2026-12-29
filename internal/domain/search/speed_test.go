package search

import (
	"testing"

	"inkfour/internal/domain/four"
)

// How many positions are looked at in a second, on the table the app uses.
func BenchmarkPositions(b *testing.B) {
	const each = 1_000_000
	p, tab := four.Packed(four.New(four.Standard)), NewTable(Room)
	for b.Loop() {
		Best(p, p.Left(), tab, after(each))
	}
	b.ReportMetric(float64(each)*float64(b.N)/b.Elapsed().Seconds(), "positions/s")
}
