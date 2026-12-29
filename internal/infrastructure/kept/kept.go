// Package kept is where the app keeps its games, its players, its notes and what it remembers between runs.
package kept

import (
	"path/filepath"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/infrastructure/gamefiles"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/statefile"

	"inkfour/internal/application"
)

const (
	stateFile = "state.json"
	notesDir  = "notes"
	// stateFormat versions the state file and gamesFormat the files of the games and the players.
	stateFormat, gamesFormat = 1, 1
)

// In is all of it in a folder, with the clock, the chance and the log the app is to use.
func In(folder string, now func() time.Time, seed func() uint64, log logging.Logger) application.Deps {
	return application.Deps{
		Games: gamefiles.In(folder, gamesFormat, application.Check),
		State: statefile.New[application.State](filepath.Join(folder, stateFile), stateFormat),
		Books: notebooks.ByNumber(filepath.Join(folder, notesDir), log),
		Now:   now, Seed: seed, Log: log,
	}
}
