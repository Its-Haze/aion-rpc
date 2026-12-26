// Package gamelog follows the log Aion 2 writes while it runs. It says when a
// character was picked and which map is loaded, but never who the player is.
package gamelog

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Kind is the part of a log line the app acts on.
type Kind int

const (
	// KindOther is any line the app does not act on. It still carries a time.
	KindOther Kind = iota
	KindTitle
	KindLobby
	KindPick   // logged in from the character list
	KindSwitch // changed character while playing
	KindMap
	KindReconnect
	KindLevel
)

// Event is one parsed line. Value is the map number or the level.
type Event struct {
	At    time.Time
	Kind  Kind
	Value int
}

var (
	lineRe  = regexp.MustCompile(`^\[(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.(\d{1,3}))?([+-]\d{4})\] \[\d+\] (.*)$`)
	mapRe   = regexp.MustCompile(`^Flow\.(\w+)\.LoadComplete\.Map\((\d+)\)$`)
	levelRe = regexp.MustCompile(`^Level\.Level(\d+)$`)
)

// titlePrefixes are the steps before the character list, including a player
// sent back to the title by a logout or a kick.
var titlePrefixes = []string{
	"Flow.PreLogin.", "Flow.PrePatch.", "Flow.MoveToLoginedFromLobby.", "Flow.Kick.",
}

// Parse reads one line. It reports false for anything without a timestamp,
// such as a blank line or a line the game is still writing.
func Parse(line string) (Event, bool) {
	m := lineRe.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return Event{}, false
	}
	at, err := time.Parse("2006-01-02T15:04:05-0700", m[1]+m[3])
	if err != nil {
		return Event{}, false
	}
	// The game writes milliseconds without leading zeros, so .68 is 68 ms.
	ms, _ := strconv.Atoi(m[2])
	ev := Event{At: at.Add(time.Duration(ms) * time.Millisecond)}
	classify(&ev, m[4])
	return ev, true
}

func classify(ev *Event, body string) {
	if m := mapRe.FindStringSubmatch(body); m != nil {
		ev.Kind = KindMap
		switch m[1] {
		case "SelectCharacterInLobby":
			ev.Kind = KindPick
		case "ChangeCharacter":
			ev.Kind = KindSwitch
		}
		ev.Value, _ = strconv.Atoi(m[2])
		return
	}
	if m := levelRe.FindStringSubmatch(body); m != nil {
		ev.Kind = KindLevel
		ev.Value, _ = strconv.Atoi(m[1])
		return
	}
	switch {
	case strings.HasPrefix(body, "Flow.MoveToLobbyFromLogined."), strings.HasPrefix(body, "Flow.GotoLobby."):
		ev.Kind = KindLobby
	case strings.HasPrefix(body, "Flow.Reconnect."):
		ev.Kind = KindReconnect
	default:
		for _, prefix := range titlePrefixes {
			if strings.HasPrefix(body, prefix) {
				ev.Kind = KindTitle
				return
			}
		}
	}
}
