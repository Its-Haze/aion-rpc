package discord

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/its-haze/aion-rpc/internal/config"
	"github.com/its-haze/aion-rpc/internal/presence/style"
	"github.com/its-haze/aion-rpc/internal/presence/template"
	"github.com/its-haze/aion-rpc/internal/state"
	"github.com/its-haze/aion-rpc/internal/world"
	"github.com/its-haze/aion-rpc/pkg/constants"
	"github.com/its-haze/aion-rpc/pkg/types"
)

var sampleProfile = types.Profile{
	Name: "Samplename", Server: "Sampleserver", Class: "Cleric", Faction: types.FactionAsmodian,
	Level: 45, CombatPower: 78621, ItemLevel: 1557, Legion: "Samplelegion", Title: "Sampletitle",
	Portrait: "https://profileimg.example/portrait?charKey=1",
}

func inMap(id int) *state.State {
	return &state.State{
		Phase: types.PhaseInGame, MapID: id, Character: sampleProfile,
		StartedAt: time.Unix(1000, 0), PlaceAt: time.Unix(2000, 0),
	}
}

// combos are combinations people are likely to pick, next to the default.
var combos = map[string]style.Parts{
	"default": style.Default(),
	"place first": {
		LargeImage: style.LargeZone, SmallImage: style.SmallClass, Timer: style.TimerPlace,
		Details: "{zone}", State: "{activity}",
	},
	"game only": {
		LargeImage: style.LargeKeyArt, SmallImage: style.SmallNone, Timer: style.TimerSession,
		Details: "{activity}",
	},
}

func showing(parts style.Parts) *config.Config {
	cfg := config.DefaultConfig()
	cfg.Display.Parts = parts
	return cfg
}

func TestCombinations(t *testing.T) {
	for name, want := range map[string]RPCData{
		"default": {
			LargeImage: sampleProfile.Portrait, LargeText: "Samplename · Lv 45 Cleric",
			SmallImage: classURL("Cleric"), SmallText: "Cleric",
			Details: "Samplename · Lv 45 Cleric", State: "In a dungeon · Cradle of Nihility", Start: 2000,
		},
		"place first": {
			LargeImage: assetURL("place-cradle-of-nihility.jpg"), LargeText: "Cradle of Nihility",
			SmallImage: classURL("Cleric"), SmallText: "Cleric",
			Details: "Cradle of Nihility", State: "In a dungeon", Start: 2000,
		},
		"game only": {
			LargeImage: KeyArtURL(), LargeText: "Aion 2",
			Details: "In a dungeon", Start: 1000,
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := MapStateToPresence(inMap(600123), showing(combos[name])); *got != want {
				t.Errorf("got  %+v\nwant %+v", *got, want)
			}
		})
	}
}

// loudest asks for every value the app has, in both lines and every picture.
func loudest(privacy string) *config.Config {
	cfg := config.DefaultConfig()
	cfg.Display.Privacy = privacy
	cfg.Display.Parts.Details = "{" + strings.Join(template.Tokens()[:6], "} {") + "}"
	cfg.Display.Parts.State = "{" + strings.Join(template.Tokens()[6:], "} {") + "}"
	return cfg
}

// Whatever a level hides must be missing from the whole payload, whichever
// pictures are picked and however the text is written.
func TestPrivacy_HiddenValuesNeverReachDiscord(t *testing.T) {
	discreet := []string{"Samplename", "Sampleserver", "Samplelegion", "Sampletitle", "78,621", "1557", "profileimg"}
	private := append([]string{"Cleric", "cleric", "45", "Asmodian", "asmodian", "Cradle of Nihility"}, discreet...)

	for level, hidden := range map[string][]string{
		config.PrivacyDiscreet: discreet,
		config.PrivacyPrivate:  private,
		"unreadable":           private,
	} {
		for _, large := range []string{style.LargePortrait, style.LargeClass, style.LargeZone, style.LargeKeyArt, style.LargeLogo} {
			for _, small := range []string{style.SmallClass, style.SmallPlace, style.SmallLogo, style.SmallNone} {
				cfg := loudest(level)
				cfg.Display.Parts.LargeImage, cfg.Display.Parts.SmallImage = large, small
				blob, _ := json.Marshal(MapStateToPresence(inMap(600123), cfg))
				for _, value := range hidden {
					if strings.Contains(string(blob), value) {
						t.Errorf("%s with %s/%s leaked %q: %s", level, large, small, value, blob)
					}
				}
			}
		}
	}
}

func TestPrivacy_OpenShowsEverything(t *testing.T) {
	got := MapStateToPresence(inMap(600123), loudest(config.PrivacyOpen))
	text := got.Details + " " + got.State
	for _, value := range []string{"Samplename", "Sampleserver", "Samplelegion", "Sampletitle", "78,621", "1557", "Cleric", "Cradle of Nihility"} {
		if !strings.Contains(text, value) {
			t.Errorf("open privacy dropped %q from %q", value, text)
		}
	}
}

func TestPrivacy_PrivateStillReadsAsSomething(t *testing.T) {
	for name, parts := range combos {
		cfg := showing(parts)
		cfg.Display.Privacy = config.PrivacyPrivate
		got := MapStateToPresence(inMap(600123), cfg)
		if got.Details == "" || got.LargeImage == "" {
			t.Errorf("%s renders an empty card when private: %+v", name, got)
		}
		if strings.Contains(got.Details+got.State, "Lv") || strings.Contains(got.Details+got.State, "CP") {
			t.Errorf("%s leaves a label without its number: %+v", name, got)
		}
	}
}

