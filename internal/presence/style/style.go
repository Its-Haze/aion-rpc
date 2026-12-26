// Package style holds the choices each part of a presence can take, and the
// combination a new install starts with.
package style

// What the large image shows. Each falls back towards the key art when the
// app does not have what it needs.
const (
	LargePortrait = "portrait"
	LargeClass    = "class"
	LargeZone     = "zone"
	LargeKeyArt   = "key-art"
	LargeLogo     = "logo"
)

// What the small image shows.
const (
	SmallClass = "class"
	SmallPlace = "place"
	SmallLogo  = "logo"
	SmallNone  = "none"
)

// What the elapsed timer counts from.
const (
	TimerPlace   = "place"
	TimerSession = "session"
	TimerNone    = "none"
)

// Parts is the five choices that make up a presence. Details and State are
// templates; an empty one leaves its line out.
type Parts struct {
	LargeImage string `json:"large_image"`
	SmallImage string `json:"small_image"`
	Details    string `json:"details"`
	State      string `json:"state"`
	Timer      string `json:"timer"`
}

// Default is what a new install shows.
func Default() Parts {
	return Parts{
		LargeImage: LargePortrait,
		SmallImage: SmallClass,
		Details:    "{name} · Lv {level} {class}",
		State:      "{activity} · {zone}",
		Timer:      TimerPlace,
	}
}

// ValidLarge reports whether v is a large-image choice.
func ValidLarge(v string) bool {
	return v == LargePortrait || v == LargeClass || v == LargeZone || v == LargeKeyArt || v == LargeLogo
}

// ValidSmall reports whether v is a small-image choice.
func ValidSmall(v string) bool {
	return v == SmallClass || v == SmallPlace || v == SmallLogo || v == SmallNone
}

// ValidTimer reports whether v is a timer choice.
func ValidTimer(v string) bool {
	return v == TimerPlace || v == TimerSession || v == TimerNone
}
