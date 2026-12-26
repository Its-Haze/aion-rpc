package state

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/its-haze/aion-rpc/pkg/types"
)

func TestManager_Apply_UpdatesAndNotifies(t *testing.T) {
	m := NewManager(zerolog.Nop())
	updates := m.Updates()

	m.Apply(func(s *State) { s.Phase = types.PhaseInGame })

	if got := m.Get().Phase; got != types.PhaseInGame {
		t.Errorf("Phase = %q, want in-game", got)
	}
	select {
	case st := <-updates:
		if st.Phase != types.PhaseInGame {
			t.Errorf("notified state has Phase = %q", st.Phase)
		}
	default:
		t.Error("Apply() did not notify Updates()")
	}
}

func TestManager_Apply_NoChangeDoesNotNotify(t *testing.T) {
	m := NewManager(zerolog.Nop())
	updates := m.Updates()
	m.Apply(func(s *State) { s.MapID = 42 })
	<-updates

	m.Apply(func(s *State) { s.MapID = 42 })

	select {
	case <-updates:
		t.Error("an Apply() that changed nothing still notified")
	default:
	}
}

func TestManager_Get_ReturnsACopy(t *testing.T) {
	m := NewManager(zerolog.Nop())
	m.Apply(func(s *State) { s.Character.Name = "Haze" })

	got := m.Get()
	got.Character.Name = "Someone Else"

	if m.Get().Character.Name != "Haze" {
		t.Error("mutating the state Get() returned changed the manager's own state")
	}
}

func TestManager_Subscribe_FansOutToEverySubscriber(t *testing.T) {
	m := NewManager(zerolog.Nop())
	updates := m.Updates()
	subA := m.Subscribe()
	subB := m.Subscribe()

	m.Apply(func(s *State) { s.MapID = 1110 })

	for name, ch := range map[string]<-chan *State{"A": subA, "B": subB} {
		select {
		case st := <-ch:
			if st.MapID != 1110 {
				t.Errorf("subscriber %s got MapID %d", name, st.MapID)
			}
		case <-time.After(time.Second):
			t.Errorf("subscriber %s received nothing", name)
		}
	}

	select {
	case st := <-updates:
		if st.MapID != 1110 {
			t.Errorf("Updates() got MapID %d", st.MapID)
		}
	default:
		t.Error("Updates() did not receive the change")
	}
}

func TestManager_Subscribe_CoalescesForASlowSubscriber(t *testing.T) {
	m := NewManager(zerolog.Nop())
	sub := m.Subscribe()

	m.Apply(func(s *State) { s.MapID = 1 })
	m.Apply(func(s *State) { s.MapID = 2 })
	m.Apply(func(s *State) { s.MapID = 3 })

	st := <-sub
	if st.MapID != 3 {
		t.Fatalf("expected the latest coalesced state (MapID=3), got %d", st.MapID)
	}
	select {
	case extra := <-sub:
		t.Fatalf("expected only the latest state buffered, also got MapID=%d", extra.MapID)
	default:
	}
}

func TestManager_ConcurrentApplyAndRead(t *testing.T) {
	m := NewManager(zerolog.Nop())
	sub := m.Subscribe()

	// A subscriber that never reads would otherwise hide a blocking send.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range sub {
		}
	}()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				m.Apply(func(s *State) { s.MapID = n*100 + j })
				_ = m.Get().PhaseContext()
			}
		}(i)
	}
	wg.Wait()

	m.Close()
	<-done
}

func TestManager_Close_ClosesEveryChannel(t *testing.T) {
	m := NewManager(zerolog.Nop())
	updates := m.Updates()
	sub := m.Subscribe()

	m.Close()

	if _, open := <-sub; open {
		t.Error("Close() left a subscriber channel open")
	}
	if _, open := <-updates; open {
		t.Error("Close() left the Updates() channel open")
	}

	// Shutdown order is not something a caller can always control, so both
	// of these have to hand back something already closed, not a hang.
	if _, open := <-m.Subscribe(); open {
		t.Error("Subscribe() after Close() returned a live channel")
	}
	if _, open := <-m.Updates(); open {
		t.Error("Updates() after Close() returned a live channel")
	}
	m.Close()
}

func TestManager_Updates_IsNotFedUntilItIsAskedFor(t *testing.T) {
	// A daemon that only subscribes would otherwise fill the shared buffer
	// and then warn about a dropped update on every single change.
	logs := &strings.Builder{}
	m := NewManager(zerolog.New(logs))

	for i := 0; i < updateBuffer+10; i++ {
		m.Apply(func(s *State) { s.MapID = i })
	}

	if strings.Contains(logs.String(), "dropping update") {
		t.Error("the unread Updates() channel filled up and started warning")
	}
}
