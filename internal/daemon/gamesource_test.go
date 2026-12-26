package daemon

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/its-haze/aion-rpc/internal/gamelog"
	"github.com/its-haze/aion-rpc/internal/state"
	"github.com/its-haze/aion-rpc/pkg/constants"
	"github.com/its-haze/aion-rpc/pkg/types"
)

// fakeProcessChecker reports whichever process names the test has started.
type fakeProcessChecker struct {
	mu      sync.Mutex
	running map[string]bool
	err     error
}

func newFakeProcessChecker() *fakeProcessChecker {
	return &fakeProcessChecker{running: map[string]bool{}}
}

func (f *fakeProcessChecker) set(name string, up bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.running[name] = up
}

func (f *fakeProcessChecker) setDiscordRunning(up bool) { f.set(constants.DiscordProcessName, up) }

func (f *fakeProcessChecker) setErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

func (f *fakeProcessChecker) IsRunning(names ...string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.ContainsFunc(names, func(n string) bool { return f.running[n] }), f.err
}

type fakeLog struct {
	begins    []time.Time
	polls     int
	events    []gamelog.Event
	restarted bool
	err       error
}

func (f *fakeLog) Begin(seenStarting time.Time) { f.begins = append(f.begins, seenStarting) }
func (f *fakeLog) Poll() ([]gamelog.Event, bool, error) {
	f.polls++
	events, restarted := f.events, f.restarted
	f.events, f.restarted = nil, false
	return events, restarted, f.err
}

type fakeTracker struct{ calls []string }

func (f *fakeTracker) Picked(_ time.Time, _ bool) { f.calls = append(f.calls, "picked") }
func (f *fakeTracker) Left()                      { f.calls = append(f.calls, "left") }
func (f *fakeTracker) SetLevel(int)               { f.calls = append(f.calls, "level") }
func (f *fakeTracker) Tick(context.Context)       {}

// count returns how often the tracker heard call since the last look.
func (f *fakeTracker) count(call string) int {
	n := 0
	for _, c := range f.calls {
		if c == call {
			n++
		}
	}
	f.calls = nil
	return n
}

type gameRig struct {
	*GameSource
	checker *fakeProcessChecker
	log     *fakeLog
	tracker *fakeTracker
	state   *state.Manager
}

func newGameRig() *gameRig {
	r := &gameRig{checker: newFakeProcessChecker(), log: &fakeLog{}, tracker: &fakeTracker{}, state: state.NewManager(zerolog.Nop())}
	r.GameSource = NewGameSource(r.checker, r.log, r.tracker, r.state, zerolog.Nop(), testPollInterval, testPollInterval)
	return r
}

func (r *gameRig) launch() {
	r.checker.set(constants.AionProcessName, true)
	r.checkProcess()
}

func (r *gameRig) write(events ...gamelog.Event) {
	r.log.events = events
	r.readLog()
}

var at = time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)

func pick(mapID int) gamelog.Event {
	return gamelog.Event{At: at, Kind: gamelog.KindPick, Value: mapID}
}

func TestGameSource_IdlesUntilTheGameStarts(t *testing.T) {
	r := newGameRig()
	ctx, cancel := context.WithTimeout(t.Context(), 20*testPollInterval)
	defer cancel()
	r.Run(ctx)
	if r.log.polls != 0 || len(r.log.begins) != 0 || len(r.tracker.calls) != 0 {
		t.Fatalf("touched the log or the characters with the game closed: %+v %v", r.log, r.tracker.calls)
	}
}

func TestGameSource_TellsAFreshLaunchFromAGameAlreadyRunning(t *testing.T) {
	already := newGameRig()
	already.launch()
	if !already.log.begins[0].IsZero() {
		t.Error("a game that was up before the app has no known start time")
	}

	fresh := newGameRig()
	fresh.checkProcess()
	fresh.launch()
	if fresh.log.begins[0].IsZero() {
		t.Error("a launch the app saw should carry its time")
	}
}

func TestGameSource_FollowsPickSwitchAndClose(t *testing.T) {
	r := newGameRig()
	r.launch()
	r.write(gamelog.Event{At: at, Kind: gamelog.KindLobby})
	if got := r.state.Get().Phase; got != types.PhaseCharacterSelect {
		t.Fatalf("phase = %v at the character list", got)
	}

	r.tracker.count("")
	r.write(pick(1110))
	if st := r.state.Get(); st.Phase != types.PhaseInGame || st.MapID != 1110 {
		t.Fatalf("after a pick: %+v", st)
	}
	if r.tracker.count("picked") != 1 {
		t.Fatal("the pick did not reach the characters")
	}

	r.state.Apply(func(st *state.State) { st.Character.Name = "Ayla" })
	r.write(gamelog.Event{At: at, Kind: gamelog.KindMap, Value: 600123})
	if r.state.Get().Character.Name != "Ayla" || r.tracker.count("picked") != 0 {
		t.Fatal("a map change must keep the character")
	}

	r.write(pick(600123))
	if r.state.Get().Character.Name != "" || r.tracker.count("picked") != 1 {
		t.Fatal("a switch must drop the old character")
	}

	r.checker.set(constants.AionProcessName, false)
	r.checkProcess()
	if st := r.state.Get(); st.Phase != types.PhaseStarting || st.MapID != 0 || r.GameRunning() {
		t.Fatalf("after closing the game: %+v", st)
	}
	if r.tracker.count("left") != 1 {
		t.Fatal("closing the game did not reach the characters")
	}
}

func TestGameSource_CatchingUpOnAnOldLogPicksOnce(t *testing.T) {
	r := newGameRig()
	r.log.events = []gamelog.Event{{At: at, Kind: gamelog.KindLobby}, pick(1110), pick(1110), {At: at, Kind: gamelog.KindLevel, Value: 45}}
	r.launch()
	if got := r.tracker.calls; !slices.Equal(got, []string{"picked", "level"}) {
		t.Fatalf("calls = %v", got)
	}
}

func TestGameSource_AProcessListHiccupChangesNothing(t *testing.T) {
	r := newGameRig()
	r.launch()
	r.checker.set(constants.AionProcessName, false)
	r.checker.setErr(errors.New("busy"))
	r.checkProcess()
	if !r.GameRunning() {
		t.Error("an unreadable process list closed the game")
	}
}

func TestGameSource_ReportsAMissingLogOnlyAfterAWhile(t *testing.T) {
	r := newGameRig()
	r.log.err = gamelog.ErrNoLog
	r.launch()
	if r.LogMissing() {
		t.Fatal("reported a missing log while the game is still loading")
	}
	r.noLogFrom = time.Now().Add(-logMissingAfter)
	r.readLog()
	if !r.LogMissing() || !r.GameRunning() {
		t.Fatal("the log is missing but the game is still up")
	}
	r.log.err = nil
	r.readLog()
	if r.LogMissing() {
		t.Error("still reported missing once the log is back")
	}
}
