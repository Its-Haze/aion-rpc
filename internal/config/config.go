package config

import (
	"errors"
	"fmt"

	"github.com/its-haze/aion-rpc/internal/presence/style"
	"github.com/its-haze/aion-rpc/pkg/constants"
	"github.com/its-haze/aion-rpc/pkg/types"
)

// CurrentSchemaVersion is the version stamped on every config the app writes.
const CurrentSchemaVersion = 1

// Config is the versioned settings tree. It is persisted as JSON and edited
// through the GUI; nothing reads settings from CLI flags.
type Config struct {
	SchemaVersion      int    `json:"schema_version"`
	DiscordAppID       string `json:"discord_app_id"`
	Theme              string `json:"theme"`               // system | light | dark
	OnboardingComplete bool   `json:"onboarding_complete"` // first-run walkthrough finished

	Display    DisplayConfig    `json:"display"`
	Presence   PresenceConfig   `json:"presence"`
	Characters CharactersConfig `json:"characters"`
	Behavior   BehaviorConfig   `json:"behavior"`
	Advanced   AdvancedConfig   `json:"advanced"`
}

// DisplayConfig holds what presence shows.
type DisplayConfig struct {
	Parts   style.Parts `json:"parts"`   // what goes where
	Privacy string      `json:"privacy"` // open | discreet | private
}

// PresenceConfig holds presence-wide text settings.
type PresenceConfig struct {
	// ShowCharacterSelect keeps the status up before a character is picked.
	ShowCharacterSelect bool                    `json:"show_character_select"`
	Templates           map[string]TemplatePair `json:"templates"` // per-situation text, keyed by context
}

// TemplatePair replaces the two chosen lines in one situation. A blank line
// keeps the chosen one.
type TemplatePair struct {
	Details string `json:"details"`
	State   string `json:"state"`
}

// CharactersConfig holds how the app finds out who is being played.
type CharactersConfig struct {
	Lookup bool   `json:"lookup"` // read profiles from the official site
	Region string `json:"region"` // the region new characters are searched in
}

// BehaviorConfig holds launch-related settings.
type BehaviorConfig struct {
	LaunchAtStartup bool   `json:"launch_at_startup"` // start with Windows
	CloseAction     string `json:"close_action"`      // ask | tray | quit
	NotifyUpdates   bool   `json:"notify_updates"`    // show system notifications when update available
}

// AdvancedConfig holds tuning knobs and debug options.
type AdvancedConfig struct {
	UpdateInterval int  `json:"update_interval"` // RPC update throttle, ms
	DebugMode      bool `json:"debug_mode"`      // verbose logging
}

// DefaultConfig returns a fully populated tree at the current schema version.
func DefaultConfig() *Config {
	return &Config{
		SchemaVersion:      CurrentSchemaVersion,
		DiscordAppID:       constants.DiscordAppIDDefault,
		Theme:              ThemeSystem,
		OnboardingComplete: false,
		Display: DisplayConfig{
			Parts:   style.Default(),
			Privacy: PrivacyOpen,
		},
		Presence: PresenceConfig{
			ShowCharacterSelect: true,
			Templates:           blankTemplates(),
		},
		Characters: CharactersConfig{Lookup: true, Region: RegionEurope},
		Behavior: BehaviorConfig{
			LaunchAtStartup: true,
			CloseAction:     CloseAsk,
			NotifyUpdates:   true,
		},
		Advanced: AdvancedConfig{
			UpdateInterval: constants.DefaultUpdateInterval,
			DebugMode:      false,
		},
	}
}

// blankTemplates gives every situation an entry, so the settings always have
// something to show and edit.
func blankTemplates() map[string]TemplatePair {
	m := make(map[string]TemplatePair, len(types.PresenceContexts()))
	for _, ctx := range types.PresenceContexts() {
		m[string(ctx)] = TemplatePair{}
	}
	return m
}

// Bounds for the numeric settings. Shared by Validate and clamp so the
// reject path and the load-time repair path can't drift apart.
const (
	MinUpdateInterval = 500
	MaxUpdateInterval = 10000
)

// Privacy levels. Each hides everything the one before it hides.
const (
	PrivacyOpen     = "open"
	PrivacyDiscreet = "discreet" // no name, portrait, server, legion, title or power
	PrivacyPrivate  = "private"  // also no class, level, faction or exact zone
)

func validPrivacy(p string) bool {
	return p == PrivacyOpen || p == PrivacyDiscreet || p == PrivacyPrivate
}

