package daemon

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/its-haze/aion-rpc/internal/config"
	"github.com/its-haze/aion-rpc/internal/discord"
	"github.com/its-haze/aion-rpc/internal/state"
	"github.com/its-haze/aion-rpc/pkg/types"
)

type fakeRunner struct {
	started   atomic.Bool
	stopped   atomic.Bool
	connected atomic.Bool
}

func (r *fakeRunner) Run(ctx context.Context) {
	r.started.Store(true)
	<-ctx.Done()
	r.stopped.Store(true)
}

// fakeGame reports a game the test starts and stops by hand.
type fakeGame struct {
	fakeRunner
	gameUp atomic.Bool
}

func (r *fakeGame) GameRunning() bool { return r.gameUp.Load() }
func (r *fakeGame) LogMissing() bool  { return false }

func (r *fakeRunner) Connected() bool { return r.connected.Load() }

// fakePresenceSender stands in for a real Discord IPC connection; UpdatePresence
// fails while connected is false, like discord.Client when Discord is unreachable.
type fakePresenceSender struct {
	mu        sync.Mutex
	sends     []*discord.RPCData
	cleared   int32
	connected atomic.Bool
}

func (f *fakePresenceSender) UpdatePresence(rpcData *discord.RPCData) error {
	if !f.connected.Load() {
		return errors.New("not connected to Discord RPC")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sends = append(f.sends, rpcData.Copy())
	return nil
}

func (f *fakePresenceSender) ClearPresence() error {
	atomic.AddInt32(&f.cleared, 1)
	return nil
}

func (f *fakePresenceSender) IsConnected() bool { return f.connected.Load() }

func (f *fakePresenceSender) lastSend() *discord.RPCData {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sends) == 0 {
		return nil
	}
	return f.sends[len(f.sends)-1]
}

func (f *fakePresenceSender) sendCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sends)
}

func (f *fakePresenceSender) clearCount() int32 {
	return atomic.LoadInt32(&f.cleared)
}

// newTestDaemonDeps builds an Updater over a fake sender and a fresh state
// manager. cfg is applied to the store the Updater reads.
func newTestDaemonDeps(cfg *config.Config) (*discord.Updater, *state.Manager, *fakePresenceSender) {
	logger := zerolog.Nop()
	sender := &fakePresenceSender{}
	sender.connected.Store(true) // Discord connected by default; tests that care override it.
	updater := discord.NewUpdater(sender, config.NewStore(cfg), logger)
	return updater, state.NewManager(logger), sender
}

func defaultTestConfig() *config.Config {
	cfg := config.DefaultConfig()
	cfg.Advanced.UpdateInterval = config.MinUpdateInterval
	return cfg
}

func newTestDaemon(t *testing.T, cfg *config.Config) (*Daemon, *fakeRunner, *fakeGame, *state.Manager, *fakePresenceSender) {
	t.Helper()
	updater, stateMgr, sender := newTestDaemonDeps(cfg)
	discordRunner := &fakeRunner{}
	game := &fakeGame{}
	d := New(discordRunner, game, updater, stateMgr, zerolog.Nop(), testPollInterval)
	return d, discordRunner, game, stateMgr, sender
}

func TestDaemon_RunStartsEveryPartAndBlocksUntilCanceled(t *testing.T) {
	d, discordRunner, game, _, _ := newTestDaemon(t, defaultTestConfig())

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		d.Run(ctx)
		close(done)
	}()

	waitFor(t, testTimeout, func() bool {
		return discordRunner.started.Load() && game.started.Load()
	})

	select {
	case <-done:
		t.Fatal("Run returned before ctx was canceled")
	default:
	}

	cancel()
	select {
	case <-done:
	case <-time.After(testTimeout):
		t.Fatal("Run did not return after ctx cancellation")
	}

	if !discordRunner.stopped.Load() || !game.stopped.Load() {
		t.Fatal("expected both supervisors to observe ctx cancellation")
	}
}

func TestDaemon_PresenceOnceGameAndDiscordAreUp(t *testing.T) {
	d, discordRunner, game, _, sender := newTestDaemon(t, defaultTestConfig())
	discordRunner.connected.Store(true)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go d.Run(ctx)

	game.gameUp.Store(true)

	waitFor(t, testTimeout, func() bool {
		last := sender.lastSend()
		return last != nil && strings.HasPrefix(last.Details, "Starting the game")
	})
}

func TestDaemon_PresenceFollowsStateChangesOnceConnected(t *testing.T) {
	d, discordRunner, game, stateMgr, sender := newTestDaemon(t, defaultTestConfig())
	discordRunner.connected.Store(true)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go d.Run(ctx)

	game.gameUp.Store(true)
	waitFor(t, testTimeout, func() bool { return sender.sendCount() > 0 })

	stateMgr.Apply(func(st *state.State) { st.Phase, st.MapID = types.PhaseInGame, 1110 })

	waitFor(t, testTimeout, func() bool {
		last := sender.lastSend()
		return last != nil && last.Details == "Exploring the world · Altgard"
	})
}

