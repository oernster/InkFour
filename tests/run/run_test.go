// Package run has the whole app run on a screen a test taps.
package run

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfour"
	"inkfour/internal/application"
	"inkfour/internal/application/sample"
	"inkfour/internal/ui/look"
	"inkfour/internal/ui/paint"
)

func starts(t *testing.T, k *sample.Kit) *deskkit.Rig {
	t.Helper()
	files := screens.Files{Manifest: inkfour.Manifest, Logo: inkfour.Logo, Subtitle: "s", Version: "1", Licence: "one line\n", Address: "a"}
	info, err := screens.NewInfo(files)
	if err != nil {
		t.Fatal(err)
	}
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	art, err := look.New(f)
	if err != nil {
		t.Fatal(err)
	}
	return deskkit.Runs(t, paint.New(f, art, info.About).App(k.Desk, application.NewThinker(time.Now).Think), files, func() (string, int) {
		v := k.Table()
		return v.Said, len(v.Board.Moves)
	})
}

// FR-046 and FR-060: a drop with its two taps, which shows only what changed, then the computer's own.
func TestADropIsAnswered(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap.On(gamedesk.SeatMachine, 1))
	r := starts(t, k)
	r.Taps(application.Column, 3)
	r.Sees("where it goes", func(s deskkit.Seen) bool { return strings.HasPrefix(s.Said, "Tap column 4") })
	r.Taps(application.Column, 3)
	s := r.Sees("both moves", func(s deskkit.Seen) bool { return s.Moves == 2 })
	if s.Whole != 1 {
		t.Errorf("%d whole frames for two moves", s.Whole)
	}
}
