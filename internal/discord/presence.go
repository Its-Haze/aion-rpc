package discord

import (
	"strconv"
	"strings"
	"time"

	"github.com/its-haze/aion-rpc/internal/config"
	"github.com/its-haze/aion-rpc/internal/presence/style"
	"github.com/its-haze/aion-rpc/internal/presence/template"
	"github.com/its-haze/aion-rpc/internal/state"
	"github.com/its-haze/aion-rpc/internal/world"
	"github.com/its-haze/aion-rpc/pkg/constants"
	"github.com/its-haze/aion-rpc/pkg/types"
)

const (
	gameName = "Aion 2"
	// Discord takes 2 to 128 characters. One is kept free for the invisible
	// character the Updater adds to a resend.
	minText = 2
	maxText = 127
)

// view is everything the presence may use. Whatever the privacy level hides
// is already gone from it, so no part or template can bring it back.
type view struct {
	character types.Profile
	place     world.Place
	ctx       types.PresenceContext
	activity  string
	inGame    bool
	placeAt   time.Time
	startedAt time.Time
}

// look builds the view and applies the privacy level to it.
func look(st *state.State, privacy string) view {
	v := view{
		character: st.Character,
		place:     st.Place(),
		ctx:       st.PhaseContext(),
		activity:  st.Activity(),
		inGame:    st.Phase == types.PhaseInGame,
		placeAt:   st.PlaceAt,
		startedAt: st.StartedAt,
	}
	switch privacy {
	case config.PrivacyOpen:
	case config.PrivacyDiscreet:
		v.character = types.Profile{
			Class:   v.character.Class,
			Level:   v.character.Level,
			Faction: v.character.Faction,
		}
	default:
		// Private, and anything unreadable.
		v.character = types.Profile{}
		v.place = world.Place{Kind: v.place.Kind}
	}
	return v
}

// MapStateToPresence renders the state through the user's settings.
func MapStateToPresence(st *state.State, cfg *config.Config) *RPCData {
	if st == nil || cfg == nil {
		return &RPCData{}
	}
	v := look(st, cfg.Display.Privacy)
	parts := cfg.Display.Parts

	rpc := &RPCData{}
	rpc.Details, rpc.State = v.lines(parts, cfg.Presence.Templates[string(v.ctx)])
	rpc.LargeImage, rpc.LargeText = v.large(parts.LargeImage)
	rpc.SmallImage, rpc.SmallText = v.small(parts.SmallImage)
	if rpc.SmallImage == rpc.LargeImage {
		rpc.SmallImage, rpc.SmallText = v.placeIcon()
	}
	if rpc.SmallImage == rpc.LargeImage {
		rpc.SmallImage, rpc.SmallText = "", ""
	}
	rpc.Start = v.start(parts.Timer)
	return rpc
}

// ShouldClearPresence reports whether the settings hide this state entirely.
func ShouldClearPresence(st *state.State, cfg *config.Config) bool {
	return !cfg.Presence.ShowCharacterSelect && st.PhaseContext() == types.ContextCharacterSelect
}

// tokens are the values the templates can use. A missing one is left empty.
func (v view) tokens() map[string]string {
	c := v.character
	return map[string]string{
		"zone":     v.place.Name,
		"activity": v.activity,
		"name":     c.Name,
		"class":    c.Class,
		"level":    number(c.Level),
		"cp":       grouped(c.CombatPower),
		"ilvl":     number(c.ItemLevel),
		"server":   c.Server,
		"legion":   c.Legion,
		"title":    c.Title,
		"faction":  c.Faction,
	}
}

// lines renders both text lines. Either can come out empty, and then the
// other moves up, so the card never has a gap or no text at all.
func (v view) lines(parts style.Parts, override config.TemplatePair) (details, stateLine string) {
	detailsTmpl, stateTmpl := parts.Details, parts.State
	if override.Details != "" {
		detailsTmpl = override.Details
	}
	if override.State != "" {
		stateTmpl = override.State
	}

	details = renderLine(detailsTmpl, v.tokens())
	stateLine = renderLine(stateTmpl, v.tokens())
	if details == "" {
		details, stateLine = stateLine, ""
	}
	if details == "" {
		details = v.activity
	}
	if details == stateLine {
		stateLine = ""
	}
	return details, stateLine
}

// labels are written around a number, and read as a mistake without it.
var labels = map[string]string{"Lv {level}": "level", "{cp} CP": "cp"}

// renderLine renders one template and fits it to what Discord accepts.
func renderLine(tmpl string, data map[string]string) string {
	for label, token := range labels {
		if data[token] == "" {
			tmpl = strings.ReplaceAll(tmpl, label, "{"+token+"}")
		}
	}
	line, _ := template.Render(tmpl, data)
	runes := []rune(strings.TrimSpace(line))
	if len(runes) < minText {
		return ""
	}
	if len(runes) > maxText {
		return strings.TrimSpace(string(runes[:maxText-3])) + "..."
	}
	return string(runes)
}

// large picks the big picture, falling back from the character to their class
// to the key art.
func (v view) large(choice string) (image, text string) {
	c := v.character
	switch choice {
	case style.LargePortrait:
		if c.Portrait != "" {
			return c.Portrait, renderLine("{name} · Lv {level} {class}", v.tokens())
		}
		return v.large(style.LargeClass)
	case style.LargeClass:
		if url := classURL(c.Class); url != "" {
			return url, c.Class
		}
	case style.LargeZone:
		if v.inGame {
			text := v.place.Name
			if text == "" {
				text = v.activity
			}
			return placeURL(v.place), text
		}
	case style.LargeLogo:
		return LogoURL(), constants.SmallText
	}
	return KeyArtURL(), gameName
}

// small picks the corner icon. A class the app does not know, or is not
// allowed to show, becomes a picture of the place.
func (v view) small(choice string) (image, text string) {
	switch choice {
	case style.SmallNone:
		return "", ""
	case style.SmallLogo:
		return LogoURL(), constants.SmallText
	case style.SmallClass:
		if url := classURL(v.character.Class); url != "" {
			return url, v.character.Class
		}
	}
	return v.placeIcon()
}

// placeIcon carries the credit line, as the plain icon does in the other
// apps of the suite.
func (v view) placeIcon() (image, text string) {
	if !v.inGame {
		return LogoURL(), constants.SmallText
	}
	return placeURL(v.place), constants.SmallText
}

func (v view) start(timer string) int64 {
	at := v.placeAt
	switch timer {
	case style.TimerNone:
		return 0
	case style.TimerSession:
		at = v.startedAt
	}
	if at.IsZero() {
		return 0
	}
	return at.Unix()
}

func number(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// grouped writes 78621 as 78,621, the way the game shows combat power.
func grouped(n int) string {
	s := number(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
