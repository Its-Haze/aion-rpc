package characters

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/its-haze/aion-rpc/internal/aionapi"
	"github.com/its-haze/aion-rpc/internal/config"
	"github.com/its-haze/aion-rpc/internal/state"
	"github.com/its-haze/aion-rpc/pkg/types"
)

type fakeEvidence struct {
	key string
}

func (f *fakeEvidence) Identify(time.Time) (string, bool) { return f.key, f.key != "" }

type fakeAPI struct {
	profiles map[string]types.Profile // by character id
	onServer int                      // 0 means every server has them
	err      error
	calls    int
}

func (f *fakeAPI) Search(context.Context, string, string) ([]aionapi.Match, error) {
	f.calls++
	return nil, f.err
}
func (f *fakeAPI) Profile(_ context.Context, _ string, server int, id string) (types.Profile, error) {
	f.calls++
	if f.err != nil {
		return types.Profile{}, f.err
	}
	p, ok := f.profiles[id]
	if !ok || (f.onServer != 0 && f.onServer != server) {
		return types.Profile{}, errors.New("no such character")
	}
	return p, nil
}

type rig struct {
	*Service
	api       *fakeAPI
	portraits *fakeEvidence
	state     *state.Manager
	config    *config.Store
	now       time.Time
	log       bytes.Buffer
	path      string
}

func newRig(t *testing.T, added ...string) *rig {
	t.Helper()
	t.Setenv("APPDATA", t.TempDir())
	r := &rig{
		api:       &fakeAPI{profiles: map[string]types.Profile{}},
		portraits: &fakeEvidence{},
		config:    config.NewStore(config.DefaultConfig()),
		now:       time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC),
		path:      filepath.Join(t.TempDir(), FileName),
	}
	r.state = state.NewManager(zerolog.Nop())
	r.Service = r.open()
	for _, name := range added {
		r.api.profiles["id-"+name] = types.Profile{Name: name, Class: "Cleric", Level: 40}
		if err := r.Add(t.Context(), match(name)); err != nil {
			t.Fatal(err)
		}
	}
	r.api.calls = 0
	return r
}

func (r *rig) open() *Service {
	return New(Options{
		Path: r.path, API: r.api, Evidence: []Evidence{r.portraits},
		Config: r.config, State: r.state, Logger: zerolog.New(&r.log),
		Now: func() time.Time { return r.now },
	})
}

func match(name string) aionapi.Match {
	return aionapi.Match{Key: "1:" + name, CharacterID: "id-" + name, Region: "eu", ServerID: 1, Name: name}
}

func (r *rig) shown() string { return r.state.Get().Character.Name }

func TestPick_ShowsTheCharacterTheFilesPointAt(t *testing.T) {
	r := newRig(t, "Ayla", "Bren")
	r.portraits.key = "1:Bren"
	r.Picked(r.now, true)
	if r.shown() != "Bren" || r.Snapshot().Asking {
		t.Fatalf("shown %q, snapshot %+v", r.shown(), r.Snapshot())
	}
}

func TestSwitch_DropsTheOldCharacterBeforeKnowingTheNewOne(t *testing.T) {
	r := newRig(t, "Ayla", "Bren")
	r.portraits.key = "1:Bren"
	r.Picked(r.now, true)
	r.portraits.key = ""
	r.now = r.now.Add(time.Minute)
	r.Picked(r.now, true)
	if r.shown() != "" {
		t.Fatalf("still showing %q after a switch", r.shown())
	}
}

func TestPick_NeverGuessesAndAsksAfterAWait(t *testing.T) {
	r := newRig(t, "Ayla")
	r.Picked(r.now, true)
	if r.Snapshot().Asking {
		t.Error("asked before the files had time to show up")
	}
	r.now = r.now.Add(askAfter)
	told := 0
	r.OnChange(func() { told++ })
	r.Tick(t.Context())
	if !r.Snapshot().Asking || told == 0 {
		t.Fatal("did not ask after the wait")
	}
	if r.shown() != "" {
		t.Fatalf("guessed %q with no proof", r.shown())
	}

	if err := r.Choose("1:Ayla"); err != nil {
		t.Fatal(err)
	}
	if r.shown() != "Ayla" || r.Snapshot().Asking {
		t.Fatalf("after choosing: shown %q", r.shown())
	}
}

