package state

import (
	"reflect"
	"testing"
	"time"

	"github.com/its-haze/aion-rpc/pkg/types"
)

func TestState_ContextAndActivity(t *testing.T) {
	for name, tt := range map[string]struct {
		phase    types.Phase
		mapID    int
		context  types.PresenceContext
		activity string
	}{
		"starting":     {types.PhaseStarting, 0, types.ContextCharacterSelect, "Starting the game"},
		"lobby":        {types.PhaseCharacterSelect, 0, types.ContextCharacterSelect, "Choosing a character"},
		"open world":   {types.PhaseInGame, 1110, types.ContextOpenWorld, "Exploring the world"},
		"dungeon":      {types.PhaseInGame, 600123, types.ContextDungeon, "In a dungeon"},
		"solo dungeon": {types.PhaseInGame, 320005, types.ContextDungeon, "Solo dungeon"},
		"raid":         {types.PhaseInGame, 600082, types.ContextRaid, "In a raid"},
		"abyss":        {types.PhaseInGame, 20, types.ContextAbyss, "Fighting in the Abyss"},
		"arena":        {types.PhaseInGame, 60, types.ContextArena, "In an arena match"},
		"unknown map":  {types.PhaseInGame, 999999, types.ContextOpenWorld, "Out adventuring"},
		// A map left over from before the lobby must not leak into it.
		"lobby after a dungeon": {types.PhaseCharacterSelect, 600123, types.ContextCharacterSelect, "Choosing a character"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &State{Phase: tt.phase, MapID: tt.mapID}
			if got := s.PhaseContext(); got != tt.context {
				t.Errorf("PhaseContext() = %q, want %q", got, tt.context)
			}
			if got := s.Activity(); got != tt.activity {
				t.Errorf("Activity() = %q, want %q", got, tt.activity)
			}
		})
	}
}

// change sets one field to something other than its zero value.
func change(t *testing.T, name string, v reflect.Value) {
	t.Helper()
	switch v.Kind() {
	case reflect.String:
		v.SetString("changed")
	case reflect.Int:
		v.SetInt(7)
	case reflect.Struct:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			v.Set(reflect.ValueOf(time.Unix(1700000000, 0).UTC()))
			return
		}
		change(t, name, v.Field(0))
	default:
		t.Fatalf("field %s has kind %s, which this test does not know how to change", name, v.Kind())
	}
}

// Every field has to count towards equality, or a change to it never reaches
// Discord. Reflection covers fields added later without touching this test.
func TestState_Equals_CoversEveryField(t *testing.T) {
	base := &State{}
	for i := 0; i < reflect.TypeOf(*base).NumField(); i++ {
		name := reflect.TypeOf(*base).Field(i).Name
		other := base.Copy()
		change(t, name, reflect.ValueOf(other).Elem().Field(i))
		if base.Equals(other) {
			t.Errorf("Equals() = true for states differing only in %s", name)
		}
	}
}

func TestState_Equals_NilAndIdentical(t *testing.T) {
	s := NewState()
	if s.Equals(nil) {
		t.Error("Equals(nil) = true")
	}
	if !s.Equals(s.Copy()) {
		t.Error("Equals() = false for a state and its own copy")
	}
}

func TestState_Copy_IsIndependent(t *testing.T) {
	s := NewState()
	c := s.Copy()
	c.MapID = 5
	if s.MapID != 0 {
		t.Errorf("mutating a copy changed the original: MapID = %d", s.MapID)
	}
	if (*State)(nil).Copy() != nil {
		t.Error("Copy() on a nil state should stay nil")
	}
}