// Regions, in the spelling the official character site uses.
const (
	RegionEurope = "eu"
	RegionNAEast = "nae"
	RegionNAWest = "naw"
	RegionAsia   = "as"
)

func validRegion(r string) bool {
	return r == RegionEurope || r == RegionNAEast || r == RegionNAWest || r == RegionAsia
}

// Theme values.
const (
	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

func validTheme(t string) bool {
	return t == ThemeSystem || t == ThemeLight || t == ThemeDark
}

// What closing the window does. CloseAsk shows the in-app confirmation; the
// other two skip it once the user has picked "remember my choice".
const (
	CloseAsk  = "ask"
	CloseTray = "tray"
	CloseQuit = "quit"
)

func validCloseAction(a string) bool {
	return a == CloseAsk || a == CloseTray || a == CloseQuit
}

// Validate reports every problem with c without changing it. Store.Apply and
// Save call this and surface the error; the GUI shows it next to the field.
func (c *Config) Validate() error {
	var errs []error

	if c.DiscordAppID == "" {
		errs = append(errs, errors.New("discord_app_id must not be empty"))
	}
	if !validTheme(c.Theme) {
		errs = append(errs, fmt.Errorf("theme must be one of %q, %q, %q", ThemeSystem, ThemeLight, ThemeDark))
	}
	if p := c.Display.Parts; !style.ValidLarge(p.LargeImage) || !style.ValidSmall(p.SmallImage) || !style.ValidTimer(p.Timer) {
		errs = append(errs, errors.New("display.parts has an unknown choice"))
	}
	if !validPrivacy(c.Display.Privacy) {
		errs = append(errs, fmt.Errorf("display.privacy must be one of %q, %q, %q", PrivacyOpen, PrivacyDiscreet, PrivacyPrivate))
	}
	if !validRegion(c.Characters.Region) {
		errs = append(errs, fmt.Errorf("characters.region must be one of %q, %q, %q, %q", RegionEurope, RegionNAEast, RegionNAWest, RegionAsia))
	}
	if !validCloseAction(c.Behavior.CloseAction) {
		errs = append(errs, fmt.Errorf("close_action must be one of %q, %q, %q", CloseAsk, CloseTray, CloseQuit))
	}
	if c.Advanced.UpdateInterval < MinUpdateInterval || c.Advanced.UpdateInterval > MaxUpdateInterval {
		errs = append(errs, fmt.Errorf("update_interval must be between %d and %d ms", MinUpdateInterval, MaxUpdateInterval))
	}
	return errors.Join(errs...)
}

// clamp forces c into valid bounds in place. Only the load path uses it, so a
// hand-broken or older config file on disk still boots with sane values.
func (c *Config) clamp() {
	def := DefaultConfig()

	if c.DiscordAppID == "" {
		c.DiscordAppID = def.DiscordAppID
	}
	if !validTheme(c.Theme) {
		c.Theme = def.Theme
	}
	// Also the upgrade path: a config written before this field existed has it
	// empty and lands on the default rather than failing to load.
	if !validCloseAction(c.Behavior.CloseAction) {
		c.Behavior.CloseAction = def.Behavior.CloseAction
	}
	if c.Advanced.UpdateInterval < MinUpdateInterval || c.Advanced.UpdateInterval > MaxUpdateInterval {
		c.Advanced.UpdateInterval = def.Advanced.UpdateInterval
	}
	if !style.ValidLarge(c.Display.Parts.LargeImage) {
		c.Display.Parts.LargeImage = def.Display.Parts.LargeImage
	}
	if !style.ValidSmall(c.Display.Parts.SmallImage) {
		c.Display.Parts.SmallImage = def.Display.Parts.SmallImage
	}
	if !style.ValidTimer(c.Display.Parts.Timer) {
		c.Display.Parts.Timer = def.Display.Parts.Timer
	}
	// An unreadable privacy level must not show more than the user asked for.
	if !validPrivacy(c.Display.Privacy) {
		c.Display.Privacy = PrivacyPrivate
	}
	if !validRegion(c.Characters.Region) {
		c.Characters.Region = def.Characters.Region
	}
	if c.Presence.Templates == nil {
		c.Presence.Templates = map[string]TemplatePair{}
	}
	// Backfill any context the file is missing so the GUI always has an entry
	// to show and edit; never touch one the user already set.
	for k, v := range blankTemplates() {
		if _, ok := c.Presence.Templates[k]; !ok {
			c.Presence.Templates[k] = v
		}
	}
}