func TestPick_AnswerOutlivesARestartButNotTheNextPick(t *testing.T) {
	r := newRig(t, "Ayla", "Bren")
	picked := r.now
	r.Picked(picked, true)
	if err := r.Choose("1:Bren"); err != nil {
		t.Fatal(err)
	}
	r.state = state.NewManager(zerolog.Nop())
	r.Service = r.open()
	r.Picked(picked, true)
	if r.shown() != "Bren" {
		t.Fatalf("shown %q after a restart", r.shown())
	}
	r.Picked(picked.Add(time.Hour), true)
	if r.shown() != "" {
		t.Errorf("a new pick got the old answer: %q", r.shown())
	}
}

func TestPick_AnUnknownCharacterIsNotMistakenForAKnownOne(t *testing.T) {
	r := newRig(t, "Ayla")
	r.portraits.key = "1:Newcomer"
	r.Picked(r.now, true)
	if s := r.Snapshot(); r.shown() != "" || !s.Asking || !s.Stranger {
		t.Fatalf("shown %q, snapshot %+v", r.shown(), s)
	}
	r.api.profiles["id-Newcomer"] = types.Profile{Name: "Newcomer"}
	if err := r.Add(t.Context(), match("Newcomer")); err != nil {
		t.Fatal(err)
	}
	if r.shown() != "Newcomer" {
		t.Fatal("adding the character being played should show it at once")
	}
}

func TestTheFilesNeverOverruleTheUser(t *testing.T) {
	r := newRig(t, "Ayla", "Bren")
	r.Picked(r.now, true)
	_ = r.Choose("1:Ayla")
	r.portraits.key = "1:Bren"
	r.Tick(t.Context())
	if r.shown() != "Ayla" {
		t.Fatalf("the files overruled the user: %q", r.shown())
	}
}

func TestLeft_ClearsTheCharacter(t *testing.T) {
	r := newRig(t, "Ayla")
	r.portraits.key = "1:Ayla"
	r.Picked(r.now, true)
	r.Left()
	if r.shown() != "" || r.Snapshot().Current != "" {
		t.Fatal("the character stayed after leaving")
	}
	if err := r.Choose("1:Ayla"); err == nil {
		t.Error("chose a character with none in the game")
	}
}

func TestRefresh_AtMostEveryHalfHourAndKeepsTheLastGoodProfile(t *testing.T) {
	r := newRig(t, "Ayla")
	r.portraits.key = "1:Ayla"
	r.Picked(r.now, true)
	r.Tick(t.Context())
	if r.api.calls != 0 {
		t.Fatal("refreshed a profile that was just fetched")
	}

	r.now = r.now.Add(refreshEvery)
	r.api.err = errors.New("down")
	r.Tick(t.Context())
	r.Tick(t.Context())
	if r.api.calls != 1 {
		t.Fatalf("%d calls while the site is down, want 1", r.api.calls)
	}
	if r.shown() != "Ayla" {
		t.Fatal("a failed refresh dropped the profile")
	}

	r.now = r.now.Add(refreshEvery)
	r.api.err = nil
	r.api.profiles["id-Ayla"] = types.Profile{Name: "Ayla", Level: 41}
	r.Tick(t.Context())
	if got := r.state.Get().Character.Level; got != 41 {
		t.Fatalf("level = %d after a refresh", got)
	}
}

func TestLevelFromTheLogIsAheadOfTheSite(t *testing.T) {
	r := newRig(t, "Ayla")
	r.portraits.key = "1:Ayla"
	r.Picked(r.now, true)
	r.SetLevel(42)
	if got := r.state.Get().Character.Level; got != 42 {
		t.Fatalf("level = %d", got)
	}
}

func TestLookupOffSendsNothing(t *testing.T) {
	r := newRig(t, "Ayla")
	cfg := *config.DefaultConfig()
	cfg.Characters.Lookup = false
	if err := r.config.Apply(cfg); err != nil {
		t.Fatal(err)
	}
	r.portraits.key = "1:Ayla"
	r.Picked(r.now, true)
	r.now = r.now.Add(2 * refreshEvery)
	r.Tick(t.Context())
	if _, err := r.Search(t.Context(), "Ayla"); !errors.Is(err, ErrLookupOff) {
		t.Errorf("Search = %v", err)
	}
	if err := r.Add(t.Context(), match("Bren")); !errors.Is(err, ErrLookupOff) {
		t.Errorf("Add = %v", err)
	}
	if r.api.calls != 0 {
		t.Errorf("%d calls with the lookup off", r.api.calls)
	}
}

func TestCharactersSurviveARestart(t *testing.T) {
	r := newRig(t, "Ayla", "Bren")
	if err := r.Remove("1:Ayla"); err != nil {
		t.Fatal(err)
	}
	got := r.open().Snapshot().Characters
	if len(got) != 1 || got[0].Profile.Name != "Bren" {
		t.Fatalf("after a restart: %+v", got)
	}
}

