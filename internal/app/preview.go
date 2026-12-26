package app

import (
	"fmt"
	"slices"
	"time"

	"github.com/its-haze/aion-rpc/internal/config"
	"github.com/its-haze/aion-rpc/internal/discord"
	"github.com/its-haze/aion-rpc/internal/presence/template"
	"github.com/its-haze/aion-rpc/internal/state"
	"github.com/its-haze/aion-rpc/pkg/types"
)

// Preview is one situation rendered by the same code a real send uses.
type Preview struct {
	Presence *discord.RPCData `json:"presence"`
	// Hidden is true when the settings show nothing at all here.
	Hidden   bool     `json:"hidden"`
	Warnings []string `json:"warnings"`
}

// previewMaps is a well-known place for each situation.
var previewMaps = map[types.PresenceContext]int{
	types.ContextOpenWorld: 1110,
	types.ContextDungeon:   600123,
	types.ContextRaid:      600082,
	types.ContextAbyss:     20,
	types.ContextArena:     60,
}

// sampleCharacter stands in until the user has added one of their own.
var sampleCharacter = types.Profile{
	Name: "Kaelis", Server: "Siel", Class: "Cleric", Faction: types.FactionAsmodian,
	Level: 45, CombatPower: 78621, ItemLevel: 1557, Legion: "Night Watch", Title: "Little Brat",
	Portrait: discord.SamplePortraitURL(),
}

// GetTemplateTokens returns the {token} names text can use.
func (a *App) GetTemplateTokens() []string { return template.Tokens() }

// GetPreview renders draft settings for one situation, with the character
// played last or a sample one. Nothing is saved or sent.
func (a *App) GetPreview(draft config.Config, context string) (Preview, error) {
	ctx := types.PresenceContext(context)
	if !types.IsContext(ctx) {
		return Preview{}, fmt.Errorf("unknown situation %q", context)
	}

	now := time.Now()
	st := &state.State{StartedAt: now.Add(-48 * time.Minute), PlaceAt: now.Add(-12 * time.Minute)}
	if ctx == types.ContextCharacterSelect {
		st.Phase = types.PhaseCharacterSelect
	} else {
		st.Phase, st.MapID, st.Character = types.PhaseInGame, previewMaps[ctx], a.previewCharacter()
	}

	return Preview{
		Presence: discord.MapStateToPresence(st, &draft),
		Hidden:   discord.ShouldClearPresence(st, &draft),
		Warnings: unknownTokens(draft, context),
	}, nil
}

func (a *App) previewCharacter() types.Profile {
	if a.characters != nil {
		if list := a.characters.Snapshot().Characters; len(list) > 0 {
			return list[0].Profile
		}
	}
	return sampleCharacter
}

// unknownTokens lists every {token} in use that does not exist, so a typo
// shows up while typing instead of on Discord.
func unknownTokens(cfg config.Config, context string) []string {
	var warnings []string
	own := cfg.Presence.Templates[context]
	for _, text := range []string{cfg.Display.Parts.Details, cfg.Display.Parts.State, own.Details, own.State} {
		_, unknown := template.Render(text, nil)
		for _, name := range unknown {
			warnings = append(warnings, fmt.Sprintf("{%s} is not a value the app knows", name))
		}
	}
	slices.Sort(warnings)
	return slices.Compact(warnings)
}
