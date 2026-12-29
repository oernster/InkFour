// Package sample is the app on stores in memory with a clock moved by hand, for its pictures and its tests.
package sample

import (
	"sync/atomic"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/gamedesk/sample"

	"inkfour/internal/application"
)

// Kit is a desk with all it stands on.
type Kit struct {
	*application.Desk
	*sample.Kit[application.Set, application.State]
}

// New is a kit of an app started for the first time.
func New() *Kit {
	k := &Kit{Kit: sample.New[application.Set, application.State]()}
	k.Restart()
	return k
}

// Restart is the app killed and started again.
func (k *Kit) Restart() {
	k.Desk = application.Open(k.Deps(), k.State)
	k.On = k.Desk
}

// Drops makes moves given as text, a tap to look and a tap to drop each.
func (k *Kit) Drops(text string) {
	for _, c := range text {
		for range 2 {
			if k.Page() != gamedesk.Trying || k.Table().Ghost < 0 {
				k.Do(application.Column, int(c-'1'))
			}
			if k.Page() == gamedesk.Trying {
				break
			}
		}
	}
}

// Thinks has the computer make the move it has to make.
func (k *Kit) Thinks() error {
	j, _ := k.Job()
	column, err := application.NewThinker(k.Clock.Now).Think(j, new(atomic.Bool).Load)
	k.Took(j, column, err)
	return err
}
