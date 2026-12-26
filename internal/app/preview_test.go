package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/its-haze/aion-rpc/internal/aionapi"
	"github.com/its-haze/aion-rpc/internal/characters"
	"github.com/its-haze/aion-rpc/internal/config"
	"github.com/its-haze/aion-rpc/internal/world"
	"github.com/its-haze/aion-rpc/pkg/types"
)

type fakeCharacters struct {
	snapshot characters.Snapshot
	onChange func()
	chosen   string
}

func (f *fakeCharacters) Snapshot() characters.Snapshot { return f.snapshot }
func (f *fakeCharacters) OnChange(fn func())            { f.onChange = fn }
func (f *fakeCharacters) Choose(key string) error       { f.chosen = key; return nil }
func (f *fakeCharacters) Search(context.Context, string) ([]aionapi.Match, error) {
	return []aionapi.Match{{Name: "Ayla"}}, nil
}
func (f *fakeCharacters) Add(context.Context, aionapi.Match) error { return nil }
func (f *fakeCharacters) Remove(string) error                      { return nil }

func previewApp(opts ...Option) *App {
	return New(config.NewStore(config.DefaultConfig()), &fakePauser{}, opts...)
}

// A situation with no known place would preview as an empty card.
func TestGetPreview_EverySituationHasSomethingToShow(t *testing.T) {
	a := previewApp()
	for _, ctx := range types.PresenceContexts() {
		got, err := a.GetPreview(*config.DefaultConfig(), string(ctx))
		if err != nil || got.Presence.Details == "" || got.Presence.LargeImage == "" {
			t.Errorf("%s: %+v, %v", ctx, got.Presence, err)
		}
		if id := previewMaps[ctx]; ctx != types.ContextCharacterSelect && world.Lookup(id).Context() != ctx {
			t.Errorf("%s previews map %d, which is somewhere else", ctx, id)
		}
	}
	if _, err := a.GetPreview(*config.DefaultConfig(), "bogus"); err == nil {
		t.Error("accepted an unknown situation")
	}
}

func TestGetPreview_UsesTheDraftNotTheSavedSettings(t *testing.T) {
	draft := *config.DefaultConfig()
	draft.Display.Privacy = config.PrivacyPrivate
	draft.Display.Parts.Details = "{name} {activity}"
	got, err := previewApp().GetPreview(draft, "dungeon")
	if err != nil || got.Presence.Details != "In a dungeon" {
		t.Errorf("got %+v, %v", got.Presence, err)
	}
}

func TestGetPreview_PrefersTheUsersOwnCharacter(t *testing.T) {
	chars := &fakeCharacters{snapshot: characters.Snapshot{Characters: []characters.Character{
		{Profile: types.Profile{Name: "Ayla", Class: "Ranger"}},
	}}}
	draft := *config.DefaultConfig()
	draft.Display.Parts.Details = "{name}"
	got, _ := previewApp(WithCharacters(chars)).GetPreview(draft, "open-world")
	if got.Presence.Details != "Ayla" {
		t.Errorf("details = %q", got.Presence.Details)
	}
}

func TestGetPreview_WarnsAboutUnknownTokensOnce(t *testing.T) {
	draft := *config.DefaultConfig()
	draft.Display.Parts.Details, draft.Display.Parts.State = "{nmae}", "{nmae} {zone}"
	got, _ := previewApp().GetPreview(draft, "dungeon")
	if len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "{nmae}") {
		t.Errorf("warnings = %v", got.Warnings)
	}
}

func TestGetPreview_SaysWhenNothingIsShown(t *testing.T) {
	draft := *config.DefaultConfig()
	draft.Presence.ShowCharacterSelect = false
	got, _ := previewApp().GetPreview(draft, "character-select")
	if !got.Hidden {
		t.Error("character select is off but the preview shows it")
	}
}

func TestRunCharacters_PushesAFreshSnapshot(t *testing.T) {
	chars := &fakeCharacters{snapshot: characters.Snapshot{Asking: true}}
	a := previewApp(WithCharacters(chars))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	got := make(chan characters.Snapshot, 1)
	ready := make(chan struct{})
	wrapped := &notifying{fakeCharacters: chars, ready: ready}
	a.characters = wrapped
	go a.RunCharacters(ctx, func(s characters.Snapshot) { got <- s })
	<-ready
	chars.onChange()
	if s := <-got; !s.Asking {
		t.Errorf("snapshot = %+v", s)
	}
}

// notifying says when the callback is registered, so the test need not wait.
type notifying struct {
	*fakeCharacters
	ready chan struct{}
}

func (n *notifying) OnChange(fn func()) {
	n.fakeCharacters.OnChange(fn)
	close(n.ready)
}

func TestCharacters_DegradeWithoutAService(t *testing.T) {
	a := previewApp()
	if a.ChooseCharacter("x") == nil || a.RemoveCharacter("x") == nil || a.AddCharacter(t.Context(), aionapi.Match{}) == nil {
		t.Error("expected errors without a character service")
	}
	if blob, _ := json.Marshal(a.GetCharacters()); !strings.Contains(string(blob), `"asking":false`) {
		t.Errorf("snapshot = %s", blob)
	}
}
