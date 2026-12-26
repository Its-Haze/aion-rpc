package discord

import (
	"github.com/its-haze/aion-rpc/internal/world"
)

// assetBase is where presence art is hotlinked from. Discord fetches it, so a
// file here cannot be renamed or removed while any release still points at it.
const assetBase = "https://github.com/Its-Haze/aion-rpc/blob/main/assets/"

func assetURL(file string) string { return assetBase + file + "?raw=true" }

// LogoURL is the app's own icon.
func LogoURL() string { return assetURL("logo.png") }

// SamplePortraitURL stands in for a portrait until the user adds a character.
func SamplePortraitURL() string { return assetURL("sample-portrait.jpg") }

// KeyArtURL is the general Aion 2 picture, used when nothing closer applies.
func KeyArtURL() string { return assetURL("key-art.jpg") }

// classFiles maps the class names the character site uses to their icons.
var classFiles = map[string]string{
	"Gladiator":    "class-gladiator.png",
	"Templar":      "class-templar.png",
	"Ranger":       "class-ranger.png",
	"Assassin":     "class-assassin.png",
	"Spiritmaster": "class-spiritmaster.png",
	"Elementalist": "class-spiritmaster.png",
	"Sorcerer":     "class-sorcerer.png",
	"Cleric":       "class-cleric.png",
	"Chanter":      "class-chanter.png",
	"Brawler":      "class-brawler.png",
	"Fighter":      "class-brawler.png",
}

// classURL is the icon for a class, or empty for one added after this build.
func classURL(class string) string {
	if file, ok := classFiles[class]; ok {
		return assetURL(file)
	}
	return ""
}

// placeURL is the picture of a place: its own if there is one, otherwise the
// one for that kind of place.
func placeURL(p world.Place) string {
	if p.Art != "" {
		return assetURL(p.Art)
	}
	return assetURL("zone-" + artFor(p.Kind) + ".jpg")
}

func artFor(kind world.Kind) string {
	switch kind {
	case world.KindSolo, world.KindDungeon:
		return "dungeon"
	case world.KindRaid, world.KindAbyss, world.KindArena:
		return string(kind)
	}
	return "world"
}