// Logs end up in bug reports, so a character's name must not be in them.
func TestTheLogNeverNamesACharacter(t *testing.T) {
	r := newRig(t, "Secretname")
	r.portraits.key = "1:Secretname"
	r.Picked(r.now, true)
	r.now = r.now.Add(2 * refreshEvery)
	r.api.err = errors.New("down")
	r.Tick(t.Context())
	r.Left()
	if r.log.Len() == 0 || strings.Contains(r.log.String(), "Secretname") {
		t.Fatalf("log: %s", r.log.String())
	}
}

func TestPortraits_Identify(t *testing.T) {
	picked := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	write := func(dir, name string, at time.Time) {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	write(dir, "2311_111_3490_1.png", picked.Add(-time.Hour))
	if _, ok := (Portraits{dir}).Identify(picked); ok {
		t.Error("an old portrait counted as proof")
	}
	write(dir, "2311_222_3490_2.png", picked.Add(-3*time.Second))
	if key, ok := (Portraits{dir}).Identify(picked); !ok || key != "2311:222" {
		t.Errorf("got %q, %v", key, ok)
	}
	// Pictures of other players load once the world is there.
	write(dir, "2311_444_3490_4.png", picked.Add(4*time.Second))
	if key, ok := (Portraits{dir}).Identify(picked); !ok || key != "2311:222" {
		t.Errorf("a portrait saved after entering the world counted: %q, %v", key, ok)
	}
	write(dir, "2311_333_3490_3.png", picked.Add(-5*time.Second))
	if key, ok := (Portraits{dir}).Identify(picked); ok {
		t.Errorf("two portraits should prove nothing, got %q", key)
	}
	if _, ok := (Portraits{filepath.Join(dir, "missing")}).Identify(picked); ok {
		t.Error("a missing folder identified someone")
	}
}

// newcomer is a rig where the portraits point at Bren, who was never added.
func newcomer(t *testing.T) *rig {
	t.Helper()
	r := newRig(t, "Ayla")
	r.portraits.key = "1:Bren"
	bren := types.Profile{Name: "Bren", Class: "Cleric", Level: 20}
	r.api.profiles["Bren"], r.api.profiles["id-Bren"] = bren, bren
	return r
}

func TestNewCharacter_IsAddedAndShownByItself(t *testing.T) {
	r := newcomer(t)
	r.Picked(r.now, true)
	r.Tick(t.Context())
	if s := r.Snapshot(); r.shown() != "Bren" || s.Current != "1:Bren" || s.Asking || len(s.Characters) != 2 {
		t.Fatalf("shown %q, snapshot %+v", r.shown(), s)
	}
	if strings.Contains(r.log.String(), "Bren") {
		t.Errorf("the log names the character: %s", r.log.String())
	}
}

func TestNewCharacter_IsLeftToTheUserWhenUnknownOrUnwanted(t *testing.T) {
	for name, change := range map[string]func(t *testing.T, r *rig){
		"the site does not know it": func(_ *testing.T, r *rig) { delete(r.api.profiles, "Bren") },
		"lookup off": func(t *testing.T, r *rig) {
			cfg := *config.DefaultConfig()
			cfg.Characters.Lookup = false
			if err := r.config.Apply(cfg); err != nil {
				t.Fatal(err)
			}
		},
		"the user removed it, also after a restart": func(t *testing.T, r *rig) {
			if err := r.Add(t.Context(), match("Bren")); err != nil {
				t.Fatal(err)
			}
			if err := r.Remove("1:Bren"); err != nil {
				t.Fatal(err)
			}
			r.Service = r.open()
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := newcomer(t)
			change(t, r)
			r.Picked(r.now, true)
			r.Tick(t.Context())
			if s := r.Snapshot(); r.shown() != "" || !s.Asking || len(s.Characters) != 1 {
				t.Errorf("shown %q, snapshot %+v", r.shown(), s)
			}
		})
	}
}

func TestNewCharacter_TriesAgainLaterButNotConstantly(t *testing.T) {
	r := newcomer(t)
	r.api.err = errors.New("down")
	r.Picked(r.now, true)
	r.Tick(t.Context())
	r.Tick(t.Context())
	if r.api.calls != 1 {
		t.Fatalf("%d calls right after a failure, want 1", r.api.calls)
	}
	r.api.err = nil
	r.now = r.now.Add(meetEvery)
	r.Tick(t.Context())
	if r.shown() != "Bren" {
		t.Errorf("shown %q after the site came back", r.shown())
	}
}

