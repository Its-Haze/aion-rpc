// Package state holds everything the presence builder reads, and the manager
// that guards it.
package state

import (
	"time"

	"github.com/its-haze/aion-rpc/internal/world"
	"github.com/its-haze/aion-rpc/pkg/types"
)

// State is the whole of what a presence is built from. The game's log fills
// everything except Character, which comes from the character lookup.
type State struct {
	Phase types.Phase `json:"phase"`
	MapID int         `json:"map_id"`

	// Character is the zero value until the app knows who is being played.
	Character types.Profile `json:"character"`

	StartedAt time.Time `json:"started_at"` // when the game session began
	PlaceAt   time.Time `json:"place_at"`   // when the player arrived here
}

// NewState returns the state of a game that has only just started.
func NewState() *State {
	now := time.Now()
	return &State{StartedAt: now, PlaceAt: now}
}

// Place is where the player is, or the zero Place outside the game world.
func (s *State) Place() world.Place {
	if s.Phase != types.PhaseInGame {
		return world.Place{}
	}
	return world.Lookup(s.MapID)
}

// PhaseContext derives the presence context. Everything before the character
// is in the world counts as character select.
func (s *State) PhaseContext() types.PresenceContext {
	if s.Phase != types.PhaseInGame {
		return types.ContextCharacterSelect
	}
	return s.Place().Context()
}

// Activity is the plain description of what the player is doing.
func (s *State) Activity() string {
	switch s.Phase {
	case types.PhaseInGame:
		return s.Place().Activity()
	case types.PhaseCharacterSelect:
		return "Choosing a character"
	}
	return "Starting the game"
}

// Equals compares every field, so a field added later counts towards change
// detection. Times compare by instant, since == also weighs their location.
func (s *State) Equals(other *State) bool {
	if other == nil {
		return false
	}
	if !s.StartedAt.Equal(other.StartedAt) || !s.PlaceAt.Equal(other.PlaceAt) {
		return false
	}
	a, b := *s, *other
	a.StartedAt, b.StartedAt = time.Time{}, time.Time{}
	a.PlaceAt, b.PlaceAt = time.Time{}, time.Time{}
	return a == b
}

// Copy returns an independent state. Handing callers a copy is what lets
// Get() be read without a lock held.
func (s *State) Copy() *State {
	if s == nil {
		return nil
	}
	c := *s
	return &c
}
