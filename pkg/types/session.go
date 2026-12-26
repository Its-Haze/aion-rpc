// Package types holds the vocabulary the daemon, the state model and the
// presence builder share.
package types

// Phase is how far into the game client the player is, read from the game's
// own log. The zero value is a client that is still starting.
type Phase string

const (
	PhaseStarting        Phase = ""
	PhaseCharacterSelect Phase = "character-select"
	PhaseInGame          Phase = "in-game"
)

// PresenceContext names one of the situations a presence is built for. The
// values are config keys, and the frontend duplicates them.
type PresenceContext string

const (
	ContextCharacterSelect PresenceContext = "character-select"
	ContextOpenWorld       PresenceContext = "open-world"
	ContextDungeon         PresenceContext = "dungeon"
	ContextRaid            PresenceContext = "raid"
	ContextAbyss           PresenceContext = "abyss"
	ContextArena           PresenceContext = "arena"
)

// PresenceContexts lists every context in the order the settings show them.
func PresenceContexts() []PresenceContext {
	return []PresenceContext{
		ContextCharacterSelect, ContextOpenWorld, ContextDungeon,
		ContextRaid, ContextAbyss, ContextArena,
	}
}

// IsContext reports whether ctx is one this app knows.
func IsContext(ctx PresenceContext) bool {
	for _, known := range PresenceContexts() {
		if ctx == known {
			return true
		}
	}
	return false
}

// Profile is what the official character site publishes about one character.
// It stays comparable so the state can detect a change with ==.
type Profile struct {
	Name        string `json:"name"`
	Server      string `json:"server"`
	Class       string `json:"class"`
	Faction     string `json:"faction"`
	Level       int    `json:"level"`
	CombatPower int    `json:"combat_power"`
	ItemLevel   int    `json:"item_level"`
	Legion      string `json:"legion"`
	Title       string `json:"title"`
	Portrait    string `json:"portrait"`
}

// The two factions, in the spelling the app shows.
const (
	FactionElyos    = "Elyos"
	FactionAsmodian = "Asmodian"
)
