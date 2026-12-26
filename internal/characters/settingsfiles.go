package characters

import (
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

// The game reads the picked character's settings file three to seven seconds
// before it logs the pick. The rest is room for a slower disk.
const (
	readBefore = 20 * time.Second
	readAfter  = 2 * time.Second
	// Files read closer together than this were read by something that goes
	// through all of them, such as a backup or a virus scan.
	readApart = time.Second
)

var settingsRe = regexp.MustCompile(`^CharacterDeviceSetting_(\d+)\.json$`)

// SettingsFiles looks at when the settings files Steam keeps for each
// character were last read. It never opens them.
type SettingsFiles struct {
	Pattern  string // matches the files of every Steam user on this PC
	LastRead func(path string) (time.Time, bool)
}

// DefaultSettingsFiles is where Steam keeps the files for Aion 2.
func DefaultSettingsFiles() SettingsFiles {
	f := SettingsFiles{LastRead: lastRead}
	if dir := steamDir(); dir != "" {
		f.Pattern = filepath.Join(dir, "userdata", "*", "3393110", "remote", "CharacterDeviceSetting_*.json")
	}
	return f
}

// Identify returns the character whose file was read last before the pick.
func (f SettingsFiles) Identify(pickedAt time.Time) (string, bool) {
	paths, err := filepath.Glob(f.Pattern)
	if err != nil {
		return "", false
	}
	var found string
	var foundAt, otherAt time.Time
	for _, path := range paths {
		m := settingsRe.FindStringSubmatch(filepath.Base(path))
		if m == nil {
			continue
		}
		at, ok := f.LastRead(path)
		if d := at.Sub(pickedAt); !ok || d < -readBefore || d > readAfter {
			continue
		}
		switch {
		case m[1] == found:
			if at.After(foundAt) {
				foundAt = at
			}
		case at.After(foundAt):
			found, foundAt, otherAt = m[1], at, foundAt
		case at.After(otherAt):
			otherAt = at
		}
	}
	if found == "" || foundAt.Sub(otherAt) < readApart {
		return "", false
	}
	return keyFromID(found)
}

// keyFromID builds a key from a character number alone. Its top 16 bits are
// the server the character was made on, which may not be where it is now.
func keyFromID(id string) (string, bool) {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil || n>>48 == 0 {
		return "", false
	}
	return strconv.FormatUint(n>>48, 10) + ":" + id, true
}