func TestDaemon_ResendsPresenceOnConfigChangeWhileConnected(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	sender := &fakePresenceSender{}
	sender.connected.Store(true)
	store := config.NewStore(defaultTestConfig())
	updater := discord.NewUpdater(sender, store, zerolog.Nop())
	stateMgr := state.NewManager(zerolog.Nop())

	discordRunner := &fakeRunner{}
	discordRunner.connected.Store(true)
	game := &fakeGame{}
	d := New(discordRunner, game, updater, stateMgr, zerolog.Nop(), testPollInterval)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go d.Run(ctx)

	game.gameUp.Store(true)
	waitFor(t, testTimeout, func() bool { return sender.sendCount() > 0 })

	// A config change alone, no state change, must trigger an immediate resend.
	before := sender.sendCount()
	next := *defaultTestConfig()
	next.Display.Parts.Details = "Something else"
	if err := store.Apply(next); err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	waitFor(t, testTimeout, func() bool { return sender.sendCount() > before })
}

func TestDaemon_PauseClearsPresenceAndUnpauseResumes(t *testing.T) {
	d, discordRunner, game, stateMgr, sender := newTestDaemon(t, defaultTestConfig())
	discordRunner.connected.Store(true)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go d.Run(ctx)

	if d.IsPaused() {
		t.Fatal("a fresh Daemon must start unpaused")
	}

	game.gameUp.Store(true)
	waitFor(t, testTimeout, func() bool { return sender.sendCount() > 0 })

	before := sender.clearCount()
	d.SetPaused(true)
	waitFor(t, testTimeout, func() bool { return sender.clearCount() > before })

	sendsWhilePaused := sender.sendCount()
	stateMgr.Apply(func(st *state.State) { st.Phase, st.MapID = types.PhaseInGame, 1110 })
	time.Sleep(10 * testPollInterval)
	if sender.sendCount() != sendsWhilePaused {
		t.Fatalf("presence sent while paused: before=%d after=%d", sendsWhilePaused, sender.sendCount())
	}

	resumeBefore := sender.sendCount()
	d.SetPaused(false)
	waitFor(t, testTimeout, func() bool { return sender.sendCount() > resumeBefore })
}

// countingWriter counts Write calls, standing in for a log sink so tests can
// assert on log volume without parsing log lines.
type countingWriter struct {
	n atomic.Int32
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.n.Add(1)
	return len(p), nil
}

func TestDaemon_LogsOnceWhileWaitingForDiscordThenAgainOnNextEdge(t *testing.T) {
	updater, stateMgr, _ := newTestDaemonDeps(defaultTestConfig())
	writer := &countingWriter{}
	discordRunner := &fakeRunner{} // starts disconnected
	game := &fakeGame{}
	d := New(discordRunner, game, updater, stateMgr, zerolog.New(writer), testPollInterval)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go d.Run(ctx)

	game.gameUp.Store(true) // Aion 2 up, Discord still unreachable
	waitFor(t, testTimeout, func() bool { return writer.n.Load() >= 1 })

	time.Sleep(10 * testPollInterval)
	if got := writer.n.Load(); got != 1 {
		t.Fatalf("expected exactly one log line while waiting, got %d", got)
	}

	discordRunner.connected.Store(true) // Discord connects; no new log on this edge
	time.Sleep(10 * testPollInterval)
	if got := writer.n.Load(); got != 1 {
		t.Fatalf("expected no additional log line once Discord connects, got %d", got)
	}

	discordRunner.connected.Store(false) // Discord drops again while Aion 2 still up
	waitFor(t, testTimeout, func() bool { return writer.n.Load() >= 2 })
}

func TestDaemon_ResendsPresenceOnceDiscordConnectsAfterTheGame(t *testing.T) {
	d, discordRunner, game, _, sender := newTestDaemon(t, defaultTestConfig())
	sender.connected.Store(false) // Discord not reachable yet, like the real Client

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go d.Run(ctx)

	game.gameUp.Store(true)
	time.Sleep(10 * testPollInterval)
	if sender.sendCount() != 0 {
		t.Fatalf("expected no successful sends while Discord isn't connected, got %d", sender.sendCount())
	}

	sender.connected.Store(true)
	discordRunner.connected.Store(true)

	waitFor(t, testTimeout, func() bool {
		last := sender.lastSend()
		return last != nil && strings.HasPrefix(last.Details, "Starting the game")
	})
}

func TestDaemon_ShowsPresenceOnlyWhileTheGameRuns(t *testing.T) {
	d, discordRunner, game, _, sender := newTestDaemon(t, defaultTestConfig())
	discordRunner.connected.Store(true)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go d.Run(ctx)

	waitFor(t, testTimeout, func() bool { return sender.clearCount() > 0 })
	if sender.sendCount() != 0 {
		t.Fatal("sent a presence with the game closed")
	}

	game.gameUp.Store(true)
	waitFor(t, testTimeout, func() bool { return sender.sendCount() > 0 })

	before := sender.clearCount()
	game.gameUp.Store(false)
	waitFor(t, testTimeout, func() bool { return sender.clearCount() > before })
}
