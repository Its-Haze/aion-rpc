package daemon

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"

	"github.com/its-haze/aion-rpc/internal/gamelog"
	"github.com/its-haze/aion-rpc/internal/state"
	"github.com/its-haze/aion-rpc/pkg/types"
)

// ProcessChecker reports whether any process in names is currently running.
// internal/process.Checker satisfies this.
type ProcessChecker interface {
	IsRunning(names ...string) (bool, error)
}

// LogFollower reads what the game writes to its log. *gamelog.Follower
// satisfies this.
type LogFollower interface {
	Begin(seenStarting time.Time)
	Poll() (events []gamelog.Event, restarted bool, err error)
}

// CharacterTracker is told when the character in play changes.
// *characters.Service satisfies this.
type CharacterTracker interface {
	Picked(at time.Time, switched bool)
	Left()
	SetLevel(level int)
	Tick(ctx context.Context)
}

// logMissingAfter is how long the game may run without a log before the GUI
// says so. The launcher and the first loading screen come before it.
const logMissingAfter = time.Minute

// GameSource watches for Aion 2 and, only while it runs, turns its log into
// state. It looks at the process list by name and never touches the game.
type GameSource struct {
	checker    ProcessChecker
	log        LogFollower
	characters CharacterTracker
	state      *state.Manager
	logger     zerolog.Logger

	processEvery time.Duration
	logEvery     time.Duration

	running    atomic.Bool
	logMissing atomic.Bool

	checked   bool // the process list was read at least once
	noLogFrom time.Time
	session   gamelog.Session
}

// NewGameSource builds the source. processEvery is how often it looks for the
// game, logEvery how often it reads the log while the game runs.
func NewGameSource(checker ProcessChecker, log LogFollower, characters CharacterTracker, stateMgr *state.Manager, logger zerolog.Logger, processEvery, logEvery time.Duration) *GameSource {
	return &GameSource{
		checker: checker, log: log, characters: characters, state: stateMgr,
		logger:       logger.With().Str("component", "game").Logger(),
		processEvery: processEvery, logEvery: logEvery,
	}
}

// GameRunning reports whether Aion 2 was running as of the last check.
func (g *GameSource) GameRunning() bool { return g.running.Load() }

// LogMissing reports a game that has been up for a while without a log the
// app can read. Presence still shows that the game is being played.
func (g *GameSource) LogMissing() bool { return g.logMissing.Load() }

// Run watches until ctx is canceled. The character lookup runs beside it, so
// a slow website never delays a map change.
func (g *GameSource) Run(ctx context.Context) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		g.tickCharacters(ctx)
	}()
	defer func() { <-done }()

	process := time.NewTicker(g.processEvery)
	defer process.Stop()
	log := time.NewTicker(g.logEvery)
	defer log.Stop()

	g.checkProcess()
	for {
		select {
		case <-ctx.Done():
			return
		case <-process.C:
			g.checkProcess()
		case <-log.C:
			if g.running.Load() {
				g.readLog()
			}
		}
	}
}

func (g *GameSource) tickCharacters(ctx context.Context) {
	ticker := time.NewTicker(g.logEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if g.running.Load() {
				g.characters.Tick(ctx)
			}
		}
	}
}

func (g *GameSource) checkProcess() {
	up, err := g.checker.IsRunning(aionProcessNames...)
	if err != nil {
		// Keep the last answer rather than flapping to "closed" on a hiccup.
		return
	}
	first := !g.checked
	g.checked = true
	if up == g.running.Load() {
		return
	}

	g.session = gamelog.Session{}
	g.logMissing.Store(false)
	g.state.Apply(func(st *state.State) { *st = *state.NewState() })
	if !up {
		g.running.Store(false)
		g.characters.Left()
		g.logger.Info().Msg("Aion 2 closed")
		return
	}

	// Already running at the first look means the app started second, so the
	// newest log is the right one however old it is.
	var seenStarting time.Time
	if !first {
		seenStarting = time.Now()
	}
	g.noLogFrom = time.Now()
	g.log.Begin(seenStarting)
	g.readLog()
	g.running.Store(true)
	g.logger.Info().Msg("Aion 2 is running")
}

// readLog folds new lines into the session. Catching up on a long log ends in
// one state change, not one per line.
func (g *GameSource) readLog() {
	events, restarted, err := g.log.Poll()
	if err != nil {
		missing := time.Since(g.noLogFrom) >= logMissingAfter
		if missing && !g.logMissing.Swap(true) {
			ev := g.logger.Warn()
			if !errors.Is(err, gamelog.ErrNoLog) {
				ev = ev.Err(err)
			}
			ev.Msg("No game log to read, showing only that Aion 2 is running")
		}
		return
	}
	g.noLogFrom = time.Now()
	g.logMissing.Store(false)

	before := g.session
	if restarted {
		g.session = gamelog.Session{}
		before.Picks = 0
	}
	for _, ev := range events {
		g.session.Apply(ev)
	}
	if len(events) == 0 && !restarted {
		return
	}

	s := g.session
	if s.Phase != types.PhaseInGame || restarted {
		g.characters.Left()
	}
	g.state.Apply(func(st *state.State) {
		st.Phase, st.MapID = s.Phase, s.MapID
		if !s.StartedAt.IsZero() {
			st.StartedAt, st.PlaceAt = s.StartedAt, s.PlaceAt
		}
		// The old character goes in the same change as the new place, so no
		// presence in between pairs one with the other.
		if s.Picks != before.Picks {
			st.Character = types.Profile{}
		}
	})
	if s.Phase != types.PhaseInGame {
		return
	}
	if s.Picks != before.Picks {
		g.characters.Picked(s.PickedAt, s.Switched)
	}
	if s.Level != before.Level && s.Level > 0 {
		g.characters.SetLevel(s.Level)
	}
}
