package gamelog

import (
	"time"

	"github.com/its-haze/aion-rpc/internal/world"
	"github.com/its-haze/aion-rpc/pkg/types"
)

// Session is what the log says about the running game so far. Replaying the
// file from the top gives the same result as having followed it live.
type Session struct {
	Phase types.Phase
	MapID int

	StartedAt time.Time // first line of the log
	PlaceAt   time.Time // when the player arrived where they are now

	// Picks counts character picks, so a switch is visible even when both
	// characters stand on the same map.
	Picks    int
	PickedAt time.Time
	Switched bool // the last pick was a switch while playing, not a login
	Level    int  // last level reached since the pick, 0 when none was logged

	reconnecting bool
}

// Apply folds one event into the session.
func (s *Session) Apply(ev Event) {
	if s.StartedAt.IsZero() {
		s.StartedAt, s.PlaceAt = ev.At, ev.At
	}

	switch ev.Kind {
	case KindTitle:
		s.leave(types.PhaseStarting, ev.At)
	case KindLobby:
		s.leave(types.PhaseCharacterSelect, ev.At)
	case KindReconnect:
		// A dropped connection logs a second pick of the same character.
		s.reconnecting = s.Phase == types.PhaseInGame
	case KindPick, KindSwitch:
		if !s.reconnecting {
			s.Picks++
			s.PickedAt, s.Switched = ev.At, ev.Kind == KindSwitch
			s.Level = 0
			s.MapID = 0
		}
		s.reconnecting = false
		s.enter(ev)
	case KindMap:
		s.enter(ev)
	case KindLevel:
		s.Level = ev.Value
	}
}

// leave drops everything that belonged to the character in play.
func (s *Session) leave(phase types.Phase, at time.Time) {
	s.reconnecting = false
	if s.Phase == phase {
		return
	}
	s.Phase, s.MapID, s.Level, s.PlaceAt = phase, 0, 0, at
}

// enter moves the player to a map. Loading screens inside one place keep the
// arrival time, so a dungeon's timer covers the whole run.
func (s *Session) enter(ev Event) {
	if s.Phase != types.PhaseInGame || s.MapID == 0 || !world.Same(s.MapID, ev.Value) {
		s.PlaceAt = ev.At
	}
	s.Phase, s.MapID = types.PhaseInGame, ev.Value
}
