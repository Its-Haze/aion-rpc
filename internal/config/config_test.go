package config

import (
	"encoding/json"
	"testing"

	"github.com/its-haze/aion-rpc/internal/presence/style"
	"github.com/its-haze/aion-rpc/pkg/types"
)

func TestClamp_BackfillsMissingTemplatesButKeepsUserEdits(t *testing.T) {
	c := DefaultConfig()
	c.Presence.Templates = map[string]TemplatePair{"dungeon": {Details: "custom {zone}"}}
	c.clamp()

	if c.Presence.Templates["dungeon"].Details != "custom {zone}" {
		t.Error("clamp overwrote a user-set template")
	}
	for _, ctx := range types.PresenceContexts() {
		if _, ok := c.Presence.Templates[string(ctx)]; !ok {
			t.Errorf("clamp did not backfill the missing %q template", ctx)
		}
	}
}

func TestValidate_ReportsEveryProblemAtOnce(t *testing.T) {
	c := DefaultConfig()
	c.DiscordAppID = ""
	c.Theme = "neon"
	c.Behavior.CloseAction = "explode"
	c.Display.Parts.Timer = "sundial"
	c.Display.Privacy = "hidden"
	c.Characters.Region = "mars"
	c.Advanced.UpdateInterval = 10

	err := c.Validate()
	if err == nil {
		t.Fatal("Validate accepted an invalid config")
	}
	for _, want := range []string{"discord_app_id", "theme", "close_action", "update_interval", "display.parts", "display.privacy", "characters.region"} {
		if !contains(err.Error(), want) {
			t.Errorf("error %q missing mention of %q", err, want)
		}
	}
}

func TestValidate_DoesNotMutate(t *testing.T) {
	c := DefaultConfig()
	c.DiscordAppID = ""
	c.Advanced.UpdateInterval = 10

	before, _ := json.Marshal(c)
	_ = c.Validate()
	after, _ := json.Marshal(c)

	if string(before) != string(after) {
		t.Fatalf("Validate mutated the config:\n%s\n%s", before, after)
	}
}

func TestValidate_AcceptsDefault(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatalf("DefaultConfig failed validation: %v", err)
	}
}

func TestClamp_RepairsOutOfBounds(t *testing.T) {
	c := &Config{
		Theme:    "bogus",
		Advanced: AdvancedConfig{UpdateInterval: 50},
	}
	c.clamp()

	if c.DiscordAppID == "" {
		t.Error("clamp left DiscordAppID empty")
	}
	if c.Theme != ThemeSystem {
		t.Errorf("Theme = %q, want %q", c.Theme, ThemeSystem)
	}
	// A file written before close_action existed has it empty; asking is the
	// only safe repair, since quitting silently would surprise the user.
	if c.Behavior.CloseAction != CloseAsk {
		t.Errorf("CloseAction = %q, want %q", c.Behavior.CloseAction, CloseAsk)
	}
	if c.Advanced.UpdateInterval != DefaultConfig().Advanced.UpdateInterval {
		t.Errorf("UpdateInterval = %d, want default", c.Advanced.UpdateInterval)
	}
	if c.Presence.Templates == nil {
		t.Error("clamp left nested maps nil")
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("config still invalid after clamp: %v", err)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// Showing more than the user chose is the one repair that cannot be undone,
// so a privacy level the app cannot read becomes the strictest one.
func TestClamp_AnUnreadablePrivacyLevelHidesEverything(t *testing.T) {
	c := DefaultConfig()
	c.Display.Privacy = "hidden"
	c.clamp()
	if c.Display.Privacy != PrivacyPrivate {
		t.Errorf("privacy = %q, want %q", c.Display.Privacy, PrivacyPrivate)
	}
}

func TestClamp_KeepsPartsChangedByHand(t *testing.T) {
	c := DefaultConfig()
	c.Display.Parts.LargeImage = style.LargeZone
	c.Display.Parts.Details = ""
	c.Display.Parts.Timer = "sundial"
	c.clamp()
	if c.Display.Parts.LargeImage != style.LargeZone || c.Display.Parts.Details != "" {
		t.Errorf("clamp overwrote a deliberate choice: %+v", c.Display.Parts)
	}
	if c.Display.Parts.Timer != style.TimerPlace {
		t.Errorf("timer = %q, want the default", c.Display.Parts.Timer)
	}
}
