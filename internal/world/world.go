// Package world turns the map numbers in Aion 2's log into places. The list
// is maps.json, so a game patch usually needs an edit there and nothing else.
package world

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/its-haze/aion-rpc/pkg/types"
)

// Kind is what sort of place a map is. It picks the activity text, the
// artwork and which presence context applies.
type Kind string

const (
	KindUnknown Kind = ""
	KindWorld   Kind = "world"
	KindSolo    Kind = "solo"
	KindDungeon Kind = "dungeon"
	KindRaid    Kind = "raid"
	KindAbyss   Kind = "abyss"
	KindArena   Kind = "arena"
	KindEvent   Kind = "event"
)

// Place is one map. Name is empty when the app has no name for it.
type Place struct {
	ID   int
	Name string
	Kind Kind
	Art  string // file name of its own picture in assets/, empty for most
}

//go:embed maps.json
var mapsJSON []byte

type entry struct {
	Name string `json:"name"`
	Kind Kind   `json:"kind"`
	Art  string `json:"art"`
	IDs  []int  `json:"ids"`
}

var places = mustLoad(mapsJSON)

func mustLoad(raw []byte) map[int]Place {
	var entries []entry
	if err := json.Unmarshal(raw, &entries); err != nil {
		panic(fmt.Sprintf("world: maps.json: %v", err))
	}
	out := map[int]Place{}
	for _, e := range entries {
		for _, id := range e.IDs {
			out[id] = Place{ID: id, Name: e.Name, Kind: e.Kind, Art: e.Art}
		}
	}
	return out
}

// All returns every named place.
func All() []Place { return slices.Collect(maps.Values(places)) }

// Lookup returns the place for a map number. An unlisted one keeps its number
// and gets a kind from the block the game numbers it in, never a name.
func Lookup(id int) Place {
	if p, ok := places[id]; ok {
		return p
	}
	return Place{ID: id, Kind: kindFor(id)}
}

// kindFor guesses from the numbering seen across the known maps.
func kindFor(id int) Kind {
	switch {
	case id >= 200000 && id < 500000:
		return KindSolo
	case id >= 510000 && id < 520000:
		return KindEvent
	case id >= 600000 && id < 700000:
		return KindDungeon
	}
	return KindUnknown
}

// Same reports whether two map numbers are one place to a player. Difficulty
// versions of a dungeon share a name, and moving within one is not a new run.
func Same(a, b int) bool {
	if a == b {
		return true
	}
	name := Lookup(a).Name
	return name != "" && name == Lookup(b).Name
}

// Context is the presence context a place belongs to.
func (p Place) Context() types.PresenceContext {
	switch p.Kind {
	case KindSolo, KindDungeon:
		return types.ContextDungeon
	case KindRaid:
		return types.ContextRaid
	case KindAbyss:
		return types.ContextAbyss
	case KindArena:
		return types.ContextArena
	}
	return types.ContextOpenWorld
}

// Activity is the plain description of what happens in a place.
func (p Place) Activity() string {
	switch p.Kind {
	case KindSolo:
		return "Solo dungeon"
	case KindDungeon:
		return "In a dungeon"
	case KindRaid:
		return "In a raid"
	case KindAbyss:
		return "Fighting in the Abyss"
	case KindArena:
		return "In an arena match"
	case KindEvent:
		return "In a field event"
	case KindWorld:
		return "Exploring the world"
	}
	return "Out adventuring"
}
