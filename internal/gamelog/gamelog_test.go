package gamelog

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/its-haze/aion-rpc/pkg/types"
)

func at(t *testing.T, clock string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339Nano, "2026-12-20T"+clock+"+01:00")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestParse(t *testing.T) {
	for name, tt := range map[string]struct {
		line  string
		kind  Kind
		value int
	}{
		"map":       {"Flow.Teleport.LoadComplete.Map(600123)", KindMap, 600123},
		"lobby":     {"Flow.GotoLobby.Logined", KindLobby, 0},
		"pick":      {"Flow.SelectCharacterInLobby.LoadComplete.Map(1110)", KindPick, 1110},
		"switch":    {"Flow.ChangeCharacter.LoadComplete.Map(1110)", KindSwitch, 1110},
		"reconnect": {"Flow.Reconnect.Ingame", KindReconnect, 0},
		"title":     {"Flow.PrePatch.Title", KindTitle, 0},
		"kick":      {"Flow.Kick.None", KindTitle, 0},
		"level":     {"Level.Level45", KindLevel, 45},
		"other":     {"HUD.Post.Open", KindOther, 0},
	} {
		t.Run(name, func(t *testing.T) {
			ev, ok := Parse("[2026-12-20T15:00:32.68+0100] [0] " + tt.line + "\r")
			if !ok || ev.Kind != tt.kind || ev.Value != tt.value {
				t.Fatalf("Parse = %+v, %v", ev, ok)
			}
			if want := at(t, "15:00:32.068"); !ev.At.Equal(want) {
				t.Errorf("At = %v, want %v", ev.At, want)
			}
		})
	}
	for _, line := range []string{"", "garbage", "[2026-12-20T15:00:32", "NCCR Send Failed"} {
		if _, ok := Parse(line); ok {
			t.Errorf("Parse(%q) reported an event", line)
		}
	}
}

// replay runs the sample session up to and including the line at clock.
func replay(t *testing.T, until string) Session {
	t.Helper()
	dir := t.TempDir()
	raw, err := os.ReadFile("testdata/session.breadcrumb.log")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.breadcrumb.log"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	events, _, err := NewFollower(dir).Poll()
	if err != nil {
		t.Fatal(err)
	}
	var s Session
	for _, ev := range events {
		if ev.At.After(at(t, until)) {
			break
		}
		s.Apply(ev)
	}
	return s
}

func TestSession_FollowsTheGame(t *testing.T) {
	s := replay(t, "14:15:10")
	if s.Phase != types.PhaseStarting || s.Picks != 0 {
		t.Fatalf("before the lobby: %+v", s)
	}

	s = replay(t, "14:15:20")
	if s.Phase != types.PhaseCharacterSelect || !s.PlaceAt.Equal(at(t, "14:15:13.379")) {
		t.Fatalf("in the lobby: %+v", s)
	}

	s = replay(t, "14:16:00")
	if s.Phase != types.PhaseInGame || s.MapID != 1110 || s.Picks != 1 || !s.PickedAt.Equal(at(t, "14:15:25.705")) {
		t.Fatalf("after picking: %+v", s)
	}
	if !s.StartedAt.Equal(at(t, "14:14:30.978")) {
		t.Errorf("StartedAt = %v", s.StartedAt)
	}
}

func TestSession_ADungeonKeepsItsTimerThroughLoadingScreens(t *testing.T) {
	s := replay(t, "14:30:00")
	if s.MapID != 600123 || !s.PlaceAt.Equal(at(t, "14:18:02.289")) {
		t.Fatalf("inside the dungeon: %+v", s)
	}
	if s.Level != 45 {
		t.Errorf("Level = %d, want 45", s.Level)
	}
}

func TestSession_AReconnectIsNotANewPick(t *testing.T) {
	s := replay(t, "14:31:10")
	if s.Picks != 1 || s.Level != 45 || !s.PlaceAt.Equal(at(t, "14:18:02.289")) {
		t.Fatalf("after a reconnect: %+v", s)
	}
}

func TestSession_ASwitchIsANewPick(t *testing.T) {
	s := replay(t, "14:41:00")
	if s.Picks != 2 || s.Level != 0 || s.MapID != 1110 || !s.PlaceAt.Equal(at(t, "14:40:00")) {
		t.Fatalf("after switching: %+v", s)
	}
}

func appendTo(t *testing.T, path, text string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func TestFollower_ReadsOnlyWhatIsNewAndWaitsForWholeLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.breadcrumb.log")
	f := NewFollower(dir)

	if _, _, err := f.Poll(); !errors.Is(err, ErrNoLog) {
		t.Fatalf("Poll with no log = %v, want ErrNoLog", err)
	}

	appendTo(t, path, "[2026-12-20T14:00:00.1+0100] [0] Flow.PrePatch.Title\n[2026-12-20T14:00:01.1+0100] [0] Flow.Goto")
	events, restarted, err := f.Poll()
	if err != nil || !restarted || len(events) != 1 {
		t.Fatalf("first Poll = %v, %v, %v", events, restarted, err)
	}

	appendTo(t, path, "Lobby.Lobby\n")
	events, restarted, err = f.Poll()
	if err != nil || restarted || len(events) != 1 || events[0].Kind != KindLobby {
		t.Fatalf("second Poll = %v, %v, %v", events, restarted, err)
	}

	if events, _, _ = f.Poll(); len(events) != 0 {
		t.Fatalf("a quiet log returned %v", events)
	}
}

// The folder keeps every earlier session, and the new game takes a moment to
// create its own file. Yesterday's dungeon must not show up in between.
func TestFollower_IgnoresTheLastSessionWhileTheNewOneStarts(t *testing.T) {
	dir := t.TempDir()
	appendTo(t, filepath.Join(dir, "old.breadcrumb.log"), "[2026-12-20T14:00:00.1+0100] [0] Flow.Teleport.LoadComplete.Map(1110)\n")

	f := NewFollower(dir)
	f.Begin(time.Now().Add(startSlack + time.Hour))
	if _, _, err := f.Poll(); !errors.Is(err, ErrNoLog) {
		t.Fatalf("Poll = %v, want ErrNoLog", err)
	}

	// The same file counts when the game was already running at app start.
	f.Begin(time.Time{})
	if events, _, err := f.Poll(); err != nil || len(events) != 1 {
		t.Fatalf("Poll = %v, %v", events, err)
	}
}

func TestFollower_OnlyOpensBreadcrumbLogs(t *testing.T) {
	dir := t.TempDir()
	appendTo(t, filepath.Join(dir, "a.extra.json"), "{}")
	if _, _, err := NewFollower(dir).Poll(); !errors.Is(err, ErrNoLog) {
		t.Fatalf("Poll = %v, want ErrNoLog", err)
	}
}

func TestSession_TellsALoginFromASwitch(t *testing.T) {
	at := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	var s Session
	s.Apply(Event{At: at, Kind: KindPick, Value: 1110})
	if s.Picks != 1 || s.Switched {
		t.Fatalf("after a login: %+v", s)
	}
	s.Apply(Event{At: at.Add(time.Minute), Kind: KindSwitch, Value: 1110})
	if s.Picks != 2 || !s.Switched || !s.PickedAt.Equal(at.Add(time.Minute)) {
		t.Fatalf("after a switch: %+v", s)
	}
}