func TestCharactersFileFromBeforeRemovalsWereRemembered(t *testing.T) {
	r := newRig(t)
	if err := os.WriteFile(r.path, []byte(`[{"key":"1:Ayla","profile":{"name":"Ayla"}}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := r.open().Snapshot().Characters; len(got) != 1 || got[0].Key != "1:Ayla" {
		t.Fatalf("read %+v", got)
	}
}

func (r *rig) login() { r.Picked(r.now, false) }

// played is a rig where Ayla and then Bren were played, and the player is
// back at the character list.
func played(t *testing.T) *rig {
	t.Helper()
	r := newRig(t, "Ayla", "Bren")
	for _, key := range []string{"1:Ayla", "1:Bren"} {
		r.now = r.now.Add(time.Hour)
		r.portraits.key = key
		r.Picked(r.now, true)
	}
	r.Left()
	r.portraits.key = ""
	r.now = r.now.Add(time.Hour)
	return r
}

func TestLogin_ShowsTheLastPlayedUntilToldOtherwise(t *testing.T) {
	r := played(t)
	r.login()
	if s := r.Snapshot(); r.shown() != "Bren" || !s.Assumed || s.Asking {
		t.Fatalf("shown %q, snapshot %+v", r.shown(), s)
	}
	if err := r.Choose("1:Ayla"); err != nil {
		t.Fatal(err)
	}
	if s := r.Snapshot(); r.shown() != "Ayla" || s.Assumed {
		t.Fatalf("after choosing: shown %q, snapshot %+v", r.shown(), s)
	}
	r.Left()
	r.now = r.now.Add(time.Hour)
	r.login()
	if r.shown() != "Ayla" {
		t.Errorf("the next login shows %q, want the one played last", r.shown())
	}
}

func TestLogin_ProofReplacesTheAssumption(t *testing.T) {
	for key, want := range map[string]string{"1:Ayla": "Ayla", "1:Bren": "Bren"} {
		r := played(t)
		r.login()
		r.portraits.key = key
		r.Tick(t.Context())
		if s := r.Snapshot(); r.shown() != want || s.Assumed {
			t.Errorf("proof of %s: shown %q, assumed %v", want, r.shown(), s.Assumed)
		}
	}
}

func TestLogin_NothingToAssume(t *testing.T) {
	r := newRig(t, "Ayla") // added but never played
	r.login()
	if s := r.Snapshot(); r.shown() != "" || s.Assumed {
		t.Errorf("shown %q, snapshot %+v", r.shown(), s)
	}
	r = played(t)
	r.login()
	if err := r.Remove("1:Bren"); err != nil {
		t.Fatal(err)
	}
	r.Tick(t.Context())
	if r.shown() != "" {
		t.Errorf("removing the assumed one put up %q", r.shown())
	}
}

// After a switch the last one played is the one answer that must be wrong.
func TestSwitch_NeverAssumesTheLastPlayed(t *testing.T) {
	r := played(t)
	r.Picked(r.now, true)
	r.now = r.now.Add(askAfter)
	r.Tick(t.Context())
	if s := r.Snapshot(); r.shown() != "" || !s.Asking {
		t.Errorf("shown %q, snapshot %+v", r.shown(), s)
	}
}

// The number in a settings file name gives the server a character was made
// on. One that moved is in the list under another server.
func TestMovedCharacterIsStillRecognised(t *testing.T) {
	r := newRig(t, "Ayla", "Bren")
	r.portraits.key = "9:Bren"
	r.login()
	if s := r.Snapshot(); r.shown() != "Bren" || s.Current != "1:Bren" || s.Stranger {
		t.Fatalf("shown %q, snapshot %+v", r.shown(), s)
	}
	if err := r.Remove("1:Bren"); err != nil {
		t.Fatal(err)
	}
	r.now = r.now.Add(time.Hour)
	r.login()
	r.Tick(t.Context())
	if len(r.Snapshot().Characters) != 1 {
		t.Error("a removed character came back through its old server")
	}
}

func TestNewCharacter_ThatMovedIsFoundOnTheUsersOtherServer(t *testing.T) {
	r := newcomer(t)
	r.portraits.key = "9:Bren"
	r.api.onServer = 1
	r.login()
	r.Tick(t.Context())
	if s := r.Snapshot(); r.shown() != "Bren" || s.Current != "1:Bren" {
		t.Fatalf("shown %q, snapshot %+v", r.shown(), s)
	}
}
