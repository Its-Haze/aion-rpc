package characters

import (
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// Evidence says which character a pick was for. It answers only when the
// files it reads leave no doubt; showing the wrong character is worse.
type Evidence interface {
	Identify(pickedAt time.Time) (key string, ok bool)
}

// The game saves the portrait of the picked character about three seconds
// before it logs the pick, so only a short stretch around that counts.
const (
	portraitBefore = 6 * time.Second
	portraitAfter  = 2 * time.Second
)

var portraitRe = regexp.MustCompile(`^(\d+)_(\d+)_.*\.png$`)

// Portraits reads the names and save times of the portraits the game keeps on
// disk. It never opens them.
type Portraits struct{ Dir string }

// DefaultPortraitDir is where the Steam version of the game keeps portraits.
func DefaultPortraitDir() string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return ""
	}
	return filepath.Join(local, "AION2", "Saved_Steam", "PersistentDownloadDir", "ProfileImages")
}

// Identify returns the one character whose portrait was saved around the
// pick. Two different ones mean the player was browsing, which proves nothing.
func (p Portraits) Identify(pickedAt time.Time) (string, bool) {
	entries, err := os.ReadDir(p.Dir)
	if err != nil {
		return "", false
	}
	found := ""
	for _, e := range entries {
		m := portraitRe.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if d := info.ModTime().Sub(pickedAt); d < -portraitBefore || d > portraitAfter {
			continue
		}
		key := m[1] + ":" + m[2]
		if found != "" && found != key {
			return "", false
		}
		found = key
	}
	return found, found != ""
}