func TestOwnCombinations(t *testing.T) {
	for name, tc := range map[string]struct {
		parts style.Parts
		want  RPCData
	}{
		"class and place": {
			style.Parts{
				LargeImage: style.LargeClass, SmallImage: style.SmallPlace, Timer: style.TimerSession,
				Details: "{class} · {cp} CP", State: "{zone}",
			},
			RPCData{
				LargeImage: classURL("Cleric"), LargeText: "Cleric",
				SmallImage: assetURL("place-cradle-of-nihility.jpg"), SmallText: constants.SmallText,
				Details: "Cleric · 78,621 CP", State: "Cradle of Nihility", Start: 1000,
			},
		},
		"legion": {
			style.Parts{
				LargeImage: style.LargeZone, SmallImage: style.SmallClass, Timer: style.TimerPlace,
				Details: "{zone}", State: "{legion} · {server}",
			},
			RPCData{
				LargeImage: assetURL("place-cradle-of-nihility.jpg"), LargeText: "Cradle of Nihility",
				SmallImage: classURL("Cleric"), SmallText: "Cleric",
				Details: "Cradle of Nihility", State: "Samplelegion · Sampleserver", Start: 2000,
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := MapStateToPresence(inMap(600123), showing(tc.parts)); *got != tc.want {
				t.Errorf("got  %+v\nwant %+v", *got, tc.want)
			}
		})
	}
}

func TestUnknownCharacterKeepsPlaceAndActivity(t *testing.T) {
	st := inMap(1110)
	st.Character = types.Profile{}
	got := MapStateToPresence(st, config.DefaultConfig())
	if got.Details != "Exploring the world · Altgard" || got.State != "" || got.LargeImage != KeyArtURL() || got.Start != 2000 {
		t.Errorf("got %+v", got)
	}
}

func TestUnknownMapNeverShowsItsNumber(t *testing.T) {
	got := MapStateToPresence(inMap(910034), showing(combos["place first"]))
	blob, _ := json.Marshal(got)
	if strings.Contains(string(blob), "910034") {
		t.Errorf("the raw map number leaked: %s", blob)
	}
	if got.Details != "Out adventuring" || got.State != "" {
		t.Errorf("got %q / %q", got.Details, got.State)
	}
}

func TestCharacterSelect(t *testing.T) {
	st := &state.State{Phase: types.PhaseCharacterSelect, PlaceAt: time.Unix(2000, 0), StartedAt: time.Unix(1000, 0)}
	got := MapStateToPresence(st, config.DefaultConfig())
	if got.Details != "Choosing a character" || got.State != "" || got.LargeImage != KeyArtURL() || got.SmallImage != LogoURL() {
		t.Errorf("got %+v", got)
	}

	cfg := config.DefaultConfig()
	if ShouldClearPresence(st, cfg) {
		t.Error("hidden by default")
	}
	cfg.Presence.ShowCharacterSelect = false
	if !ShouldClearPresence(st, cfg) || ShouldClearPresence(inMap(1110), cfg) {
		t.Error("the setting must hide character select and nothing else")
	}
}

func TestSituationTextReplacesTheChosenLines(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Presence.Templates["dungeon"] = config.TemplatePair{Details: "Running {zone}"}

	got := MapStateToPresence(inMap(600123), cfg)
	if got.Details != "Running Cradle of Nihility" || got.State != "In a dungeon · Cradle of Nihility" {
		t.Errorf("in a dungeon: %q / %q", got.Details, got.State)
	}
	if got = MapStateToPresence(inMap(1110), cfg); got.Details != "Samplename · Lv 45 Cleric" {
		t.Errorf("the open world followed the dungeon text: %q", got.Details)
	}
}

func TestSameImageTwiceBecomesTheActivityIcon(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Display.Parts.LargeImage, cfg.Display.Parts.SmallImage = style.LargeClass, style.SmallClass
	if got := MapStateToPresence(inMap(600123), cfg); got.SmallImage != placeURL(world.Lookup(600123)) {
		t.Errorf("small image = %q", got.SmallImage)
	}
}

func TestTimer(t *testing.T) {
	for choice, want := range map[string]int64{style.TimerPlace: 2000, style.TimerSession: 1000, style.TimerNone: 0} {
		cfg := config.DefaultConfig()
		cfg.Display.Parts.Timer = choice
		if got := MapStateToPresence(inMap(1110), cfg).Start; got != want {
			t.Errorf("%s: Start = %d, want %d", choice, got, want)
		}
	}
}

func TestTextFitsDiscord(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Display.Parts.Details, cfg.Display.Parts.State = strings.Repeat("é", 300), "x"
	got := MapStateToPresence(inMap(1110), cfg)
	if n := len([]rune(got.Details)); n > maxText {
		t.Errorf("details is %d characters", n)
	}
	if got.State != "" {
		t.Errorf("a one-letter line must be dropped, got %q", got.State)
	}
}

// The picture of a dungeon names it as surely as its title does.
func TestPrivate_HidesThePlacesOwnPicture(t *testing.T) {
	cfg := showing(combos["place first"])
	if got := MapStateToPresence(inMap(600123), cfg); got.LargeImage != assetURL("place-cradle-of-nihility.jpg") {
		t.Fatalf("large image = %q", got.LargeImage)
	}
	cfg.Display.Privacy = config.PrivacyPrivate
	got := MapStateToPresence(inMap(600123), cfg)
	if got.LargeImage != assetURL("zone-dungeon.jpg") {
		t.Errorf("large image = %q", got.LargeImage)
	}
	if got.SmallImage != "" {
		t.Errorf("small image repeats the large one: %q", got.SmallImage)
	}
}
