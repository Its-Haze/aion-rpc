// Package daemon implements the Daemon's core lifecycle.
// See ADR-0002.
package daemon

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"

	"github.com/its-haze/aion-rpc/internal/discord"
	"github.com/its-haze/aion-rpc/internal/state"
)

// runner is anything Daemon can start and supervise for the duration of a run.
type runner interface {
	Run(ctx context.Context)
}

// discordRunner also reports whether Discord is connected, so Daemon can
// resend presence the moment it reconnects. *DiscordSupervisor satisfies this.
type discordRunner interface {
	runner
	Connected() bool
}

// gameRunner also reports the game process and whether its log can be read.
// *GameSource satisfies this.
type gameRunner interface {
	runner
	GameRunning() bool
	LogMissing() bool
}

// presenceMode is what Daemon currently shows on Discord. See ADR-0002.
type presenceMode int

const (
	modeUnknown presenceMode = iota
	modeShowing
	modeCleared
)

// Daemon owns the Discord connection and the game source, and drives Discord
// presence off their state. Run is the single way in. See ADR-0002.
type Daemon struct {
	discord discordRunner
	game    gameRunner
	updater *discord.Updater
	state   *state.Manager
	logger  zerolog.Logger

	presencePollInterval time.Duration

	// paused is a runtime flag, never persisted to Config. It starts false
	// on every Daemon and clears presence for as long as it is set.
	paused      atomic.Bool
	pauseSignal chan struct{}
}

// New builds a Daemon that drives presence from stateMgr through updater.
func New(
	discordSup discordRunner,
	game gameRunner,
	updater *discord.Updater,
	stateMgr *state.Manager,
	logger zerolog.Logger,
	presencePollInterval time.Duration,
) *Daemon {
	return &Daemon{
		discord:              discordSup,
		game:                 game,
		updater:              updater,
		state:                stateMgr,
		logger:               logger,
		presencePollInterval: presencePollInterval,
		pauseSignal:          make(chan struct{}, 1),
	}
}

// SetPaused sets the runtime pause flag and wakes the presence loop so it
// takes effect at once. Paused clears presence; unpausing resumes it.
func (d *Daemon) SetPaused(paused bool) {
	d.paused.Store(paused)
	select {
	case d.pauseSignal <- struct{}{}:
	default:
	}
}

// IsPaused reports the pause flag. A fresh Daemon is always unpaused.
func (d *Daemon) IsPaused() bool { return d.paused.Load() }

// DiscordConnected reports whether Discord IPC is currently reachable.
func (d *Daemon) DiscordConnected() bool { return d.discord.Connected() }

// GameRunning reports whether Aion 2 itself is running.
func (d *Daemon) GameRunning() bool { return d.game.GameRunning() }

// LogMissing reports a running game whose log the app cannot find.
func (d *Daemon) LogMissing() bool { return d.game.LogMissing() }

// LastSent returns the presence the Updater last pushed to Discord.
func (d *Daemon) LastSent() discord.LastSent { return d.updater.LastSent() }

// State returns the current state, for previews that show the real character.
func (d *Daemon) State() *state.State { return d.state.Get() }

// SubscribeState returns a fresh channel of state changes for the status
// bridge, independent of the presence loop's own subscription.
func (d *Daemon) SubscribeState() <-chan *state.State { return d.state.Subscribe() }

// Run starts every part and the presence loop, and blocks until ctx is
// canceled; a failure on either side never returns early.
func (d *Daemon) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for _, run := range []func(context.Context){d.discord.Run, d.game.Run, d.updater.Run, d.presenceLoop} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			run(ctx)
		}()
	}
	wg.Wait()
}

// presenceLoop shows presence while Aion 2 runs, and clears it the rest of
// the time. See ADR-0002.
func (d *Daemon) presenceLoop(ctx context.Context) {
	ticker := time.NewTicker(d.presencePollInterval)
	defer ticker.Stop()

	cfgUpdates := d.updater.ConfigChanges()
	mode := modeUnknown
	discordConnected := false
	waitingLogged := false

	// reconcile picks the presence mode from the game, the connection and the
	// pause flag. It runs on every poll tick and on any pause change.
	reconcile := func() {
		running := d.game.GameRunning()
		connected := d.discord.Connected()
		reconnected := connected && !discordConnected
		discordConnected = connected

		// Once per edge, not on every poll tick, so it isn't spammy.
		if waiting := running && !connected; waiting != waitingLogged {
			waitingLogged = waiting
			if waiting {
				d.logger.Info().Msg("Aion 2 is running, waiting for Discord to be reachable")
			}
		}

		if d.paused.Load() || !running {
			if mode != modeCleared {
				d.updater.ClearPresence()
				mode = modeCleared
			}
			return
		}
		// Discord can connect after the game has; send what is current instead
		// of waiting for the next change.
		if connected && (reconnected || mode != modeShowing) {
			d.updater.ImmediateUpdate(d.state.Get())
		}
		mode = modeShowing
	}

	for {
		select {
		case <-ctx.Done():
			return

		case st, ok := <-d.state.Updates():
			if !ok {
				return
			}
			if mode == modeShowing && d.game.GameRunning() {
				d.updater.DelayUpdate(st)
			}

		case <-cfgUpdates:
			// Settings may have changed; reflect them now instead of waiting
			// for the next real state change or poll tick.
			if mode == modeShowing {
				d.updater.ImmediateUpdate(d.state.Get())
			}

		case <-d.pauseSignal:
			reconcile()

		case <-ticker.C:
			reconcile()
		}
	}
}
